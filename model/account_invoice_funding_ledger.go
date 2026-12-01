package model

import (
	"context"
	"database/sql"
	"errors"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"gorm.io/gorm"
)

const MaxAccountInvoiceFundingExportRows = 10000

var ErrAccountInvoiceExportLimit = errors.New("invoice funding export exceeds the row limit")

type AccountInvoiceFundingFilter struct {
	UserID, TargetRoleBelow int
	TradeNo, Status         string
	StartTime, EndTime      int64
}

type AccountInvoiceFundingRow struct {
	TopUpID      int    `json:"topup_id"`
	UserID       int    `json:"user_id"`
	TradeNo      string `json:"trade_no"`
	PaidAt       int64  `json:"paid_at"`
	CheckoutFen  int64  `json:"checkout_fen,omitempty"`
	PaidFen      *int64 `json:"paid_fen"`
	RefundedFen  int64  `json:"refunded_fen"`
	ReservedFen  int64  `json:"reserved_fen"`
	IssuedFen    int64  `json:"issued_fen"`
	AvailableFen int64  `json:"available_fen"`
	FundingID    int64  `json:"-"`
}

type AccountInvoiceFundingAllocation struct {
	InvoiceID      int64  `json:"invoice_id"`
	InvoiceNumber  string `json:"invoice_number,omitempty"`
	Status         string `json:"status"`
	AmountFen      int64  `json:"amount_fen"`
	RedLetteredFen int64  `json:"red_lettered_fen"`
}

type AccountInvoiceFundingDetail struct {
	AccountInvoiceFundingRow
	Allocations []AccountInvoiceFundingAllocation `json:"allocations"`
	Actions     []AccountInvoiceAction            `json:"actions,omitempty"`
}

