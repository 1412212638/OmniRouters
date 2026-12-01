package router

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAccountInvoicingRoutesProtectIdentityAndDocuments(t *testing.T) {
	oldOptions := common.OptionMap
	common.OptionMap = make(map[string]string)
	t.Cleanup(func() { common.OptionMap = oldOptions })
	oldDB, oldLogDB := model.DB, model.LOG_DB
	oldMainType, oldLogType := common.MainDatabaseType(), common.LogDatabaseType()
	oldRedisEnabled := common.RedisEnabled
	t.Cleanup(func() {
		model.DB, model.LOG_DB = oldDB, oldLogDB
		common.SetDatabaseTypes(oldMainType, oldLogType)
		common.RedisEnabled = oldRedisEnabled
	})
	common.RedisEnabled = false
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	t.Setenv("REAL_NAME_ENCRYPTION_KEY", "invoice-router-test-key")
	t.Setenv("ACCOUNT_INVOICING_MODE", "enabled")
	db, err := gorm.Open(sqlite.Open("file:invoice_routes?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	dbConn, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = dbConn.Close() })
	dbConn.SetMaxOpenConns(1)
	model.DB, model.LOG_DB = db, db
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.User{}, &model.RealNameVerification{}, &model.TopUp{}, &model.Log{}, &model.AuditLog{},
		&model.AccountInvoice{}, &model.AccountInvoiceFunding{}, &model.AccountInvoiceAllocation{}, &model.AccountInvoiceAction{}, &model.AccountInvoiceDocument{},
		&model.AccountInvoiceEmailDelivery{}))

	newUser := func(name string, role int) model.User {
		t.Helper()
		user := model.User{Username: name, AffCode: name, Role: role, Status: common.UserStatusEnabled, Group: "default"}
		require.NoError(t, db.Create(&user).Error)
		return user
	}
	buyer := newUser("buyer", common.RoleCommonUser)
	other := newUser("other", common.RoleCommonUser)
	admin := newUser("finance", common.RoleAdminUser)
	peer := newUser("peer", common.RoleAdminUser)
	name, err := service.EncryptRealName("本地测试个人")
	require.NoError(t, err)
	identity, err := service.EncryptRealName("private-identity-number")
	require.NoError(t, err)
	require.NoError(t, model.SaveRealNameVerification(&model.RealNameVerification{
		UserID: buyer.Id, Type: service.RealNameTypePersonal, Status: service.RealNameStatusVerified, PersonalNameCipher: name, PersonalIDCardCipher: identity,
	}))
	fundedTopup := model.TopUp{Id: 101, UserId: buyer.Id, TradeNo: "=buyer-order", PaymentProvider: model.PaymentProviderEpay,
		Status: common.TopUpStatusSuccess, InvoiceCheckoutFen: 95000, CompleteTime: common.GetTimestamp()}
	require.NoError(t, db.Create(&fundedTopup).Error)
	peerTopup := model.TopUp{UserId: peer.Id, TradeNo: "peer-confidential-order", PaymentProvider: model.PaymentProviderEpay, Status: common.TopUpStatusSuccess}
	require.NoError(t, db.Create(&peerTopup).Error)
	otherTopup := model.TopUp{UserId: other.Id, TradeNo: "other-legacy-order", PaymentProvider: model.PaymentProviderEpay, Status: common.TopUpStatusSuccess}
	require.NoError(t, db.Create(&otherTopup).Error)
	require.NoError(t, db.Create(&model.AccountInvoiceFunding{UserID: buyer.Id, TopUpID: 101, PaidFen: 95000, PaidAt: common.GetTimestamp(), Source: "test", EvidenceKey: "payment-proof"}).Error)
	peerRecord := model.AccountInvoice{UserID: peer.Id, RequestKey: "peer-request", Status: model.AccountInvoiceStatusPending, AmountFen: 100}
	require.NoError(t, db.Create(&peerRecord).Error)

	engine := gin.New()
	engine.Use(sessions.Sessions("session", cookie.NewStore([]byte("test-only-invoice-router-key"))))
	engine.GET("/test-session/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		require.NoError(t, err)
		user, err := model.GetUserById(id, false)
		require.NoError(t, err)
		session := sessions.Default(c)
		session.Set("id", user.Id)
		session.Set("username", user.Username)
		session.Set("role", user.Role)
		session.Set("status", user.Status)
		session.Set("group", user.Group)
		require.NoError(t, session.Save())
		c.Status(http.StatusNoContent)
	})
	SetApiRouter(engine)
	login := func(user model.User) *http.Cookie {
		t.Helper()
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/test-session/%d", user.Id), nil))
		require.Equal(t, http.StatusNoContent, response.Code)
		return response.Result().Cookies()[0]
	}
	buyerCookie, otherCookie, adminCookie := login(buyer), login(other), login(admin)
	var adminWriteCount int64
	call := func(method, path string, user model.User, cookie *http.Cookie, contentType string, body io.Reader) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, body)
		if cookie != nil {
			request.AddCookie(cookie)
			request.Header.Set("New-Api-User", strconv.Itoa(user.Id))
		}
		if contentType != "" {
			request.Header.Set("Content-Type", contentType)
		}
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if method == http.MethodPost && user.Id == admin.Id {
			adminWriteCount++
			require.Eventually(t, func() bool {
				var count int64
				err := db.Model(&model.Log{}).Where("user_id = ? AND type = ?", admin.Id, model.LogTypeManage).Count(&count).Error
				return err == nil && count == adminWriteCount
			}, time.Second, 10*time.Millisecond, "wait for the asynchronous admin audit before releasing the test database")
		}
		return response
	}
	post := func(path string, user model.User, cookie *http.Cookie, data any) *httptest.ResponseRecorder {
		t.Helper()
		body, err := common.Marshal(data)
		require.NoError(t, err)
		return call(http.MethodPost, path, user, cookie, "application/json", bytes.NewReader(body))
	}
	const personalPath = "/api/user/self/account-invoices"
	const adminPath = "/api/account-invoices/admin"
	getSummary := func(user model.User, cookie *http.Cookie) map[string]any {
		t.Helper()
		path := personalPath + "/summary?user_id=" + strconv.Itoa(buyer.Id)
		response := call(http.MethodGet, path, user, cookie, "", nil)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		var result struct {
			Success bool           `json:"success"`
			Data    map[string]any `json:"data"`
		}
		require.NoError(t, common.Unmarshal(response.Body.Bytes(), &result))
		require.True(t, result.Success)
		return result.Data
	}

	anonymous := call(http.MethodGet, personalPath+"/summary", model.User{}, nil, "", nil)
	require.Equal(t, http.StatusUnauthorized, anonymous.Code)
	unverified := post(personalPath, other, otherCookie, gin.H{"amount_fen": 100, "request_key": "unverified"})
	require.Equal(t, http.StatusForbidden, unverified.Code)
	require.Contains(t, unverified.Body.String(), "identity_required")
	request := gin.H{"amount_fen": 95000, "request_key": "buyer-demo", "user_id": other.Id, "name": "forged-buyer", "delivery_email": "forged@example.com"}
	checkout := model.TopUp{UserId: buyer.Id, TradeNo: "invoice-verified-checkout", Status: common.TopUpStatusSuccess,
		PaymentProvider: model.PaymentProviderEpay, PaymentMethod: "alipay", InvoiceCheckoutFen: 95000}
	require.NoError(t, db.Create(&checkout).Error)
	mismatchedPayment := post(adminPath+"/payments/verify", admin, adminCookie, gin.H{
		"user_id": buyer.Id, "topup_id": checkout.Id, "paid_fen": 950000, "paid_at": common.GetTimestamp(),
		"evidence_reference": "invoice-gateway-receipt", "note": "Payment evidence reviewed",
	})
	require.Equal(t, http.StatusConflict, mismatchedPayment.Code, mismatchedPayment.Body.String())
	require.Contains(t, mismatchedPayment.Body.String(), `"code":"invoice_payment_mismatch"`)

	// Reading an owner's recharge trail does not require verification or a bound email.
	readSelfLedger := call(http.MethodGet, personalPath+"/funding?user_id="+strconv.Itoa(buyer.Id), other, otherCookie, "", nil)
	require.Equal(t, http.StatusOK, readSelfLedger.Code, readSelfLedger.Body.String())
	require.Contains(t, readSelfLedger.Body.String(), otherTopup.TradeNo)
	require.NotContains(t, readSelfLedger.Body.String(), fundedTopup.TradeNo)
	require.Equal(t, http.StatusUnauthorized, call(http.MethodGet, personalPath+"/funding", model.User{}, nil, "", nil).Code)
	readFunding := func(prefix string, orderID int, user model.User, cookie *http.Cookie) *httptest.ResponseRecorder {
		return call(http.MethodGet, prefix+"/funding/"+strconv.Itoa(orderID), user, cookie, "", nil)
	}
	require.Equal(t, http.StatusNotFound, readFunding(personalPath, fundedTopup.Id, other, otherCookie).Code)
	require.Equal(t, http.StatusNotFound, readFunding(adminPath, peerTopup.Id, admin, adminCookie).Code)
	adminLedger := call(http.MethodGet, adminPath+"/funding?status=pending", admin, adminCookie, "", nil)
	require.Equal(t, http.StatusOK, adminLedger.Code, adminLedger.Body.String())
	require.Contains(t, adminLedger.Body.String(), checkout.TradeNo)
	require.NotContains(t, adminLedger.Body.String(), fundedTopup.TradeNo)
	require.NotContains(t, adminLedger.Body.String(), peerTopup.TradeNo)
	csv := call(http.MethodGet, personalPath+"/funding/export?status=verified", buyer, buyerCookie, "", nil)
	require.Equal(t, http.StatusOK, csv.Code, csv.Body.String())
	require.Contains(t, csv.Header().Get("Content-Type"), "text/csv")
	require.Contains(t, csv.Body.String(), "'=buyer-order")
	require.Contains(t, csv.Body.String(), "950.00")
	require.NotContains(t, csv.Body.String(), checkout.TradeNo)
	require.NotContains(t, csv.Body.String(), peerTopup.TradeNo)
	require.Equal(t, http.StatusBadRequest, call(http.MethodGet, personalPath+"/funding?start_time=22&end_time=20", buyer, buyerCookie, "", nil).Code)
	require.Equal(t, http.StatusForbidden, call(http.MethodGet, adminPath+"/funding/export?user_id="+strconv.Itoa(peer.Id), admin, adminCookie, "", nil).Code)
	withoutEmail := getSummary(buyer, buyerCookie)
	require.Equal(t, false, withoutEmail["has_bound_email"])
	require.Equal(t, false, withoutEmail["can_apply"])
	require.NotContains(t, withoutEmail, "delivery_email")
	require.Contains(t, withoutEmail, "profile")
	missingEmail := post(personalPath, buyer, buyerCookie, request)
	require.Equal(t, http.StatusForbidden, missingEmail.Code, missingEmail.Body.String())
	require.Contains(t, missingEmail.Body.String(), `"code":"email_required"`)
	balance, err := model.GetAccountInvoiceBalance(buyer.Id)
	require.NoError(t, err)
	require.Equal(t, model.AccountInvoiceBalance{VerifiedPaidFen: 95000, AvailableFen: 95000}, balance)

	require.NoError(t, db.Model(&buyer).UpdateColumn("email", " Buyer@Example.com ").Error)
	bound := getSummary(buyer, buyerCookie)
	require.Equal(t, true, bound["has_bound_email"])
	require.Equal(t, true, bound["can_apply"])
	require.Equal(t, "buyer@example.com", bound["delivery_email"])
	require.NoError(t, db.Model(&other).UpdateColumn("email", "other@example.com").Error)
	otherSummary := getSummary(other, otherCookie)
	require.Equal(t, true, otherSummary["has_bound_email"])
	require.Equal(t, false, otherSummary["can_apply"])
	require.Equal(t, "other@example.com", otherSummary["delivery_email"])
	require.NotContains(t, otherSummary, "profile")

	application := post(personalPath, buyer, buyerCookie, request)
	require.Equal(t, http.StatusOK, application.Code, application.Body.String())
	var result struct {
		Success bool                 `json:"success"`
		Data    model.AccountInvoice `json:"data"`
	}
	require.NoError(t, common.Unmarshal(application.Body.Bytes(), &result))
	require.True(t, result.Success)
	require.Greater(t, result.Data.ID, int64(0))
	require.Equal(t, buyer.Id, result.Data.UserID)
	id := strconv.FormatInt(result.Data.ID, 10)
	selfDetail := call(http.MethodGet, personalPath+"/"+id, buyer, buyerCookie, "", nil)
	require.Equal(t, http.StatusOK, selfDetail.Code, selfDetail.Body.String())
	require.Contains(t, selfDetail.Body.String(), fundedTopup.TradeNo)
	require.Contains(t, selfDetail.Body.String(), `"actor_kind":"self"`)
	require.NotContains(t, selfDetail.Body.String(), `"actor_id"`)
	require.NotContains(t, selfDetail.Body.String(), `"funding_id"`)
	require.NotContains(t, selfDetail.Body.String(), "private-identity-number")
	require.Equal(t, http.StatusNotFound, call(http.MethodGet, personalPath+"/"+id, other, otherCookie, "", nil).Code)
	linkedFunding := readFunding(personalPath, fundedTopup.Id, buyer, buyerCookie)
	require.Equal(t, http.StatusOK, linkedFunding.Code, linkedFunding.Body.String())
	require.Contains(t, linkedFunding.Body.String(), `"invoice_id":`+id)
	require.Contains(t, linkedFunding.Body.String(), `"reserved_fen":95000`)
	require.NotContains(t, linkedFunding.Body.String(), `"actions"`)
	adminDetail := call(http.MethodGet, adminPath+"/"+id, admin, adminCookie, "", nil)
	require.Equal(t, http.StatusOK, adminDetail.Code, adminDetail.Body.String())
	require.Contains(t, adminDetail.Body.String(), "本地测试个人")
	require.NotContains(t, adminDetail.Body.String(), "forged-buyer")
	require.NotContains(t, adminDetail.Body.String(), "private-identity-number")
	require.NotContains(t, adminDetail.Body.String(), identity)
	require.Contains(t, adminDetail.Header().Get("Cache-Control"), "no-store")
	peerDetail := call(http.MethodGet, adminPath+"/"+strconv.FormatInt(peerRecord.ID, 10), admin, adminCookie, "", nil)
	require.Equal(t, http.StatusForbidden, peerDetail.Code)
	adminList := call(http.MethodGet, adminPath+"?p=1&page_size=20", admin, adminCookie, "", nil)
	require.Equal(t, http.StatusOK, adminList.Code)
	require.Contains(t, adminList.Body.String(), `"total":1`)
	nonAdmin := call(http.MethodGet, adminPath+"/"+id, buyer, buyerCookie, "", nil)
	require.Contains(t, nonAdmin.Body.String(), `"success":false`)
	require.NotContains(t, nonAdmin.Body.String(), "本地测试个人")

	start := post(adminPath+"/"+id+"/actions", admin, adminCookie, gin.H{"action": "start_processing", "expected_status": "pending", "expected_version": 1, "note": "private-review-step"})
	require.Equal(t, http.StatusOK, start.Code, start.Body.String())
	var form bytes.Buffer
	multipartBody := multipart.NewWriter(&form)
	for key, value := range map[string]string{"action": "issue", "expected_status": "processing", "expected_version": "2", "invoice_number": "TEST-INVOICE-001"} {
		require.NoError(t, multipartBody.WriteField(key, value))
	}
	file, err := multipartBody.CreateFormFile("document", "invoice.pdf")
	require.NoError(t, err)
	pdf := "%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\nxref\n0 2\n0000000000 65535 f \n0000000009 00000 n \ntrailer\n<< /Size 2 /Root 1 0 R >>\nstartxref\n45\n%%EOF\n"
	_, err = io.WriteString(file, pdf)
	require.NoError(t, err)
	require.NoError(t, multipartBody.Close())
	t.Setenv("ACCOUNT_INVOICING_MODE", "prepare")
	preventIssue := call(http.MethodPost, adminPath+"/"+id+"/actions", admin, adminCookie, multipartBody.FormDataContentType(), bytes.NewReader(form.Bytes()))
	require.Equal(t, http.StatusNotFound, preventIssue.Code, preventIssue.Body.String())
	require.Contains(t, preventIssue.Body.String(), "invoice_disabled")
	preventRetry := post(adminPath+"/"+id+"/email/retry", admin, adminCookie, gin.H{"expected_attempts": 1})
	require.Equal(t, http.StatusNotFound, preventRetry.Code, preventRetry.Body.String())
	require.Contains(t, preventRetry.Body.String(), "invoice_disabled")
	t.Setenv("ACCOUNT_INVOICING_MODE", "enabled")
	issued := call(http.MethodPost, adminPath+"/"+id+"/actions", admin, adminCookie, multipartBody.FormDataContentType(), &form)
	require.Equal(t, http.StatusOK, issued.Code, issued.Body.String())
	customerIssued := call(http.MethodGet, personalPath+"/"+id, buyer, buyerCookie, "", nil)
	require.Equal(t, http.StatusOK, customerIssued.Code, customerIssued.Body.String())
	require.Contains(t, customerIssued.Body.String(), `"email_delivery"`)
	for _, private := range []string{"private-review-step", `"attempts"`, `"error_code"`, admin.Username, `"actor_role"`, `"actor_id"`} {
		require.NotContains(t, customerIssued.Body.String(), private)
	}
	matching := call(http.MethodGet, adminPath+"?trade_no=%3Dbuyer-order&invoice_number=TEST-INVOICE-001&invoice_id="+id, admin, adminCookie, "", nil)
	require.Equal(t, http.StatusOK, matching.Code, matching.Body.String())
	require.Contains(t, matching.Body.String(), `"total":1`)
	wrongNumber := call(http.MethodGet, adminPath+"?trade_no=wrong&invoice_id="+id, admin, adminCookie, "", nil)
	require.Equal(t, http.StatusOK, wrongNumber.Code)
	require.Contains(t, wrongNumber.Body.String(), `"total":0`)
	privatePath := personalPath + "/" + id + "/document"
	down := call(http.MethodGet, privatePath, buyer, buyerCookie, "", nil)
	require.Equal(t, http.StatusOK, down.Code, down.Body.String())
	require.Equal(t, "application/pdf", down.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", down.Header().Get("X-Content-Type-Options"))
	require.Equal(t, pdf, down.Body.String())
	wrongOwner := call(http.MethodGet, privatePath, other, otherCookie, "", nil)
	require.Equal(t, http.StatusNotFound, wrongOwner.Code)
	require.NotContains(t, wrongOwner.Body.String(), "%PDF")
	tooMuch := post(personalPath, buyer, buyerCookie, gin.H{"amount_fen": 100, "request_key": "already-invoiced"})
	require.Equal(t, http.StatusConflict, tooMuch.Code, tooMuch.Body.String())
	require.Contains(t, tooMuch.Body.String(), "invoice_insufficient")

	root := newUser("invoicing-settings", common.RoleRootUser)
	rootCookie := login(root)
	setMode := func(mode string, wantSuccess bool) {
		t.Helper()
		body, err := common.Marshal(gin.H{"key": operation_setting.AccountInvoicingModeOption, "value": mode})
		require.NoError(t, err)
		resp := call(http.MethodPut, "/api/option/", root, rootCookie, "application/json", bytes.NewReader(body))
		var result struct{ Success bool }
		require.NoError(t, common.Unmarshal(resp.Body.Bytes(), &result), resp.Body.String())
		require.Equal(t, wantSuccess, result.Success, resp.Body.String())
	}
	setMode("prepare", true)
	setMode("invalid", false)
	var saved model.Option
	require.NoError(t, db.First(&saved, &model.Option{Key: operation_setting.AccountInvoicingModeOption}).Error)
	require.Equal(t, "prepare", saved.Value)
	require.Equal(t, http.StatusNotFound, call(http.MethodGet, personalPath+"/summary", buyer, buyerCookie, "", nil).Code)
	require.Equal(t, http.StatusOK, call(http.MethodGet, adminPath+"/"+id, admin, adminCookie, "", nil).Code)
	setMode("disabled", true)
	require.Equal(t, http.StatusNotFound, call(http.MethodGet, adminPath+"/"+id, admin, adminCookie, "", nil).Code)
	setMode("enabled", true)
	require.Equal(t, http.StatusOK, call(http.MethodGet, personalPath+"/summary", buyer, buyerCookie, "", nil).Code)
}
