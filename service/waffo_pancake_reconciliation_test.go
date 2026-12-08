package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/require"
	pancake "github.com/waffo-com/waffo-pancake-sdk-go"
)

func TestPancakeQueryScopesPaymentToStoreAndPayer(t *testing.T) {
	order := &model.TopUp{UserId: 9, TradeNo: "WAFFO_PANCAKE-9-ref", Money: 10, PancakeStoreID: "STO_3bVzrkD0FJjFdZNLk8Ualx"}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/actions/auth/issue-session-token":
			var body map[string]string
			require.NoError(t, common.DecodeJson(r.Body, &body))
			require.Equal(t, map[string]string{"purpose": "portal", "buyerIdentity": "new-api-user-9", "storeId": order.PancakeStoreID}, body)
			require.NotEmpty(t, r.Header.Get("X-Signature"))
			_, _ = w.Write([]byte(`{"data":{"token":"fixture","portalUrl":"https://pancake.waffo.ai/portal"}}`))
		case "/v1/graphql":
			require.Equal(t, "Bearer fixture", r.Header.Get("Authorization"))
			require.Equal(t, "prod", r.Header.Get("X-Environment"))
			var body pancake.GraphQLParams
			require.NoError(t, common.DecodeJson(r.Body, &body))
			require.Equal(t, order.TradeNo, body.Variables["ref"])
			require.Equal(t, order.PancakeStoreID, body.Variables["store"])
			_, _ = w.Write([]byte(`{"data":{"onetimeOrders":[{"id":"ORD_1","status":"completed","orderMerchantExternalId":"WAFFO_PANCAKE-9-ref"}],"payments":[{"id":"PAY_1","orderId":"ORD_1","status":"succeeded","refundStatus":"none","orderMerchantExternalId":"WAFFO_PANCAKE-9-ref","amount":{"display":"11.00","currency":"USD"},"snapshotAmountDetails":{"subtotal":"10.00","total":"11.00","taxAmount":"1.00","currency":"USD"}}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	client, err := pancake.New(pancake.Config{MerchantID: "MER_3bVzrkD0FJjFdZNLk8Ualx", BaseURL: server.URL, HTTPClient: server.Client(), PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))})
	require.NoError(t, err)
	state, err := queryPancakeTopUp(context.Background(), client, order)
	require.NoError(t, err)
	require.Equal(t, common.TopUpStatusSuccess, state)
}

func TestPancakeReconciliationRequiresUnambiguousEvidence(t *testing.T) {
	local := &model.TopUp{TradeNo: "ref", Money: 10}
	lookup := pancakeOrderLookup{OnetimeOrders: []pancakeOrderRow{}, Payments: []pancakePaymentRow{}}
	state, err := lookup.state(local)
	require.NoError(t, err)
	require.Equal(t, common.TopUpStatusPending, state)
	lookup.OnetimeOrders = []pancakeOrderRow{{ID: "id", Status: "canceled", OrderMerchantExternalID: "ref"}}
	state, err = lookup.state(local)
	require.NoError(t, err)
	require.Equal(t, common.TopUpStatusExpired, state)
	p := pancakePaymentRow{ID: "p", OrderID: "id", OrderMerchantExternalID: "ref", Status: "pending"}
	lookup.Payments = []pancakePaymentRow{p}
	_, err = lookup.state(local)
	require.Error(t, err)
	lookup.OnetimeOrders[0].Status = "paid"
	p.Status, p.RefundStatus = "succeeded", "none"
	p.Amount.Display, p.Amount.Currency = "10.00", "USD"
	p.SnapshotAmountDetails.Currency, p.SnapshotAmountDetails.Total, p.SnapshotAmountDetails.Subtotal, p.SnapshotAmountDetails.TaxAmount = "USD", "10", "10", "0"
	for _, mutate := range []func(*pancakePaymentRow){
		func(p *pancakePaymentRow) { p.RefundStatus = "refunded" },
		func(p *pancakePaymentRow) { p.Amount.Display = "0.00" },
		func(p *pancakePaymentRow) { p.SnapshotAmountDetails.Total = "9.50" },
		func(p *pancakePaymentRow) { p.SnapshotAmountDetails.Currency = "EUR" },
		func(p *pancakePaymentRow) { p.OrderID = "other" },
		func(p *pancakePaymentRow) { p.OrderMerchantExternalID = "other" },
	} {
		changed := p
		mutate(&changed)
		lookup.Payments = []pancakePaymentRow{changed}
		_, err = lookup.state(local)
		require.Error(t, err)
	}
	lookup.Payments = []pancakePaymentRow{p, p}
	_, err = lookup.state(local)
	require.Error(t, err)
}
