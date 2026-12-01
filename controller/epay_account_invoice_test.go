package controller

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEpayAccountInvoicingUsesVerifiedCheckoutAmount(t *testing.T) {
	setupEpayCallbackTest(t)
	t.Setenv("ACCOUNT_INVOICING_MODE", "prepare")
	payment := operation_setting.GetPaymentSetting()
	general := operation_setting.GetGeneralSetting()
	oldDiscounts, oldThreshold, oldFeeRate := payment.AmountDiscount, payment.AmountDiscountByThreshold, payment.FeeRate
	oldPrice, oldDisplay, oldLogDB := operation_setting.Price, general.QuotaDisplayType, model.LOG_DB
	oldMainType, oldLogType := common.MainDatabaseType(), common.LogDatabaseType()
	oldSQLitePath, oldMaster, oldRedis := common.SQLitePath, common.IsMasterNode, common.RedisEnabled
	t.Cleanup(func() {
		payment.AmountDiscount, payment.AmountDiscountByThreshold, payment.FeeRate = oldDiscounts, oldThreshold, oldFeeRate
		operation_setting.Price, general.QuotaDisplayType, model.LOG_DB = oldPrice, oldDisplay, oldLogDB
		common.SetDatabaseTypes(oldMainType, oldLogType)
		common.SQLitePath, common.IsMasterNode, common.RedisEnabled = oldSQLitePath, oldMaster, oldRedis
	})
	payment.EpaySignType = operation_setting.EpaySignTypeMD5
	payment.AmountDiscount, payment.AmountDiscountByThreshold, payment.FeeRate = map[int]float64{1000: 0.95}, false, 0
	operation_setting.Price, general.QuotaDisplayType = 1, operation_setting.QuotaDisplayTypeCNY
	operation_setting.EpayKey = "test-key"
	t.Setenv("SQL_DSN", "")
	t.Setenv("LOG_SQL_DSN", "")
	common.SQLitePath = "file:" + t.Name() + "?mode=memory&cache=shared"
	common.IsMasterNode, common.RedisEnabled = false, false
	require.NoError(t, model.InitDB())
	conn, err := model.DB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	conn.SetMaxOpenConns(1)
	require.NoError(t, model.InitLogDB())
	db := model.DB
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}, &model.WalletFundingEntry{}, &model.Log{},
		&model.AccountInvoiceFunding{}, &model.AccountInvoice{}, &model.AccountInvoiceAllocation{}, &model.AccountInvoiceAction{}))
	user := model.User{Username: "invoice_callback", Status: common.UserStatusEnabled, Group: "default"}
	require.NoError(t, db.Create(&user).Error)
	admin := model.User{Username: "invoice_admin", Role: common.RoleAdminUser, Status: common.UserStatusEnabled, Group: "default", AffCode: "admin"}
	require.NoError(t, db.Create(&admin).Error)

	const notifyPath = "/api/user/epay/notify"
	const checkoutPath = "/api/user/pay"
	router := gin.New()
	router.POST(notifyPath, EpayNotify)
	router.POST(checkoutPath, func(c *gin.Context) {
		c.Set("id", user.Id)
		RequestEpay(c)
	})
	checkout := func() string {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, checkoutPath, strings.NewReader(`{"amount":1000,"payment_method":"alipay"}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(recorder, req)
		require.Equal(t, http.StatusOK, recorder.Code)
		var result struct {
			Message string            `json:"message"`
			Data    map[string]string `json:"data"`
		}
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &result), recorder.Body.String())
		require.Equal(t, "success", result.Message)
		require.Equal(t, "950.00", result.Data["money"])
		tradeNo := result.Data["out_trade_no"]
		require.NotEmpty(t, tradeNo)
		order := model.GetTopUpByTradeNo(tradeNo)
		require.NotNil(t, order)
		require.EqualValues(t, 95000, order.InvoiceCheckoutFen)
		return tradeNo
	}
	discountedTradeNo, otherTradeNo := checkout(), checkout()
	client := GetEpayClient()
	require.NotNil(t, client)
	notify := func(tradeNo, money, receipt string, tamper bool) string {
		params, err := client.SignParams(map[string]string{
			"type": "alipay", "money": money, "out_trade_no": tradeNo,
			"trade_no": receipt, "trade_status": epay.StatusTradeSuccess,
		})
		require.NoError(t, err)
		if tamper {
			params["money"] = "950.00"
		}
		form := url.Values{}
		for key, value := range params {
			form.Set(key, value)
		}
		request := httptest.NewRequest(http.MethodPost, notifyPath, strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusOK, recorder.Code)
		return recorder.Body.String()
	}

	const receipt = "provider-receipt"
	require.Equal(t, "fail", notify(discountedTradeNo, "949.99", receipt, true))
	quota, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Zero(t, quota)

	// A signed payment without its receipt can credit the wallet before the
	// invoice ledger receives enough evidence. A mismatched amount cannot fill it.
	require.Equal(t, "success", notify(discountedTradeNo, "950.00", "", false))
	require.Equal(t, "success", notify(discountedTradeNo, "949.99", receipt, false))
	order := model.GetTopUpByTradeNo(discountedTradeNo)
	require.NotNil(t, order)
	require.Equal(t, common.TopUpStatusSuccess, order.Status)
	_, err = model.VerifyAccountInvoicePayment(user.Id, admin.Id, model.AccountInvoiceReconcileInput{
		TopUpID: order.Id, PaidFen: 950000, PaidAt: order.CompleteTime, EvidenceReference: receipt, Note: "Entered amount has an extra digit",
	})
	require.ErrorIs(t, err, model.ErrAccountInvoicePaymentMismatch)
	balance, err := model.GetAccountInvoiceBalance(user.Id)
	require.NoError(t, err)
	require.Empty(t, balance)
	var auditCount int64
	require.NoError(t, db.Model(&model.AccountInvoiceAction{}).Count(&auditCount).Error)
	require.Zero(t, auditCount)
	require.Equal(t, "success", notify(discountedTradeNo, "950.00", receipt, false))
	require.Equal(t, "success", notify(discountedTradeNo, "950", receipt, false))
	var funding []model.AccountInvoiceFunding
	require.NoError(t, db.Find(&funding).Error)
	require.Len(t, funding, 1)
	require.EqualValues(t, 95000, funding[0].PaidFen)
	require.Equal(t, order.Id, funding[0].TopUpID)
	balance, err = model.GetAccountInvoiceBalance(user.Id)
	require.NoError(t, err)
	require.Equal(t, model.AccountInvoiceBalance{VerifiedPaidFen: 95000, AvailableFen: 95000}, balance)
	quota, err = model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, 1000*int(common.QuotaPerUnit), quota)

	// Reusing provider evidence on a second order cannot create more invoiceable funds.
	require.Equal(t, "success", notify(otherTradeNo, "950.00", receipt, false))
	require.NoError(t, db.Find(&funding).Error)
	require.Len(t, funding, 1)

	// A failed invoice ledger write requests a retry after the payment commits.
	retryTradeNo := checkout()
	const retryReceipt = "retry-provider-receipt"
	const unavailableFunding = "unavailable_invoice_fundings"
	require.NoError(t, db.Migrator().RenameTable(&model.AccountInvoiceFunding{}, unavailableFunding))
	require.Equal(t, "fail", notify(retryTradeNo, "950.00", retryReceipt, false))
	order = model.GetTopUpByTradeNo(retryTradeNo)
	require.NotNil(t, order)
	require.Equal(t, common.TopUpStatusSuccess, order.Status)
	settledQuota, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, 3000*int(common.QuotaPerUnit), settledQuota)

	require.NoError(t, db.Migrator().RenameTable(unavailableFunding, &model.AccountInvoiceFunding{}))
	require.Equal(t, "success", notify(retryTradeNo, "950.00", retryReceipt, false))
	require.NoError(t, db.Where("top_up_id = ?", order.Id).Find(&funding).Error)
	require.Len(t, funding, 1)
	require.EqualValues(t, 95000, funding[0].PaidFen)
	quota, err = model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, settledQuota, quota)
}
