package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	AccountInvoiceStatusPending    = "pending"
	AccountInvoiceStatusNeedsInfo  = "needs_info"
	AccountInvoiceStatusProcessing = "processing"
	AccountInvoiceStatusIssued     = "issued"
	AccountInvoiceStatusRejected   = "rejected"
	AccountInvoiceStatusCanceled   = "canceled"

	MaxAccountInvoiceDocumentBytes = 4 * 1024 * 1024
)

var (
	ErrAccountInvoiceInvalid         = errors.New("invalid account invoice data")
	ErrAccountInvoicePaymentMismatch = errors.New("verified payment amount differs from the checkout amount")
	ErrAccountInvoiceState           = errors.New("account invoice state has changed")
	ErrAccountInvoiceConflict        = errors.New("account invoice reference conflicts with an existing record")
	ErrAccountInvoiceInsufficient    = errors.New("insufficient invoiceable amount")
	ErrAccountInvoiceRefundConflict  = errors.New("refund affects the funds reserved by this application")
	ErrAccountInvoiceBusy            = errors.New("account invoice data is busy, retry with the same request key")
	ErrAccountInvoiceVerification    = errors.New("real name verification is required or has changed")
)

// AccountInvoiceFunding is the independently verified, CNY-only payment ledger.
type AccountInvoiceFunding struct {
	ID                int64  `json:"id" gorm:"primaryKey"`
	UserID            int    `json:"user_id" gorm:"not null;index:idx_account_invoice_funding_fifo,priority:1"`
	TopUpID           int    `json:"topup_id" gorm:"not null;uniqueIndex"`
	PaidFen           int64  `json:"paid_fen" gorm:"not null"`
	RefundedFen       int64  `json:"refunded_fen" gorm:"not null;default:0"`
	PaidAt            int64  `json:"paid_at" gorm:"not null;index:idx_account_invoice_funding_fifo,priority:2"`
	Source            string `json:"source" gorm:"type:varchar(24);not null"`
	EvidenceReference string `json:"-" gorm:"type:varchar(255);not null"`
	EvidenceKey       string `json:"-" gorm:"type:char(64);not null;uniqueIndex"`
	CreatedAt         int64  `json:"created_at" gorm:"autoCreateTime"`
}

type AccountInvoice struct {
	ID               int64   `json:"id" gorm:"primaryKey"`
	UserID           int     `json:"user_id" gorm:"not null;uniqueIndex:idx_account_invoice_user_key,priority:1;index:idx_account_invoice_user_status,priority:1"`
	RequestKey       string  `json:"-" gorm:"type:char(64);not null;uniqueIndex:idx_account_invoice_user_key,priority:2"`
	RequestDigest    string  `json:"-" gorm:"type:char(64);not null"`
	Status           string  `json:"status" gorm:"type:varchar(24);not null;index:idx_account_invoice_status;index:idx_account_invoice_user_status,priority:2"`
	AmountFen        int64   `json:"amount_fen" gorm:"not null"`
	ProfileCipher    string  `json:"-" gorm:"type:text;not null"`
	InvoiceNumber    string  `json:"invoice_number,omitempty" gorm:"type:varchar(128)"`
	InvoiceNumberKey *string `json:"-" gorm:"type:char(64);uniqueIndex"`
	IssuedAt         int64   `json:"issued_at,omitempty"`
	Historical       bool    `json:"historical" gorm:"not null;default:false"`
	RedLetteredFen   int64   `json:"red_lettered_fen" gorm:"not null;default:0"`
	Version          int64   `json:"version" gorm:"not null;default:1"`
	CustomerNote     string  `json:"customer_note,omitempty" gorm:"type:text"`
	HasDocument      bool    `json:"has_document" gorm:"not null;default:false"`
	CreatedAt        int64   `json:"created_at" gorm:"autoCreateTime;index:idx_account_invoice_status,priority:2"`
	UpdatedAt        int64   `json:"updated_at" gorm:"autoUpdateTime"`
}

type AccountInvoiceDocument struct {
	InvoiceID int64  `json:"-" gorm:"primaryKey;autoIncrement:false"`
	PDF       []byte `json:"-" gorm:"size:4194304;not null"`
}

