package model

type AccountInvoiceCreateInput struct {
	ImpersonatorID                           int `json:"-"`
	RequestKey, RequestDigest, ProfileCipher string
	VerificationFingerprint                  string
	AmountFen                                int64
}

type AccountInvoiceUpdateInput struct {
	ImpersonatorID                           int `json:"-"`
	Action                                   string
	ExpectedStatus                           string
	ExpectedVersion                          int64
	RequestKey, RequestDigest, ProfileCipher string
	VerificationFingerprint                  string
	Note, InvoiceNumber                      string
	Document                                 []byte
}

type AccountInvoiceReconcileInput struct {
	TopUpID                 int
	PaidFen, PaidAt         int64
	EvidenceReference, Note string
}

type AccountInvoiceRefundInput struct {
	TopUpID                 int
	AmountFen               int64
	EvidenceReference, Note string
}

type AccountInvoiceHistoryInput struct {
	RequestKey          string
	AmountFen, IssuedAt int64
	InvoiceNumber, Note string
}

type AccountInvoiceRedLetterInput struct {
	AmountFen               int64
	EvidenceReference, Note string
}

type AccountInvoiceListFilter struct {
	UserID                 int
	Status                 string
	Offset, Limit          int
	TargetRoleBelow        int
	InvoiceID              int64
	InvoiceNumber, TradeNo string
	StartTime, EndTime     int64
}

type AccountInvoiceAllocationDetail struct {
	FundingID      int64  `json:"funding_id"`
	TopUpID        int    `json:"topup_id"`
	TradeNo        string `json:"trade_no,omitempty"`
	AmountFen      int64  `json:"amount_fen"`
	PaidFen        int64  `json:"paid_fen"`
	RefundedFen    int64  `json:"refunded_fen"`
	PaidAt         int64  `json:"paid_at"`
	RedLetteredFen int64  `json:"red_lettered_fen"`
}

type AccountInvoiceDetails struct {
	AccountInvoice
	Allocations   []AccountInvoiceAllocationDetail `json:"allocations,omitempty"`
	Actions       []AccountInvoiceAction           `json:"actions,omitempty"`
	EmailDelivery *AccountInvoiceEmailDelivery     `json:"email_delivery,omitempty"`
}

// Controller entry points implemented by the invoice model:
// GetAccountInvoiceBalance(userID int) (AccountInvoiceBalance, error)
// ListAccountInvoices(filter AccountInvoiceListFilter) ([]AccountInvoice, int64, error)
// GetAccountInvoiceOwnerID(invoiceID int64) (int, error)
// GetAccountInvoiceDetails(invoiceID int64, ownerID int) (*AccountInvoiceDetails, error)
// GetAccountInvoiceDocument(invoiceID int64, ownerID int) ([]byte, error)
// CreateAccountInvoice(userID int, input AccountInvoiceCreateInput) (*AccountInvoice, error)
// UpdateAccountInvoice(invoiceID int64, actorID int, admin bool, input AccountInvoiceUpdateInput) (*AccountInvoice, error)
// VerifyAccountInvoicePayment(userID, actorID int, input AccountInvoiceReconcileInput) (*AccountInvoiceFunding, error)
// RecordAccountInvoiceRefund(userID, actorID int, input AccountInvoiceRefundInput) (*AccountInvoiceFunding, error)
// RegisterHistoricalAccountInvoice(userID, actorID int, input AccountInvoiceHistoryInput) (*AccountInvoice, error)
// RecordAccountInvoiceRedLetter(invoiceID int64, actorID int, input AccountInvoiceRedLetterInput) (*AccountInvoice, error)
// AccountInvoiceVerificationFingerprint(verification *RealNameVerification) string
