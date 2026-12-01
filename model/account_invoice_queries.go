package model

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

func validAccountInvoiceStatus(status string) bool {
	switch status {
	case AccountInvoiceStatusPending, AccountInvoiceStatusNeedsInfo, AccountInvoiceStatusProcessing, AccountInvoiceStatusIssued, AccountInvoiceStatusRejected, AccountInvoiceStatusCanceled:
		return true
	default:
		return false
	}
}

func ListAccountInvoices(filter AccountInvoiceListFilter) ([]AccountInvoice, int64, error) {
	return ListAccountInvoicesContext(context.Background(), filter)
}

func ListAccountInvoicesContext(ctx context.Context, filter AccountInvoiceListFilter) ([]AccountInvoice, int64, error) {
	if filter.UserID < 0 || filter.TargetRoleBelow < 0 || (filter.Status != "" && !validAccountInvoiceStatus(filter.Status)) || filter.Offset < 0 || filter.Limit <= 0 || filter.Limit > 100 {
		return nil, 0, ErrAccountInvoiceInvalid
	}
	if filter.InvoiceID < 0 || !accountInvoiceDateRangeOK(filter.StartTime, filter.EndTime) ||
		(filter.InvoiceNumber != "" && !accountInvoiceReferenceValid(filter.InvoiceNumber, 128)) ||
		(filter.TradeNo != "" && !accountInvoiceReferenceValid(filter.TradeNo, 255)) {
		return nil, 0, ErrAccountInvoiceInvalid
	}
	var total int64
	rows := make([]AccountInvoice, 0)
	err := accountInvoiceReadSnapshot(ctx, func(tx *gorm.DB) error {
		query := tx.Model(&AccountInvoice{})
		if filter.InvoiceID > 0 {
			query = query.Where("id = ?", filter.InvoiceID)
		}
		if filter.InvoiceNumber != "" {
			key := accountInvoiceKey("invoice_number", strings.ToUpper(filter.InvoiceNumber))
			query = query.Where("(invoice_number_key = ? OR (invoice_number_key IS NULL AND invoice_number = ?))", key, filter.InvoiceNumber)
		}
		if filter.TradeNo != "" {
			orders := tx.Table("account_invoice_allocations AS a").Select("1").
				Joins("JOIN account_invoice_fundings AS f ON f.id = a.funding_id").
				Joins("JOIN top_ups AS t ON t.id = f.top_up_id AND t.user_id = f.user_id").
				Where("a.invoice_id = account_invoices.id AND f.user_id = account_invoices.user_id AND t.trade_no = ?", filter.TradeNo)
			query = query.Where("EXISTS (?)", orders)
		}
		if filter.StartTime > 0 {
			query = query.Where("created_at >= ?", filter.StartTime)
		}
		if filter.EndTime > 0 {
			query = query.Where("created_at < ?", filter.EndTime)
		}
		if filter.UserID > 0 {
			query = query.Where("user_id = ?", filter.UserID)
		}
		if filter.Status != "" {
			query = query.Where("status = ?", filter.Status)
		}
		if filter.TargetRoleBelow > 0 {
			eligibleUsers := tx.Model(&User{}).Select("id").Where("role < ?", filter.TargetRoleBelow)
			query = query.Where("user_id IN (?)", eligibleUsers)
		}
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return err
		}
		return query.Omit("profile_cipher", "request_key", "request_digest").Order("created_at DESC, id DESC").Offset(filter.Offset).Limit(filter.Limit).Find(&rows).Error
	})
	return rows, total, err
}

// An owner ID of zero is reserved for authorized administrator callers.
func accountInvoiceByOwner(tx *gorm.DB, invoiceID int64, ownerID int) (*AccountInvoice, error) {
	if invoiceID <= 0 || ownerID < 0 {
		return nil, ErrAccountInvoiceInvalid
	}
	query := tx.Where("id = ?", invoiceID)
	if ownerID > 0 {
		query = query.Where("user_id = ?", ownerID)
	}
	var invoice AccountInvoice
	if err := query.Take(&invoice).Error; err != nil {
		return nil, err
	}
	return &invoice, nil
}

// GetAccountInvoiceOwnerID exposes only the owner ID for administrator authorization.
func GetAccountInvoiceOwnerID(invoiceID int64) (int, error) {
	return accountInvoiceOwnerID(DB, invoiceID)
}

func accountInvoiceOwnerID(tx *gorm.DB, invoiceID int64) (int, error) {
	if invoiceID <= 0 {
		return 0, ErrAccountInvoiceInvalid
	}
	var invoice AccountInvoice
	if err := tx.Select("user_id").Where("id = ?", invoiceID).Take(&invoice).Error; err != nil {
		return 0, err
	}
	return invoice.UserID, nil
}

func GetAccountInvoiceDetails(invoiceID int64, ownerID int) (*AccountInvoiceDetails, error) {
	return GetAccountInvoiceDetailsContext(context.Background(), invoiceID, ownerID)
}

func GetAccountInvoiceDetailsContext(ctx context.Context, invoiceID int64, ownerID int) (*AccountInvoiceDetails, error) {
	var details AccountInvoiceDetails
	err := accountInvoiceReadSnapshot(ctx, func(tx *gorm.DB) error {
		invoice, err := accountInvoiceByOwner(tx, invoiceID, ownerID)
		if err != nil {
			return err
		}
		details.AccountInvoice = *invoice
		if ownerID != 0 {
			return nil
		}
		err = invoiceAllocationQuery(tx, invoiceID, invoice.UserID).
			Select(`allocation.funding_id, allocation.amount_fen, allocation.red_lettered_fen, funding.top_up_id,
				funding.paid_fen, funding.refunded_fen, funding.paid_at, top_up.trade_no`).Scan(&details.Allocations).Error
		if err != nil {
			return err
		}
		if err = tx.Where("invoice_id = ? AND user_id = ?", invoiceID, invoice.UserID).Order("id ASC").Find(&details.Actions).Error; err != nil {
			return err
		}
		if err = EnrichAccountInvoiceActionActors(tx, details.Actions); err != nil {
			return err
		}
		details.EmailDelivery, err = getAccountInvoiceEmailDelivery(tx, invoiceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &details, nil
}

// An owner ID of zero is reserved for authorized administrators. Applying the
// invoice filters directly in the document query keeps ownership and visibility
// checks coupled to the private bytes being retrieved.
func GetAccountInvoiceDocument(invoiceID int64, ownerID int) ([]byte, error) {
	if invoiceID <= 0 || ownerID < 0 {
		return nil, ErrAccountInvoiceInvalid
	}
	query := DB.Table("account_invoice_documents AS document").Select("document.pdf").
		Joins("JOIN account_invoices AS invoice ON invoice.id = document.invoice_id").
		Where("document.invoice_id = ? AND invoice.status = ? AND invoice.has_document = ?", invoiceID, AccountInvoiceStatusIssued, true)
	if ownerID > 0 {
		query = query.Where("invoice.user_id = ?", ownerID)
	}
	var document AccountInvoiceDocument
	if err := query.Take(&document).Error; err != nil {
		return nil, err
	}
	if len(document.PDF) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return document.PDF, nil
}

func accountInvoiceByRequest(tx *gorm.DB, userID int, key, digest string) (*AccountInvoice, error) {
	var existing AccountInvoice
	err := tx.Where("user_id = ? AND request_key = ?", userID, key).Take(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if existing.RequestDigest != digest {
		return nil, ErrAccountInvoiceConflict
	}
	return &existing, nil
}
