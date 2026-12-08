package controller

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

func canAdministerAccountInvoiceUser(c *gin.Context, userID int) bool {
	if userID <= 0 {
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return false
	}
	user, err := model.GetUserById(userID, false)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return false
	}
	if !canManageTargetRole(c.GetInt("role"), user.Role) {
		accountInvoiceFailure(c, http.StatusForbidden, "invoice_forbidden", "You cannot manage this user's invoices.")
		return false
	}
	return true
}

func adminAccountInvoiceTarget(c *gin.Context) (int64, int, bool) {
	id, ok := accountInvoiceID(c)
	if !ok {
		return 0, 0, false
	}
	userID, err := model.GetAccountInvoiceOwnerID(id)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return 0, 0, false
	}
	return id, userID, canAdministerAccountInvoiceUser(c, userID)
}

func ListAdminAccountInvoices(c *gin.Context) {
	userID, roleBelow, ok := accountInvoiceViewerScope(c, true)
	if !ok {
		return
	}
	listAccountInvoiceRecords(c, model.AccountInvoiceListFilter{UserID: userID, TargetRoleBelow: roleBelow})
}

func GetAdminAccountInvoice(c *gin.Context) {
	id, _, ok := adminAccountInvoiceTarget(c)
	if !ok {
		return
	}
	details, err := model.GetAccountInvoiceDetailsContext(c.Request.Context(), id, 0)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	profile, err := readAccountInvoiceProfile(details.ProfileCipher)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, struct {
		*model.AccountInvoiceDetails
		Profile *accountInvoiceProfile `json:"profile,omitempty"`
	}{AccountInvoiceDetails: details, Profile: profile})
}

func readAdminAccountInvoiceAction(c *gin.Context) (model.AccountInvoiceUpdateInput, bool) {
	var request accountInvoiceChange
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mediaType != "multipart/form-data" {
		if !readAccountInvoiceJSON(c, &request) {
			return model.AccountInvoiceUpdateInput{}, false
		}
		return request.input(), true
	}
	var input model.AccountInvoiceUpdateInput
	maxBytes := int64(model.MaxAccountInvoiceDocumentBytes + accountInvoiceJSONLimit)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
	err := c.Request.ParseMultipartForm(model.MaxAccountInvoiceDocumentBytes)
	if form := c.Request.MultipartForm; form != nil {
		defer form.RemoveAll()
	}
	if err != nil {
		accountInvoiceBadBody(c, err)
		return input, false
	}
	form := c.Request.MultipartForm
	request.Action = c.Request.PostForm.Get("action")
	request.ExpectedStatus = c.Request.PostForm.Get("expected_status")
	request.Note = c.Request.PostForm.Get("note")
	request.InvoiceNumber = c.Request.PostForm.Get("invoice_number")
	request.ExpectedVersion, err = strconv.ParseInt(c.Request.PostForm.Get("expected_version"), 10, 64)
	files := form.File["document"]
	if err != nil || request.Action != model.AccountInvoiceActionIssue || len(files) != 1 || len(form.File) != 1 {
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return input, false
	}
	if files[0].Size > model.MaxAccountInvoiceDocumentBytes {
		accountInvoiceBadBody(c, &http.MaxBytesError{Limit: model.MaxAccountInvoiceDocumentBytes})
		return input, false
	}
	file, err := files[0].Open()
	if err != nil {
		handleAccountInvoiceError(c, err)
		return input, false
	}
	defer file.Close()
	input = request.input()
	input.Document, err = io.ReadAll(io.LimitReader(file, model.MaxAccountInvoiceDocumentBytes+1))
	if err != nil {
		handleAccountInvoiceError(c, err)
		return input, false
	}
	return input, true
}

func UpdateAdminAccountInvoice(c *gin.Context) {
	id, _, ok := adminAccountInvoiceTarget(c)
	if !ok {
		return
	}
	input, ok := readAdminAccountInvoiceAction(c)
	if !ok {
		return
	}
	switch input.Action {
	case model.AccountInvoiceActionIssue:
		if !operation_setting.IsAccountInvoicingEnabled() {
			accountInvoiceFailure(c, http.StatusNotFound, "invoice_disabled", "Account invoicing is unavailable.")
			return
		}
	case model.AccountInvoiceActionStartProcessing, model.AccountInvoiceActionRequestInfo, model.AccountInvoiceActionReject:
	default:
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return
	}
	c.Set("audit_action", "invoice."+input.Action)
	c.Set("audit_category", "operation")
	invoice, err := model.UpdateAccountInvoice(id, c.GetInt("id"), true, input)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	if input.Action == model.AccountInvoiceActionIssue {
		service.WakeAccountInvoiceEmailWorker()
	}
	common.ApiSuccess(c, invoice)
}

