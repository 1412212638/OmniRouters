package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/require"
	pancake "github.com/waffo-com/waffo-pancake-sdk-go"
)

func TestPancakeInvoiceMerchantLookupForCurrentAndHistoricalStores(t *testing.T) {
	previous := setting.WaffoPancakeStoreID
	setting.WaffoPancakeStoreID = "current"
	t.Cleanup(func() { setting.WaffoPancakeStoreID = previous })
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	for _, snapshot := range []string{"checkout-store", ""} {
		store := snapshot
		if store == "" {
			store = "current"
		}
		t.Run(store, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "/v1/graphql", r.URL.Path)
				require.NotEmpty(t, r.Header.Get("X-Signature"))
				var body pancake.GraphQLParams
				require.NoError(t, common.DecodeJson(r.Body, &body))
				require.Equal(t, map[string]any{"store": store, "ref": "local"}, body.Variables)
				require.Contains(t, body.Query, "invoiceToken")
				_, _ = w.Write([]byte(`{"data":{"onetimeOrders":[{"id":"ORD_1","orderMerchantExternalId":"local"}],"payments":[{"id":"PAY_1","orderId":"ORD_1","orderMerchantExternalId":"local","status":"succeeded","invoiceToken":"fixture"}]}}`))
			}))
			defer server.Close()
			client, err := pancake.New(pancake.Config{MerchantID: "MER_3bVzrkD0FJjFdZNLk8Ualx", BaseURL: server.URL, HTTPClient: server.Client(), PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))})
			require.NoError(t, err)
			link, err := queryPancakeInvoice(context.Background(), client, &model.TopUp{TradeNo: "local", PancakeStoreID: snapshot})
			require.NoError(t, err)
			require.Equal(t, "https://pancake.waffo.ai/invoice/PAY_1?token=fixture", link)
		})
	}
}

func TestPancakeTopUpInvoiceMatchesOneSuccessfulPayment(t *testing.T) {
	const data = `{"onetimeOrders":[{"id":"ORD_1","orderMerchantExternalId":"local"}],"payments":[{"id":"PAY_1","orderId":"ORD_1","orderMerchantExternalId":"local","status":"succeeded","invoiceToken":"fixture+token"}]}`
	var match pancakeInvoiceLookup
	require.NoError(t, common.UnmarshalJsonStr(data, &match))
	link, err := match.invoiceURL("local")
	require.NoError(t, err)
	parsed, err := url.Parse(link)
	require.NoError(t, err)
	require.Equal(t, "https", parsed.Scheme)
	require.Equal(t, "pancake.waffo.ai", parsed.Host)
	require.Equal(t, "/invoice/PAY_1", parsed.Path)
	require.Equal(t, "fixture+token", parsed.Query().Get("token"))

	for name, change := range map[string]func(*pancakeInvoiceLookup){
		"order in another store":   func(r *pancakeInvoiceLookup) { r.OnetimeOrders = nil },
		"duplicate order":          func(r *pancakeInvoiceLookup) { r.OnetimeOrders = append(r.OnetimeOrders, r.OnetimeOrders[0]) },
		"duplicate charge":         func(r *pancakeInvoiceLookup) { r.Payments = append(r.Payments, r.Payments[0]) },
		"other order":              func(r *pancakeInvoiceLookup) { r.Payments[0].OrderID = "ORD_2" },
		"other merchant reference": func(r *pancakeInvoiceLookup) { r.Payments[0].OrderMerchantExternalID = "other" },
		"unpaid":                   func(r *pancakeInvoiceLookup) { r.Payments[0].Status = "pending" },
		"no token":                 func(r *pancakeInvoiceLookup) { r.Payments[0].InvoiceToken = "" },
	} {
		t.Run(name, func(t *testing.T) {
			var lookup pancakeInvoiceLookup
			require.NoError(t, common.UnmarshalJsonStr(data, &lookup))
			change(&lookup)
			link, err := lookup.invoiceURL("local")
			require.Error(t, err)
			require.Empty(t, link)
		})
	}
}
