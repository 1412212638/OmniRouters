package model

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const (
	AccountInvoiceActionStartProcessing = "start_processing"
	AccountInvoiceActionRequestInfo     = "request_info"
	AccountInvoiceActionReject          = "reject"
	AccountInvoiceActionIssue           = "issue"
	AccountInvoiceActionCancel          = "cancel"
	AccountInvoiceActionResubmit        = "resubmit"
)

var ErrAccountInvoiceEmailRequired = errors.New("a valid bound email is required for account invoicing")

// AccountInvoiceVerificationFingerprint ties the decrypted profile supplied by
// the controller to the exact verification read again during the application.
func AccountInvoiceVerificationFingerprint(verification *RealNameVerification) string {
	if verification == nil || verification.Status != "verified" || (verification.Type != "personal" && verification.Type != "enterprise") {
		return ""
	}
	return accountInvoiceKey(
		strconv.Itoa(verification.ID), strconv.Itoa(verification.UserID), verification.Type, verification.Status,
		strconv.FormatInt(verification.VerifiedAt, 10), strconv.FormatInt(verification.UpdatedAt, 10),
		verification.PersonalNameCipher, verification.PersonalIDCardCipher, verification.EnterpriseNameCipher,
		verification.RegistrationNumberCipher, verification.RepresentativeNameCipher, verification.RepresentativeIDCardCipher,
	)
}

func checkAccountInvoiceVerification(tx *gorm.DB, userID int, expected string) error {
	var verification RealNameVerification
	err := lockForUpdate(tx).Where("user_id = ?", userID).Take(&verification).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrAccountInvoiceVerification
	}
	if err != nil {
		return err
	}
	if expected == "" || AccountInvoiceVerificationFingerprint(&verification) != expected {
		return ErrAccountInvoiceVerification
	}
	return nil
}

// GetAccountInvoiceDeliveryEmail returns the normalized account email when it
// can be used for invoice delivery. An empty result means the user must bind one.
func GetAccountInvoiceDeliveryEmail(userID int) (string, error) {
	return accountInvoiceDeliveryEmail(DB, userID)
}

func accountInvoiceDeliveryEmail(tx *gorm.DB, userID int) (string, error) {
	var user User
	if err := tx.Select("email").Where("id = ?", userID).Take(&user).Error; err != nil {
		return "", err
	}
	email := NormalizeEmail(user.Email)
	if len(email) > 254 || !common.IsPlainEmailAddress(email) {
		return "", nil
	}
	return email, nil
}

func checkAccountInvoiceApplicationEligibility(tx *gorm.DB, userID int, fingerprint string) error {
	if err := checkAccountInvoiceVerification(tx, userID, fingerprint); err != nil {
		return err
	}
	// The transaction already holds the user row lock, including against email changes.
	email, err := accountInvoiceDeliveryEmail(tx, userID)
	if err != nil {
		return err
	}
	if email == "" {
		return ErrAccountInvoiceEmailRequired
	}
	return nil
}

func newAccountInvoiceRequestKey(key, kind string) (string, error) {
	key = strings.TrimSpace(key)
	if !accountInvoiceReferenceValid(key, 128) {
		return "", ErrAccountInvoiceInvalid
	}
	return accountInvoiceKey(kind, key), nil
}

func validAccountInvoiceProfileInput(digest, cipher string) bool {
	return accountInvoiceTextValid(digest, 128, true) && accountInvoiceTextValid(cipher, 4096, true)
}

