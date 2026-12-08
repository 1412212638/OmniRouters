package controller

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const accountInvoiceJSONLimit = 16 * 1024

// The request digest represents client intent. The verified profile can change
// independently and is checked again under the model's transaction lock.
const accountInvoiceVerifiedProfileSource = "verified_identity"

type accountInvoiceProfile struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	TaxNumber string `json:"tax_number,omitempty"`
}

type accountInvoiceChange struct {
	Action          string `json:"action"`
	ExpectedStatus  string `json:"expected_status"`
	ExpectedVersion int64  `json:"expected_version"`
	RequestKey      string `json:"request_key"`
	Note            string `json:"note"`
	InvoiceNumber   string `json:"invoice_number"`
}

func AccountInvoiceUserEnabled(c *gin.Context) {
	if !operation_setting.IsAccountInvoicingEnabled() {
		accountInvoiceFailure(c, http.StatusNotFound, "invoice_disabled", "Account invoicing is unavailable.")
		return
	}
	c.Next()
}

func AccountInvoiceAdminEnabled(c *gin.Context) {
	if !operation_setting.IsAccountInvoicingAdminEnabled() {
		accountInvoiceFailure(c, http.StatusNotFound, "invoice_disabled", "Account invoicing is unavailable.")
		return
	}
	c.Next()
}

func accountInvoiceFailure(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"success": false, "code": code, "message": message})
}

func handleAccountInvoiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrAccountInvoiceInvalid):
		accountInvoiceFailure(c, http.StatusBadRequest, "invoice_invalid", "Invalid invoice data.")
	case errors.Is(err, model.ErrAccountInvoiceVerification):
		accountInvoiceFailure(c, http.StatusForbidden, "identity_required", "Complete identity verification before applying for an invoice.")
	case errors.Is(err, model.ErrAccountInvoiceEmailRequired):
		accountInvoiceFailure(c, http.StatusForbidden, "email_required", "Bind a valid account email before applying for an invoice.")
	case errors.Is(err, gorm.ErrRecordNotFound):
		accountInvoiceFailure(c, http.StatusNotFound, "invoice_not_found", "Invoice record not found.")
	case errors.Is(err, model.ErrAccountInvoiceState):
		accountInvoiceFailure(c, http.StatusConflict, "invoice_state_changed", "This application has changed. Refresh and try again.")
	case errors.Is(err, model.ErrAccountInvoiceConflict):
		accountInvoiceFailure(c, http.StatusConflict, "invoice_conflict", "This reference is already in use.")
	case errors.Is(err, model.ErrAccountInvoicePaymentMismatch):
		accountInvoiceFailure(c, http.StatusConflict, "invoice_payment_mismatch", "The paid amount does not match the original checkout amount.")
	case errors.Is(err, model.ErrAccountInvoiceInsufficient):
		accountInvoiceFailure(c, http.StatusConflict, "invoice_insufficient", "The amount exceeds the current invoiceable balance.")
	case errors.Is(err, model.ErrAccountInvoiceRefundConflict):
		accountInvoiceFailure(c, http.StatusConflict, "invoice_refund_conflict", "This refund affects funds already allocated to an invoice.")
	case errors.Is(err, model.ErrAccountInvoiceBusy):
		c.Header("Retry-After", "1")
		accountInvoiceFailure(c, http.StatusServiceUnavailable, "invoice_busy", "Another invoice operation is in progress. Try again shortly.")
	default:
		common.SysError("account invoice operation failed: " + err.Error())
		accountInvoiceFailure(c, http.StatusInternalServerError, "invoice_unavailable", "The invoice operation could not be completed.")
	}
}

func accountInvoiceBadBody(c *gin.Context, err error) {
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		accountInvoiceFailure(c, http.StatusRequestEntityTooLarge, "invoice_invalid", "The invoice upload is too large.")
		return
	}
	handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
}

func readAccountInvoiceJSON(c *gin.Context, value any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, accountInvoiceJSONLimit)
	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		accountInvoiceBadBody(c, err)
		return false
	}
	if err := common.Unmarshal(data, value); err != nil {
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return false
	}
	return true
}

func accountInvoiceID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return 0, false
	}
	return id, true
}

func verifiedAccountInvoiceProfile(userID int) (*accountInvoiceProfile, string, error) {
	verification, err := model.GetRealNameVerification(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", model.ErrAccountInvoiceVerification
	}
	if err != nil {
		return nil, "", err
	}
	fingerprint := model.AccountInvoiceVerificationFingerprint(verification)
	if fingerprint == "" {
		return nil, "", model.ErrAccountInvoiceVerification
	}
	profile := &accountInvoiceProfile{Type: verification.Type}
	switch verification.Type {
	case service.RealNameTypePersonal:
		profile.Name, err = service.DecryptRealName(verification.PersonalNameCipher)
	case service.RealNameTypeEnterprise:
		profile.Name, err = service.DecryptRealName(verification.EnterpriseNameCipher)
		if err == nil {
			profile.TaxNumber, err = service.DecryptRealName(verification.RegistrationNumberCipher)
		}
	}
	if err != nil {
		return nil, "", err
	}
	if profile.Name == "" || (profile.Type == service.RealNameTypeEnterprise && profile.TaxNumber == "") {
		return nil, "", model.ErrAccountInvoiceVerification
	}
	return profile, fingerprint, nil
}