// A list and its count, and the different sections of a detail response, must
// reflect the same committed state even while an invoice is issued or refunded.
func accountInvoiceReadSnapshot(ctx context.Context, read func(*gorm.DB) error) error {
	db := DB.WithContext(ctx)
	if db.Dialector.Name() == "sqlite" {
		return db.Transaction(read)
	}
	return db.Transaction(read, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

func accountInvoiceDateRangeOK(start, end int64) bool {
	return start >= 0 && end >= 0 && (end == 0 || end > start)
}

// Legacy Epay orders predate the provider column. Keep this predicate shared
// with manual verification so a finance search and a write agree about scope.
func eligibleAccountInvoiceOrders(tx *gorm.DB) *gorm.DB {
	query := tx.Table("top_ups AS topup").Where("COALESCE(topup.organization_id, 0) = 0 AND topup.status = ?", common.TopUpStatusSuccess)
	method := "LOWER(TRIM(COALESCE(topup.payment_method, '')))"
	provider, customMethod, prefix := "COALESCE(topup.payment_provider, '')", "topup.payment_method", "SUBSTR(topup.trade_no, 1, 3)"
	if tx.Dialector.Name() == "mysql" {
		// The historical Epay marker and configured custom method are case-sensitive.
		provider, customMethod, prefix = "BINARY "+provider, "BINARY "+customMethod, "BINARY "+prefix
	}
	methods := []string{"alipay", "wxpay", "qqpay", "bank", "jdpay", "paypal", "custom1"}
	legacy := method + " IN ?"
	args := []any{PaymentProviderEpay, methods}
	var configured []string
	for _, item := range operation_setting.PayMethods {
		if value := item["type"]; value != "" {
			configured = append(configured, value)
		}
	}
	if len(configured) > 0 {
		others := []string{"", PaymentMethodStripe, PaymentMethodCreem, PaymentMethodWaffo, PaymentMethodWaffoPancake, PaymentMethodBalance}
		legacy += " OR (" + method + " NOT IN ? AND " + prefix + " = ? AND " + customMethod + " IN ?)"
		args = append(args, others, "USR", configured)
	}
	return query.Where("("+provider+" = ? OR ("+provider+" = '' AND ("+legacy+")))", args...)
}

// Only the verified ledger supplies money to the invoice balance. An eligible
// legacy order without a receipt remains visible with paid_fen = null.
func invoiceFundingQuery(tx *gorm.DB, f AccountInvoiceFundingFilter, topUpID int) (*gorm.DB, error) {
	if f.UserID < 0 || f.TargetRoleBelow < 0 || topUpID < 0 || !accountInvoiceDateRangeOK(f.StartTime, f.EndTime) ||
		(f.TradeNo != "" && !accountInvoiceReferenceValid(f.TradeNo, 255)) || (f.Status != "" && f.Status != "verified" && f.Status != "pending") {
		return nil, ErrAccountInvoiceInvalid
	}
	// Verified orders keep their original eligibility even if a custom Epay
	// method is later disabled. The two branches are disjoint by top-up ID.
	verified := tx.Table("account_invoice_fundings AS funding").Joins("LEFT JOIN top_ups AS topup ON topup.id = funding.top_up_id AND topup.user_id = funding.user_id").
		Select(`funding.top_up_id, funding.user_id, COALESCE(topup.trade_no, '') AS trade_no, funding.paid_at, COALESCE(topup.invoice_checkout_fen, 0) AS checkout_fen,
			funding.paid_fen, funding.refunded_fen, funding.id AS funding_id`)
	pending := eligibleAccountInvoiceOrders(tx).Where("NOT EXISTS (SELECT 1 FROM account_invoice_fundings AS receipt WHERE receipt.top_up_id = topup.id)").
		Select(`topup.id AS top_up_id, topup.user_id, topup.trade_no, COALESCE(topup.complete_time, 0) AS paid_at, COALESCE(topup.invoice_checkout_fen, 0) AS checkout_fen,
			NULL AS paid_fen, 0 AS refunded_fen, 0 AS funding_id`)
	scope := func(query *gorm.DB, owner, id, paidAt string) *gorm.DB {
		if f.UserID > 0 {
			query = query.Where(owner+" = ?", f.UserID)
		}
		if f.TargetRoleBelow > 0 {
			allowed := tx.Model(&User{}).Select("id").Where("role < ?", f.TargetRoleBelow)
			query = query.Where(owner+" IN (?)", allowed)
		}
		if topUpID > 0 {
			query = query.Where(id+" = ?", topUpID)
		}
		if f.TradeNo != "" {
			query = query.Where("topup.trade_no = ?", f.TradeNo)
		}
		if f.StartTime > 0 {
			query = query.Where(paidAt+" >= ?", f.StartTime)
		}
		if f.EndTime > 0 {
			query = query.Where(paidAt+" > 0 AND "+paidAt+" < ?", f.EndTime)
		}
		return query
	}
	verified = scope(verified, "funding.user_id", "funding.top_up_id", "funding.paid_at")
	pending = scope(pending, "topup.user_id", "topup.id", "topup.complete_time")
	switch f.Status {
	case "verified":
		return tx.Table("(?) AS ledger", verified), nil
	case "pending":
		return tx.Table("(?) AS ledger", pending), nil
	default:
		return tx.Table("(? UNION ALL ?) AS ledger", verified, pending), nil
	}
}

func invoiceFundingRows(query *gorm.DB, offset, limit int) ([]AccountInvoiceFundingRow, error) {
	// Apply pagination before looking up per-order allocations. Both correlated
	// sums use the allocation funding_id index and verify application ownership.
	const aggregate = ` FROM account_invoice_allocations AS a JOIN account_invoices AS i ON i.id = a.invoice_id
		WHERE a.funding_id = ledger.funding_id AND i.user_id = ledger.user_id AND `
	reserved := "SELECT SUM(a.amount_fen)" + aggregate + `i.status IN (?, ?, ?)`
	issued := "SELECT SUM(a.amount_fen - a.red_lettered_fen)" + aggregate + `i.status = ?`
	const newestFirst = "ledger.paid_at DESC, ledger.top_up_id DESC"
	page := query.Select("ledger.*").Order(newestFirst).Offset(offset).Limit(limit)
	rows := make([]AccountInvoiceFundingRow, 0)
	err := query.Session(&gorm.Session{NewDB: true}).Table("(?) AS ledger", page).
		Select("ledger.*, COALESCE(("+reserved+"), 0) AS reserved_fen, COALESCE(("+issued+"), 0) AS issued_fen",
			AccountInvoiceStatusPending, AccountInvoiceStatusNeedsInfo, AccountInvoiceStatusProcessing, AccountInvoiceStatusIssued).
		Order(newestFirst).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for i := range rows {
		row := &rows[i]
		if row.PaidFen != nil {
			row.AvailableFen, err = invoiceFundingAvailableFen(*row.PaidFen, row.RefundedFen, row.ReservedFen, row.IssuedFen)
			if err != nil {
				return nil, err
			}
		}
	}
	return rows, nil
}

func ListAccountInvoiceFunding(ctx context.Context, f AccountInvoiceFundingFilter, offset, limit int) ([]AccountInvoiceFundingRow, int64, error) {
	if offset < 0 || limit <= 0 || limit > 100 {
		return nil, 0, ErrAccountInvoiceInvalid
	}
	var rows []AccountInvoiceFundingRow
	var total int64
	err := accountInvoiceReadSnapshot(ctx, func(tx *gorm.DB) error {
		query, err := invoiceFundingQuery(tx, f, 0)
		if err != nil {
			return err
		}
		if err = query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return err
		}
		rows, err = invoiceFundingRows(query, offset, limit)
		return err
	})
	return rows, total, err
}

func ExportAccountInvoiceFunding(ctx context.Context, f AccountInvoiceFundingFilter) ([]AccountInvoiceFundingRow, error) {
	query, err := invoiceFundingQuery(DB.WithContext(ctx), f, 0)
	if err != nil {
		return nil, err
	}
	rows, err := invoiceFundingRows(query, 0, MaxAccountInvoiceFundingExportRows+1)
	if err != nil {
		return nil, err
	}
	if len(rows) > MaxAccountInvoiceFundingExportRows {
		return nil, ErrAccountInvoiceExportLimit
	}
	return rows, nil
}

func GetAccountInvoiceFundingDetail(ctx context.Context, f AccountInvoiceFundingFilter, topUpID int, admin bool) (*AccountInvoiceFundingDetail, error) {
	if topUpID <= 0 || (!admin && f.UserID <= 0) {
		return nil, ErrAccountInvoiceInvalid
	}
	var detail AccountInvoiceFundingDetail
	err := accountInvoiceReadSnapshot(ctx, func(tx *gorm.DB) error {
		q, err := invoiceFundingQuery(tx, f, topUpID)
		if err != nil {
			return err
		}
		rows, err := invoiceFundingRows(q, 0, 1)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return gorm.ErrRecordNotFound
		}
		detail.AccountInvoiceFundingRow = rows[0]
		detail.Allocations = make([]AccountInvoiceFundingAllocation, 0)
		if detail.FundingID == 0 {
			return nil
		}
		if err := tx.Table("account_invoice_allocations AS a").Select("a.invoice_id, i.invoice_number, i.status, a.amount_fen, a.red_lettered_fen").
			Joins("JOIN account_invoices AS i ON i.id = a.invoice_id AND i.user_id = ?", detail.UserID).
			Where("a.funding_id = ?", detail.FundingID).Order("i.created_at DESC, i.id DESC").Scan(&detail.Allocations).Error; err != nil {
			return err
		}
		if admin {
			if err := tx.Where("funding_id = ? AND user_id = ?", detail.FundingID, detail.UserID).Order("id ASC").Find(&detail.Actions).Error; err != nil {
				return err
			}
			return EnrichAccountInvoiceActionActors(tx, detail.Actions)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &detail, nil
}
