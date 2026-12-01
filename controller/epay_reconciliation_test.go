package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEpayPollWalletLifecycle(t *testing.T) {
	setupEpayCallbackTest(t)
	t.Setenv("ACCOUNT_INVOICING_MODE", "prepare")
	oldLog, oldRedis := model.LOG_DB, common.RedisEnabled
	mainDB, logDB := common.MainDatabaseType(), common.LogDatabaseType()
	t.Cleanup(func() { model.LOG_DB = oldLog; common.RedisEnabled = oldRedis; common.SetDatabaseTypes(mainDB, logDB) })
	db := setupModelListControllerTestDB(t)
	conn, err := db.DB()
	require.NoError(t, err)
	conn.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(&model.TopUp{}, &model.WalletFundingEntry{}, &model.Log{}, &model.AccountInvoiceFunding{}))
	payer := model.User{Id: 81, Username: "poll-payer", Status: common.UserStatusEnabled, Group: "default"}
	require.NoError(t, db.Create(&payer).Error)
	now := time.Now()
	addOrder := func(ref string, age time.Duration, provider string) {
		t.Helper()
		require.NoError(t, db.Create(&model.TopUp{UserId: payer.Id, PaymentProvider: provider, TradeNo: ref, Money: 9.5, Amount: 10, PaymentMethod: "alipay", Status: common.TopUpStatusPending, CreateTime: now.Add(-age).Unix(), InvoiceCheckoutFen: 950}).Error)
	}
	addOrder("paid", time.Hour, model.PaymentProviderEpay)
	addOrder("old", 25*time.Hour, model.PaymentProviderEpay)
	addOrder("absent", 7*time.Hour, model.PaymentProviderEpay)
	addOrder("amount", 48*time.Hour, model.PaymentProviderEpay)
	addOrder("fresh", time.Minute, model.PaymentProviderEpay)
	addOrder("recent-unpaid", time.Hour, model.PaymentProviderEpay)
	addOrder("foreign", 48*time.Hour, model.PaymentProviderStripe)
	addOrder("USR81NOlegacy", 50*time.Hour, "")
	addOrder("gateway-error", 48*time.Hour, model.PaymentProviderEpay)
	calls := make(map[string]int)
	queryInFlight := make(chan struct{})
	allowReply := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/gateway/api.php" || r.URL.Query().Get("act") != "order" || r.URL.Query().Get("key") != "test-key" {
			w.WriteHeader(403)
			return
		}
		ref := r.URL.Query().Get("out_trade_no")
		calls[ref]++
		fields := map[string]any{"pid": "epay_id", "code": 1, "trade_no": "receipt-" + ref, "out_trade_no": ref, "money": "9.50", "type": "alipay", "status": 1}
		switch ref {
		case "race-paid":
			close(queryInFlight)
			select {
			case <-allowReply:
			case <-r.Context().Done():
				return
			}
		case "recent-unpaid", "old":
			fields["status"] = 0
		case "absent":
			fields = map[string]any{"code": -1, "msg": "订单号不存在"}
		case "amount":
			fields["money"] = "10.00"
		case "gateway-error":
			w.WriteHeader(502)
			return
		}
		body, _ := common.Marshal(fields)
		_, _ = w.Write(body)
	}))
	defer server.Close()
	operation_setting.PayAddress = server.URL + "/gateway/"
	operation_setting.EpayKey = "test-key"
	operation_setting.GetPaymentSetting().EpaySignType = operation_setting.EpaySignTypeMD5
	client := GetEpayClient()
	require.NotNil(t, client)
	ctx := context.Background()
	summary, err := runEpayOrderPoll(ctx, client, server.Client(), now)
	require.Error(t, err)
	require.Equal(t, epayPollSummary{Checked: 7, Paid: 2, Expired: 2, Errors: 2}, summary)
	quota := func() int { q, e := model.GetUserQuota(payer.Id, true); require.NoError(t, e); return q }
	require.Equal(t, 20*int(common.QuotaPerUnit), quota())
	require.Zero(t, calls["foreign"])
	require.Zero(t, calls["fresh"])
	for _, ref := range []string{"amount", "gateway-error", "recent-unpaid"} {
		require.Equal(t, common.TopUpStatusPending, model.GetTopUpByTradeNo(ref).Status)
	}
	for _, ref := range []string{"absent", "old"} {
		require.Equal(t, common.TopUpStatusExpired, model.GetTopUpByTradeNo(ref).Status)
	}
	var evidenceCount int64
	require.NoError(t, db.Model(&model.AccountInvoiceFunding{}).Count(&evidenceCount).Error)
	require.EqualValues(t, 2, evidenceCount)
	router := gin.New()
	router.POST("/notify", EpayNotify)
	callback := func(ref, money string) string {
		receipt := "receipt-" + ref
		if ref == "race-paid" {
			receipt = ""
		} // The query supplies the missing receipt.
		params, e := client.SignParams(map[string]string{"trade_status": epay.StatusTradeSuccess, "out_trade_no": ref, "trade_no": receipt, "type": "alipay", "money": money})
		require.NoError(t, e)
		form := url.Values{}
		for k, v := range params {
			form.Set(k, v)
		}
		req := httptest.NewRequest(http.MethodPost, "/notify", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Body.String()
	}
	require.Equal(t, "success", callback("paid", "9.50"))
	require.Equal(t, "fail", callback("old", "9.49"))
	require.Equal(t, "success", callback("old", "9.50"))
	require.Equal(t, "success", callback("old", "9.50"))
	require.Equal(t, 30*int(common.QuotaPerUnit), quota())
	// Lose the invoice ledger after a query-confirmed payment. A restart must
	// resume the evidence write without querying or crediting that order twice.
	require.NoError(t, db.Migrator().RenameTable(&model.AccountInvoiceFunding{}, "paused_evidence"))
	addOrder("retry-evidence", time.Hour, model.PaymentProviderEpay)
	_, err = runEpayOrderPoll(ctx, client, server.Client(), now)
	require.Error(t, err)
	order := model.GetTopUpByTradeNo("retry-evidence")
	require.Equal(t, common.TopUpStatusSuccess, order.Status)
	require.NotEmpty(t, order.EpayPollReceipt)
	require.NoError(t, db.Migrator().RenameTable("paused_evidence", &model.AccountInvoiceFunding{}))
	_, err = runEpayOrderPoll(ctx, client, server.Client(), now.Add(65*time.Second))
	require.NoError(t, err)
	require.Empty(t, model.GetTopUpByTradeNo("retry-evidence").EpayPollReceipt)
	require.Equal(t, 1, calls["retry-evidence"])
	// fresh is now eligible and the error orders are still backed off.
	require.Equal(t, 50*int(common.QuotaPerUnit), quota())
	addOrder("race-paid", time.Hour, model.PaymentProviderEpay)
	finished := make(chan error, 1)
	pollCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	go func() {
		_, e := runEpayOrderPoll(pollCtx, client, server.Client(), now.Add(65*time.Second))
		finished <- e
	}()
	select {
	case <-queryInFlight:
	case <-pollCtx.Done():
		t.Fatal("poll never reached gateway")
	}
	result := callback("race-paid", "9.50")
	close(allowReply)
	require.NoError(t, <-finished)
	require.Equal(t, "success", result)
	require.Equal(t, 60*int(common.QuotaPerUnit), quota())
	var credits int64
	require.NoError(t, db.Model(&model.WalletFundingEntry{}).Where("reference = ?", "race-paid").Count(&credits).Error)
	require.EqualValues(t, 1, credits)
	var receipts int64
	require.NoError(t, db.Model(&model.AccountInvoiceFunding{}).Where("top_up_id = ?", model.GetTopUpByTradeNo("race-paid").Id).Count(&receipts).Error)
	require.EqualValues(t, 1, receipts)
	require.Equal(t, "success", callback("absent", "9.50"))
	require.Equal(t, "success", callback("absent", "9.50"))
	require.Equal(t, 70*int(common.QuotaPerUnit), quota())
}