func snapshotAccountInvoiceProfile(userID int) (string, string, error) {
	profile, fingerprint, err := verifiedAccountInvoiceProfile(userID)
	if err != nil {
		return "", "", err
	}
	data, err := common.Marshal(profile)
	if err != nil {
		return "", "", err
	}
	cipher, err := service.EncryptRealName(string(data))
	return cipher, fingerprint, err
}

func GetAccountInvoiceSummary(c *gin.Context) {
	userID := c.GetInt("id")
	balance, err := model.GetAccountInvoiceBalance(userID)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	profile, _, err := verifiedAccountInvoiceProfile(userID)
	if err != nil && !errors.Is(err, model.ErrAccountInvoiceVerification) {
		handleAccountInvoiceError(c, err)
		return
	}
	email, err := model.GetAccountInvoiceDeliveryEmail(userID)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	hasBoundEmail := email != ""
	common.ApiSuccess(c, struct {
		Balance       model.AccountInvoiceBalance `json:"balance"`
		CanApply      bool                        `json:"can_apply"`
		HasBoundEmail bool                        `json:"has_bound_email"`
		DeliveryEmail string                      `json:"delivery_email,omitempty"`
		Profile       *accountInvoiceProfile      `json:"profile,omitempty"`
	}{
		Balance: balance, CanApply: profile != nil && hasBoundEmail, Profile: profile,
		HasBoundEmail: hasBoundEmail, DeliveryEmail: email,
	})
}

func listAccountInvoiceRecords(c *gin.Context, filter model.AccountInvoiceListFilter) {
	offset, limit, ok := accountInvoicePage(c)
	if !ok {
		return
	}
	filter.Status = c.Query("status")
	filter.InvoiceNumber = strings.TrimSpace(c.Query("invoice_number"))
	filter.TradeNo = strings.TrimSpace(c.Query("trade_no"))
	filter.InvoiceID, ok = accountInvoiceQueryInt(c, "invoice_id")
	if !ok {
		return
	}
	filter.StartTime, filter.EndTime, ok = accountInvoiceDateQuery(c)
	if !ok {
		return
	}
	filter.Offset, filter.Limit = offset, limit
	items, total, err := model.ListAccountInvoicesContext(c.Request.Context(), filter)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"items": items, "total": total})
}

func ListOwnAccountInvoices(c *gin.Context) {
	listAccountInvoiceRecords(c, model.AccountInvoiceListFilter{UserID: c.GetInt("id")})
}

func ApplyForAccountInvoice(c *gin.Context) {
	var request struct {
		AmountFen  int64  `json:"amount_fen"`
		RequestKey string `json:"request_key"`
	}
	if !readAccountInvoiceJSON(c, &request) {
		return
	}
	userID := c.GetInt("id")
	cipher, fingerprint, err := snapshotAccountInvoiceProfile(userID)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	invoice, err := model.CreateAccountInvoice(userID, model.AccountInvoiceCreateInput{
		ImpersonatorID: c.GetInt("audit_impersonator_id"),
		RequestKey:     request.RequestKey, RequestDigest: accountInvoiceVerifiedProfileSource,
		ProfileCipher: cipher, VerificationFingerprint: fingerprint, AmountFen: request.AmountFen,
	})
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	c.Set("audit_label_params", map[string]interface{}{"id": invoice.ID})
	common.ApiSuccess(c, invoice)
}

func (change accountInvoiceChange) input() model.AccountInvoiceUpdateInput {
	return model.AccountInvoiceUpdateInput{
		Action: change.Action, ExpectedStatus: change.ExpectedStatus, ExpectedVersion: change.ExpectedVersion,
		RequestKey: change.RequestKey, Note: change.Note, InvoiceNumber: change.InvoiceNumber,
	}
}

func UpdateOwnAccountInvoice(c *gin.Context) {
	id, ok := accountInvoiceID(c)
	if !ok {
		return
	}
	var request accountInvoiceChange
	if !readAccountInvoiceJSON(c, &request) {
		return
	}
	input := request.input()
	input.ImpersonatorID = c.GetInt("audit_impersonator_id")
	userID := c.GetInt("id")
	switch input.Action {
	case model.AccountInvoiceActionCancel:
	case model.AccountInvoiceActionResubmit:
		cipher, fingerprint, err := snapshotAccountInvoiceProfile(userID)
		if err != nil {
			handleAccountInvoiceError(c, err)
			return
		}
		input.ProfileCipher = cipher
		input.VerificationFingerprint = fingerprint
		input.RequestDigest = accountInvoiceVerifiedProfileSource
	default:
		handleAccountInvoiceError(c, model.ErrAccountInvoiceInvalid)
		return
	}
	c.Set("audit_action", "invoice."+input.Action)
	c.Set("audit_category", "operation")
	invoice, err := model.UpdateAccountInvoice(id, userID, false, input)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	common.ApiSuccess(c, invoice)
}

func writeAccountInvoiceDocument(c *gin.Context, id int64, ownerID int) {
	pdf, err := model.GetAccountInvoiceDocument(id, ownerID)
	if err != nil {
		handleAccountInvoiceError(c, err)
		return
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fmt.Sprintf("invoice-%d.pdf", id)}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "sandbox")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

func DownloadOwnAccountInvoice(c *gin.Context) {
	if id, ok := accountInvoiceID(c); ok {
		writeAccountInvoiceDocument(c, id, c.GetInt("id"))
	}
}