func CreateAccountInvoice(userID int, input AccountInvoiceCreateInput) (*AccountInvoice, error) {
	key, err := newAccountInvoiceRequestKey(input.RequestKey, "apply")
	if err != nil || !accountInvoiceAmountValid(input.AmountFen) || !validAccountInvoiceProfileInput(input.RequestDigest, input.ProfileCipher) {
		return nil, ErrAccountInvoiceInvalid
	}
	digest := accountInvoiceKey(input.RequestDigest, strconv.FormatInt(input.AmountFen, 10))
	var invoice *AccountInvoice
	err = accountInvoiceTx(userID, func(tx *gorm.DB) error {
		var err error
		invoice, err = accountInvoiceByRequest(tx, userID, key, digest)
		if err != nil || invoice != nil {
			return err
		}
		if err := checkAccountInvoiceApplicationEligibility(tx, userID, input.VerificationFingerprint); err != nil {
			return err
		}
		invoice = &AccountInvoice{
			UserID: userID, RequestKey: key, RequestDigest: digest, Status: AccountInvoiceStatusPending,
			AmountFen: input.AmountFen, ProfileCipher: input.ProfileCipher, Version: 1,
		}
		return insertAccountInvoice(tx, invoice, accountInvoiceCustomerActor(userID, input.ImpersonatorID), "create", "")
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

func insertAccountInvoice(tx *gorm.DB, invoice *AccountInvoice, actor accountInvoiceActor, action, note string) error {
	positions, balance, err := accountInvoicePositions(tx, invoice.UserID)
	if err != nil {
		return err
	}
	if balance.AvailableFen < invoice.AmountFen {
		return ErrAccountInvoiceInsufficient
	}
	if err := tx.Create(invoice).Error; err != nil {
		return err
	}
	if err := allocateAccountInvoice(tx, invoice, positions); err != nil {
		return err
	}
	return recordAccountInvoiceAction(tx, actor, &AccountInvoiceAction{
		UserID: invoice.UserID, InvoiceID: invoice.ID, Action: action, ToStatus: invoice.Status,
		AmountFen: invoice.AmountFen, Note: note,
	})
}

func accountInvoiceNextStatus(status, action string, admin bool) (string, error) {
	switch action {
	case AccountInvoiceActionStartProcessing:
		if admin && status == AccountInvoiceStatusPending {
			return AccountInvoiceStatusProcessing, nil
		}
	case AccountInvoiceActionRequestInfo:
		if admin && (status == AccountInvoiceStatusPending || status == AccountInvoiceStatusProcessing) {
			return AccountInvoiceStatusNeedsInfo, nil
		}
	case AccountInvoiceActionReject:
		if admin && (status == AccountInvoiceStatusPending || status == AccountInvoiceStatusNeedsInfo || status == AccountInvoiceStatusProcessing) {
			return AccountInvoiceStatusRejected, nil
		}
	case AccountInvoiceActionIssue:
		if admin && status == AccountInvoiceStatusProcessing {
			return AccountInvoiceStatusIssued, nil
		}
	case AccountInvoiceActionCancel:
		if !admin && (status == AccountInvoiceStatusPending || status == AccountInvoiceStatusNeedsInfo) {
			return AccountInvoiceStatusCanceled, nil
		}
	case AccountInvoiceActionResubmit:
		if !admin && status == AccountInvoiceStatusNeedsInfo {
			return AccountInvoiceStatusPending, nil
		}
	default:
		return "", ErrAccountInvoiceInvalid
	}
	return "", ErrAccountInvoiceState
}

func UpdateAccountInvoice(invoiceID int64, actorID int, admin bool, input AccountInvoiceUpdateInput) (*AccountInvoice, error) {
	if actorID <= 0 || input.ExpectedVersion <= 0 || !validAccountInvoiceStatus(input.ExpectedStatus) {
		return nil, ErrAccountInvoiceInvalid
	}
	if _, err := accountInvoiceNextStatus(input.ExpectedStatus, input.Action, admin); err != nil {
		return nil, err
	}
	input.Note = strings.TrimSpace(input.Note)
	reasonRequired := input.Action == AccountInvoiceActionRequestInfo || input.Action == AccountInvoiceActionReject
	if !accountInvoiceTextValid(input.Note, 1000, reasonRequired) {
		return nil, ErrAccountInvoiceInvalid
	}
	ownerID := actorID
	actor := accountInvoiceCustomerActor(actorID, input.ImpersonatorID)
	if admin {
		actor = accountInvoiceAdminActor(actorID)
		ownerID = 0
	}
	current, err := accountInvoiceByOwner(DB, invoiceID, ownerID)
	if err != nil {
		return nil, err
	}
	var resubmitKey, resubmitDigest string
	if input.Action == AccountInvoiceActionResubmit {
		key, err := newAccountInvoiceRequestKey(input.RequestKey, "resubmit")
		if err != nil || !validAccountInvoiceProfileInput(input.RequestDigest, input.ProfileCipher) {
			return nil, ErrAccountInvoiceInvalid
		}
		resubmitKey = accountInvoiceKey("resubmit", strconv.Itoa(actorID), key)
		resubmitDigest = accountInvoiceKey(strconv.FormatInt(invoiceID, 10), strconv.FormatInt(input.ExpectedVersion, 10), input.RequestDigest, input.Note)
	}
	var invoice *AccountInvoice
	err = accountInvoiceTx(current.UserID, func(tx *gorm.DB) error {
		var err error
		invoice, err = accountInvoiceByOwner(tx, invoiceID, ownerID)
		if err != nil {
			return err
		}
		if resubmitKey != "" {
			found, err := accountInvoiceActionExists(tx, resubmitKey, resubmitDigest)
			if err != nil || found {
				return err
			}
		}
		if invoice.Status != input.ExpectedStatus || invoice.Version != input.ExpectedVersion {
			return ErrAccountInvoiceState
		}
		status, err := accountInvoiceNextStatus(invoice.Status, input.Action, admin)
		if err != nil {
			return err
		}
		changes := map[string]interface{}{"status": status, "version": invoice.Version + 1}
		if input.Action == AccountInvoiceActionRequestInfo || input.Action == AccountInvoiceActionReject {
			changes["customer_note"] = input.Note
		}
		if input.Action == AccountInvoiceActionResubmit {
			if err := checkAccountInvoiceApplicationEligibility(tx, invoice.UserID, input.VerificationFingerprint); err != nil {
				return err
			}
			changes["profile_cipher"] = input.ProfileCipher
			changes["customer_note"] = ""
		}
		if input.Action == AccountInvoiceActionIssue {
			fields, err := issueAccountInvoiceDocument(tx, invoice, input.InvoiceNumber, input.Document)
			if err != nil {
				return err
			}
			for name, value := range fields {
				changes[name] = value
			}
		}
		result := tx.Model(invoice).Where("status = ? AND version = ?", input.ExpectedStatus, input.ExpectedVersion).Updates(changes)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrAccountInvoiceState
		}
		if input.Action == AccountInvoiceActionIssue {
			if err := tx.Create(&AccountInvoiceEmailDelivery{InvoiceID: invoice.ID, Status: AccountInvoiceEmailPending}).Error; err != nil {
				return err
			}
		}
		action := AccountInvoiceAction{
			UserID: invoice.UserID, InvoiceID: invoice.ID, Action: input.Action, FromStatus: input.ExpectedStatus,
			ToStatus: status, AmountFen: invoice.AmountFen, Note: input.Note, RequestDigest: resubmitDigest,
		}
		if resubmitKey != "" {
			action.ActionKey = &resubmitKey
		}
		if err := recordAccountInvoiceAction(tx, actor, &action); err != nil {
			return err
		}
		invoice, err = accountInvoiceByOwner(tx, invoiceID, ownerID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

func issueAccountInvoiceDocument(tx *gorm.DB, invoice *AccountInvoice, number string, pdf []byte) (map[string]interface{}, error) {
	number = strings.TrimSpace(number)
	if !accountInvoiceReferenceValid(number, 128) || !validAccountInvoicePDF(pdf) {
		return nil, ErrAccountInvoiceInvalid
	}
	if err := validateAccountInvoiceAllocations(tx, invoice); err != nil {
		return nil, err
	}
	if err := tx.Create(&AccountInvoiceDocument{InvoiceID: invoice.ID, PDF: pdf}).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"invoice_number": number, "invoice_number_key": accountInvoiceKey("invoice_number", strings.ToUpper(number)),
		"issued_at": common.GetTimestamp(), "has_document": true,
	}, nil
}