func TestEpayQueryRSAValidatesIdentityAndSignature(t *testing.T) {
	merchantPrivate, merchantPublic := newEpayRSAKeyPairForTest(t)
	platformPrivate, platformPublic := newEpayRSAKeyPairForTest(t)
	gateway, err := epay.NewClient(&epay.Config{SignType: epay.SignTypeRSA, PartnerID: "42", MerchantPrivateKey: platformPrivate, PlatformPublicKey: merchantPublic}, "https://gateway.test")
	require.NoError(t, err)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/pay/query" || r.ParseForm() != nil {
			w.WriteHeader(400)
			return
		}
		params := map[string]string{}
		for k := range r.PostForm {
			params[k] = r.PostForm.Get(k)
		}
		verified, e := gateway.Verify(params)
		if e != nil || !verified.VerifyStatus {
			w.WriteHeader(403)
			return
		}
		reference := params["out_trade_no"]
		if reference == "missing" || reference == "invalid-key" {
			msg := "订单不存在"
			if reference == "invalid-key" {
				msg = "商户密钥错误"
			}
			body, _ := common.Marshal(map[string]any{"code": -1, "msg": msg})
			_, _ = w.Write(body)
			return
		}
		out := reference
		if reference == "other-order" {
			out = "different"
		}
		signed, e := gateway.SignParams(map[string]string{"code": "0", "trade_no": "receipt", "out_trade_no": out, "status": "1", "money": "9.50"})
		if e != nil {
			w.WriteHeader(500)
			return
		}
		if reference == "bad-signature" {
			signed["money"] = "9.51"
		}
		body, _ := common.Marshal(signed)
		_, _ = w.Write(body)
	}))
	defer server.Close()
	client, err := epay.NewClient(&epay.Config{SignType: epay.SignTypeRSA, PartnerID: "42", MerchantPrivateKey: merchantPrivate, PlatformPublicKey: platformPublic}, server.URL)
	require.NoError(t, err)
	fields, err := queryEpayOrder(context.Background(), client, "real-order", server.Client())
	require.NoError(t, err)
	require.Equal(t, "9.50", fields["money"])
	_, err = queryEpayOrder(context.Background(), client, "missing", server.Client())
	require.ErrorIs(t, err, errEpayOrderMissing)
	for _, ref := range []string{"other-order", "bad-signature", "invalid-key"} {
		_, err = queryEpayOrder(context.Background(), client, ref, server.Client())
		require.Error(t, err)
		require.NotErrorIs(t, err, errEpayOrderMissing)
	}
}