func RetryAdminAccountInvoiceEmail(c *gin.Context) {
	id, _, ok := adminAccountInvoiceTarget(c)
	if !ok {
		return
	}
	if !operation_setting.IsAccountInvoicingEnabled() {
		accountInvoiceFailure(c, http.StatusNotFound, "invoice_disabled", "Account invoicing is unavailable.")
		return
	}
	var request struct {
		ExpectedAttempts int64 `json:"expected_attempts"`
	}
	if !readAccountInvoiceJSON(c, &request) {
		return
	}
	delivery, err := model.RetryAccountInvoiceEmail(c.Request.Context(), id, request.ExpectedAttempts, c.GetInt("id"))
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	service.WakeAccountInvoiceEmailWorker()
	common.ApiSuccess(c, delivery)
}

func DownloadAdminAccountInvoice(c *gin.Context) {
	if id, _, ok := adminAccountInvoiceTarget(c); ok {
		writeAccountInvoiceDocument(c, id, 0)
	}
}

func VerifyAdminAccountInvoicePayment(c *gin.Context) {
	var request struct {
		UserID            int    `json:"user_id"`
		TopUpID           int    `json:"topup_id"`
		PaidFen           int64  `json:"paid_fen"`
		PaidAt            int64  `json:"paid_at"`
		EvidenceReference string `json:"evidence_reference"`
		Note              string `json:"note"`
	}
	if !readAccountInvoiceJSON(c, &request) || !canAdministerAccountInvoiceUser(c, request.UserID) {
		return
	}
	funding, err := model.VerifyAccountInvoicePayment(request.UserID, c.GetInt("id"), model.AccountInvoiceReconcileInput{
		TopUpID: request.TopUpID, PaidFen: request.PaidFen, PaidAt: request.PaidAt, EvidenceReference: request.EvidenceReference, Note: request.Note,
	})
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, funding)
}

func RefundAdminAccountInvoicePayment(c *gin.Context) {
	var request struct {
		UserID            int    `json:"user_id"`
		TopUpID           int    `json:"topup_id"`
		AmountFen         int64  `json:"amount_fen"`
		EvidenceReference string `json:"evidence_reference"`
		Note              string `json:"note"`
	}
	if !readAccountInvoiceJSON(c, &request) || !canAdministerAccountInvoiceUser(c, request.UserID) {
		return
	}
	funding, err := model.RecordAccountInvoiceRefund(request.UserID, c.GetInt("id"), model.AccountInvoiceRefundInput{
		TopUpID: request.TopUpID, AmountFen: request.AmountFen, EvidenceReference: request.EvidenceReference, Note: request.Note,
	})
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, funding)
}

func RegisterAdminHistoricalAccountInvoice(c *gin.Context) {
	var request struct {
		UserID        int    `json:"user_id"`
		RequestKey    string `json:"request_key"`
		AmountFen     int64  `json:"amount_fen"`
		IssuedAt      int64  `json:"issued_at"`
		InvoiceNumber string `json:"invoice_number"`
		Note          string `json:"note"`
	}
	if !readAccountInvoiceJSON(c, &request) || !canAdministerAccountInvoiceUser(c, request.UserID) {
		return
	}
	invoice, err := model.RegisterHistoricalAccountInvoice(request.UserID, c.GetInt("id"), model.AccountInvoiceHistoryInput{
		RequestKey: request.RequestKey, AmountFen: request.AmountFen, IssuedAt: request.IssuedAt, InvoiceNumber: request.InvoiceNumber, Note: request.Note,
	})
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, invoice)
}

func RecordAdminAccountInvoiceRedLetter(c *gin.Context) {
	id, _, ok := adminAccountInvoiceTarget(c)
	if !ok {
		return
	}
	var request struct {
		AmountFen         int64  `json:"amount_fen"`
		EvidenceReference string `json:"evidence_reference"`
		Note              string `json:"note"`
	}
	if !readAccountInvoiceJSON(c, &request) {
		return
	}
	invoice, err := model.RecordAccountInvoiceRedLetter(id, c.GetInt("id"), model.AccountInvoiceRedLetterInput{
		AmountFen: request.AmountFen, EvidenceReference: request.EvidenceReference, Note: request.Note,
	})
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, invoice)
}
