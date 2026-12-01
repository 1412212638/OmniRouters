package router

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestReconciliationPreviewHistoryAndLogScope(t *testing.T) {
	oldDB, oldLogDB, oldOrg := model.DB, model.LOG_DB, common.OrganizationEnabled
	setting := operation_setting.GetGeneralSetting()
	oldSetting, oldUnit, oldRate := *setting, common.QuotaPerUnit, operation_setting.USDExchangeRate
	t.Cleanup(func() {
		model.DB, model.LOG_DB, common.OrganizationEnabled = oldDB, oldLogDB, oldOrg
		*setting, common.QuotaPerUnit, operation_setting.USDExchangeRate = oldSetting, oldUnit, oldRate
	})
	setupRelayRouterTestDB(t)
	db := model.DB
	common.OrganizationEnabled = true
	setting.QuotaDisplayType, common.QuotaPerUnit, operation_setting.USDExchangeRate = operation_setting.QuotaDisplayTypeCNY, 500000, 1
	require.NoError(t, db.AutoMigrate(&model.SystemTask{}, &model.SystemTaskLock{}, &model.BillingExport{}, &model.Log{}, &model.TopUp{}, &model.SubscriptionOrder{}, &model.WalletFundingEntry{}, &model.AccountInvoiceFunding{}, &model.AccountInvoiceAction{}, &model.OrganizationWalletTransaction{}, &model.OrganizationMember{}, &model.Task{}, &model.UserSubscription{}))
	user := func(name string, role int) model.User {
		t.Helper()
		token := "recon-access-" + name
		u := model.User{Username: name, AffCode: name, AccessToken: &token, Role: role, Status: common.UserStatusEnabled, Group: "default"}
		require.NoError(t, db.Create(&u).Error)
		return u
	}
	buyer, other, admin := user("buyer", common.RoleCommonUser), user("other", common.RoleCommonUser), user("admin", common.RoleAdminUser)
	const orgID = 123
	require.NoError(t, db.Create(&[]model.OrganizationMember{{OrganizationId: orgID, UserId: buyer.Id, Role: model.OrganizationMemberOwner, Status: model.OrganizationMemberActive}, {OrganizationId: orgID, UserId: other.Id, Role: model.OrganizationMemberMember, Status: model.OrganizationMemberActive}}).Error)
	now := time.Now().In(billexport.Timezone)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, billexport.Timezone).AddDate(0, -1, 0)
	month := start.Format("2006-01")
	at := start.Unix() + 3600
	topup := model.TopUp{UserId: buyer.Id, TradeNo: "recharge-A", Status: common.TopUpStatusSuccess, CompleteTime: at, PaymentProvider: model.PaymentProviderEpay}
	require.NoError(t, db.Create(&topup).Error)
	require.NoError(t, db.Create(&model.AccountInvoiceFunding{UserID: buyer.Id, TopUpID: topup.Id, PaidFen: 95000, PaidAt: at, CreatedAt: at, Source: "test", EvidenceKey: "test-proof", EvidenceReference: "private receipt"}).Error)
	require.NoError(t, db.Create(&model.WalletFundingEntry{UserId: buyer.Id, CreatedAt: at, Kind: model.FundingPaid, Source: "topup", Amount: 500000000, Reference: topup.TradeNo, EventKey: "test-credit"}).Error)
	require.NoError(t, db.Create(&model.SubscriptionOrder{UserId: buyer.Id, CompleteTime: at + 1, Status: common.TopUpStatusSuccess, TradeNo: "plan-A", PaymentMethod: model.PaymentMethodBalance, PaymentProvider: model.PaymentProviderBalance, ProviderPayload: "charged_quota=20000000"}).Error)
	const name = "model-with-%"
	require.NoError(t, db.Create(&[]model.Log{
		{UserId: buyer.Id, ModelName: name, CreatedAt: at, Type: model.LogTypeConsume, Quota: 3000000, RequestId: "personal-use"},
		{UserId: buyer.Id, ModelName: name, CreatedAt: at + 1, Type: model.LogTypeRefund, Quota: 500000, RequestId: "personal-return"},
		{UserId: buyer.Id, ModelName: "model-with-other", CreatedAt: at, Type: model.LogTypeError, RequestId: "unrelated"},
		{UserId: buyer.Id, ModelName: "model-with-other", CreatedAt: at, Type: model.LogTypeConsume, RequestId: "different-model"},
		{UserId: other.Id, ModelName: name, CreatedAt: at, Type: model.LogTypeConsume, RequestId: "private-other"},
		{OrganizationId: orgID, UserId: other.Id, ModelName: name, CreatedAt: at, Type: model.LogTypeConsume, RequestId: "team"},
	}).Error)
	engine := gin.New()
	engine.Use(sessions.Sessions("session", cookie.NewStore([]byte("local-statement-tests"))))
	SetApiRouter(engine)
	call := func(actor model.User, method, path string, body any, want int, out any) *httptest.ResponseRecorder {
		t.Helper()
		var b []byte
		if body != nil {
			var err error
			b, err = common.Marshal(body)
			require.NoError(t, err)
		}
		req := httptest.NewRequest(method, "/api/billing-exports"+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+actor.GetAccessToken())
		req.Header.Set("New-Api-User", strconv.Itoa(actor.Id))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		require.Equal(t, want, w.Code, w.Body.String())
		if out != nil {
			require.NoError(t, common.Unmarshal(w.Body.Bytes(), out), w.Body.String())
		}
		return w
	}
	period := fmt.Sprintf("/overview?start_month=%s&end_month=%s&user_id=%d", month, month, buyer.Id)
	var preview struct {
		Success bool
		Data    struct {
			billexport.Overview
			Snapshot   string
			OrderTotal int `json:"order_total"`
		}
	}
	first := call(admin, http.MethodGet, period+"&page_size=1", nil, 200, &preview)
	require.True(t, preview.Success)
	require.NotContains(t, first.Body.String(), "private receipt")
	require.Equal(t, 2, preview.Data.OrderTotal)
	require.Len(t, preview.Data.Orders, 1)
	require.NotEmpty(t, preview.Data.Snapshot)
	require.Len(t, preview.Data.Totals, 1)
	totals := preview.Data.Totals[0]
	require.Equal(t, "950", totals.Payments.String())
	require.Equal(t, "1000", totals.Funding.String())
	require.Equal(t, "40", totals.WalletPurchases.String())
	require.Equal(t, "6", totals.Charges.String())
	require.Equal(t, "1", totals.Refunds.String())
	require.Equal(t, "5", totals.NetUsage.String())
	snapshot, cutoff := preview.Data.Snapshot, preview.Data.AsOf
	operation_setting.USDExchangeRate = 8
	call(admin, http.MethodGet, period+fmt.Sprintf("&page_size=1&order_page=2&as_of=%d&snapshot=%s", cutoff, snapshot), nil, 200, &preview)
	require.Equal(t, "1", preview.Data.ExchangeRate)
	require.Len(t, preview.Data.Orders, 1)
	recharge := preview.Data.Orders[0]
	require.Equal(t, topup.TradeNo, recharge.Reference)
	require.Equal(t, "950", recharge.Paid.Amount.String())
	require.Equal(t, "1000", recharge.Funding.Amount.String())
	call(other, http.MethodGet, period, nil, 403, nil)
	call(buyer, http.MethodGet, period+"&order_page=-1", nil, 400, nil)
	body := map[string]any{"user_id": buyer.Id, "start_month": month, "end_month": month, "language": "zh", "snapshot": snapshot, "as_of": cutoff}
	call(admin, http.MethodPost, "/", body, 200, nil)
	var report model.BillingExport
	require.NoError(t, db.First(&report).Error)
	require.Equal(t, buyer.Id, report.UserID)
	require.Equal(t, admin.Id, report.RequestedBy)
	require.Equal(t, cutoff, report.Cutoff())
	require.Equal(t, 1.0, report.Display.Rate)
	body["user_id"] = admin.Id
	call(admin, http.MethodPost, "/", body, 400, nil)
	body["user_id"] = buyer.Id
	body["snapshot"] = snapshot + "x"
	call(admin, http.MethodPost, "/", body, 400, nil)
	logs := fmt.Sprintf("/usage-logs?start_timestamp=%d&end_timestamp=%d&model_name=model-with-%%25", at, at+1)
	var records struct {
		Data struct {
			Total int
			Items []model.Log
		}
	}
	call(admin, http.MethodGet, logs+fmt.Sprintf("&user_id=%d", buyer.Id), nil, 200, &records)
	require.Equal(t, 2, records.Data.Total)
	require.Equal(t, "personal-return", records.Data.Items[0].RequestId)
	require.Equal(t, "personal-use", records.Data.Items[1].RequestId)
	call(buyer, http.MethodGet, logs+"&organization_id=123", nil, 200, &records)
	require.Equal(t, 1, records.Data.Total)
	require.Equal(t, "team", records.Data.Items[0].RequestId)
	call(other, http.MethodGet, logs+"&organization_id=123", nil, 403, nil)
	call(other, http.MethodGet, logs+fmt.Sprintf("&user_id=%d", buyer.Id), nil, 403, nil)
	require.NoError(t, db.Model(&model.SystemTask{}).Where("task_id = ?", report.TaskID).Updates(map[string]any{"status": model.SystemTaskStatusSucceeded, "active_key": nil}).Error)
	require.NoError(t, db.Model(&report).Updates(map[string]any{"expires_at": cutoff - 1, "archive": []byte("expired file")}).Error)
	require.NoError(t, model.DeleteExpiredBillingExports(t.Context(), cutoff))
	require.NoError(t, model.DeleteExpiredBillingExports(t.Context(), cutoff))
	var count int64
	require.NoError(t, db.Model(&model.BillingExport{}).Where("task_id = ? AND archive IS NULL", report.TaskID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	var history struct {
		Data struct {
			Total int
			Items []model.BillingExportItem
		}
	}
	call(buyer, http.MethodGet, "/?p=1&page_size=10", nil, 200, &history)
	require.Equal(t, 1, history.Data.Total)
	require.True(t, history.Data.Items[0].Expired)
	call(buyer, http.MethodGet, "/"+report.TaskID+"/zip", nil, 404, nil)
	call(other, http.MethodPost, "/"+report.TaskID+"/regenerate", nil, 404, nil)
	call(buyer, http.MethodPost, "/"+report.TaskID+"/regenerate", nil, 200, nil)
	var next model.BillingExport
	require.NoError(t, db.Where("task_id <> ?", report.TaskID).First(&next).Error)
	require.Equal(t, report.AsOf, next.AsOf)
	require.Equal(t, report.Display, next.Display)
	require.Equal(t, report.Language, next.Language)
	require.Equal(t, buyer.Id, next.RequestedBy)
	require.Greater(t, next.ExpiresAt, cutoff)
}
