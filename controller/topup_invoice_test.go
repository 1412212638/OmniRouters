package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v81"
)

func TestTopUpInvoiceDownloadAndAccess(t *testing.T) {
	setupOrganizationControllerTest(t)
	require.NoError(t, model.DB.AutoMigrate(&model.TopUp{}))
	order := model.TopUp{TradeNo: "test-invoice", UserId: 1, Status: common.TopUpStatusSuccess,
		PaymentMethod: model.PaymentMethodStripe, StripeInvoiceID: "in_test"}
	require.NoError(t, order.Insert())
	pdf, hosted := "https://pay.stripe.com/invoice/test/pdf", "https://invoice.stripe.com/i/test"
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, "/v1/invoices/in_test", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"in_test","invoice_pdf":%q,"hosted_invoice_url":%q}`, pdf, hosted)
	}))
	defer server.Close()
	oldBackend, oldKey := stripe.GetBackend(stripe.APIBackend), setting.StripeApiSecret
	t.Cleanup(func() { stripe.SetBackend(stripe.APIBackend, oldBackend); setting.StripeApiSecret = oldKey })
	stripe.SetBackend(stripe.APIBackend, stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{URL: stripe.String(server.URL)}))
	setting.StripeApiSecret = "test-key"

	request := func(userID, role int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/invoice", nil)
		c.Params = gin.Params{{Key: "id", Value: strconv.Itoa(order.Id)}}
		c.Set("id", userID)
		c.Set("role", role)
		GetTopUpInvoice(c)
		return w
	}
	require.Equal(t, http.StatusForbidden, request(2, common.RoleCommonUser).Code)
	w := request(1, common.RoleCommonUser)
	require.Contains(t, w.Body.String(), pdf)
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	pdf = ""
	require.Contains(t, request(1, common.RoleCommonUser).Body.String(), hosted)
	require.NoError(t, model.DB.Model(&order).Update("organization_id", 1).Error)
	require.Equal(t, http.StatusForbidden, request(3, common.RoleCommonUser).Code)
	require.Contains(t, request(1, common.RoleCommonUser).Body.String(), hosted)
	require.Contains(t, request(3, common.RoleAdminUser).Body.String(), hosted)
	require.NoError(t, model.DB.Model(&order).Update("status", common.TopUpStatusPending).Error)
	require.NotContains(t, request(1, common.RoleCommonUser).Body.String(), hosted)
	require.Equal(t, 4, calls)
}