type AccountInvoiceAllocation struct {
	InvoiceID      int64 `json:"invoice_id" gorm:"primaryKey;autoIncrement:false"`
	FundingID      int64 `json:"funding_id" gorm:"primaryKey;autoIncrement:false;index"`
	AmountFen      int64 `json:"amount_fen" gorm:"not null"`
	RedLetteredFen int64 `json:"red_lettered_fen" gorm:"not null;default:0"`
}

type AccountInvoiceAction struct {
	ID                   int64  `json:"id" gorm:"primaryKey"`
	UserID               int    `json:"user_id" gorm:"not null;index"`
	InvoiceID            int64  `json:"invoice_id,omitempty" gorm:"not null;default:0;index"`
	FundingID            int64  `json:"funding_id,omitempty" gorm:"not null;default:0;index"`
	ActorID              int    `json:"actor_id" gorm:"not null"`
	ActorKind            string `json:"actor_kind" gorm:"type:varchar(24);not null;default:''"`
	ActorName            string `json:"actor_name,omitempty" gorm:"type:varchar(255);not null;default:''"`
	ActorDisplayName     string `json:"actor_display_name,omitempty" gorm:"type:varchar(255);not null;default:''"`
	ActorCurrentUsername string `json:"actor_current_username,omitempty" gorm:"-"`
	legacyActor          bool
	ActorRole            int     `json:"actor_role,omitempty" gorm:"not null;default:0"`
	EmailAttempt         int64   `json:"email_attempt,omitempty" gorm:"not null;default:0"`
	EmailErrorCode       string  `json:"email_error_code,omitempty" gorm:"type:varchar(24);not null;default:''"`
	Action               string  `json:"action" gorm:"type:varchar(32);not null"`
	FromStatus           string  `json:"from_status,omitempty" gorm:"type:varchar(24)"`
	ToStatus             string  `json:"to_status,omitempty" gorm:"type:varchar(24)"`
	AmountFen            int64   `json:"amount_fen,omitempty"`
	Note                 string  `json:"note,omitempty" gorm:"type:text"`
	Reference            string  `json:"reference,omitempty" gorm:"type:varchar(255)"`
	ActionKey            *string `json:"-" gorm:"type:char(64);uniqueIndex"`
	RequestDigest        string  `json:"-" gorm:"type:char(64)"`
	CreatedAt            int64   `json:"created_at" gorm:"autoCreateTime"`
}

type AccountInvoiceBalance struct {
	VerifiedPaidFen int64 `json:"verified_paid_fen"`
	RefundedFen     int64 `json:"refunded_fen"`
	ReservedFen     int64 `json:"reserved_fen"`
	IssuedFen       int64 `json:"issued_fen"`
	AvailableFen    int64 `json:"available_fen"`
	AdjustmentFen   int64 `json:"adjustment_fen"`
}

// RecordEpayAccountInvoiceFundingTx records a signed, verified CNY payment
// in a separate transaction after the personal wallet credit has committed.
func RecordEpayAccountInvoiceFundingTx(tx *gorm.DB, topUp *TopUp, paidFen int64, gatewayTradeNo string) error {
	if topUp == nil || topUp.Id <= 0 || topUp.UserId <= 0 || topUp.OrganizationId != 0 ||
		topUp.PaymentProvider != PaymentProviderEpay || topUp.Status != common.TopUpStatusSuccess ||
		paidFen != topUp.InvoiceCheckoutFen || !accountInvoiceAmountValid(paidFen) || topUp.CompleteTime <= 0 || !accountInvoiceReferenceValid(gatewayTradeNo, 255) {
		return ErrAccountInvoiceInvalid
	}
	if err := lockAccountInvoiceUser(tx, topUp.UserId); err != nil {
		return err
	}
	_, err := insertAccountInvoiceFunding(tx, AccountInvoiceFunding{
		UserID: topUp.UserId, TopUpID: topUp.Id, PaidFen: paidFen, PaidAt: topUp.CompleteTime,
		Source: accountInvoiceFundingEpay, EvidenceReference: gatewayTradeNo,
	}, 0, "")
	return err
}
