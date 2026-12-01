package model

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type AccountInvoicePublicAllocation struct {
	TopUpID        int    `json:"topup_id"`
	TradeNo        string `json:"trade_no,omitempty"`
	PaidAt         int64  `json:"paid_at"`
	AmountFen      int64  `json:"amount_fen"`
	RedLetteredFen int64  `json:"red_lettered_fen"`
}

type AccountInvoicePublicEmail struct {
	Status string `json:"status"`
	SentAt int64  `json:"sent_at,omitempty"`
}

type AccountInvoicePublicDetails struct {
	AccountInvoice
	Allocations   []AccountInvoicePublicAllocation `json:"allocations"`
	Actions       []AccountInvoicePublicAction     `json:"actions"`
	EmailDelivery *AccountInvoicePublicEmail       `json:"email_delivery,omitempty"`
}

func invoiceAllocationQuery(tx *gorm.DB, invoiceID int64, userID int) *gorm.DB {
	return tx.Table("account_invoice_allocations AS allocation").
		Joins("JOIN account_invoice_fundings AS funding ON funding.id = allocation.funding_id AND funding.user_id = ?", userID).
		Joins("LEFT JOIN top_ups AS top_up ON top_up.id = funding.top_up_id AND top_up.user_id = funding.user_id").
		Where("allocation.invoice_id = ?", invoiceID).Order("funding.paid_at ASC, funding.id ASC")
}

// A customer's copy includes the application, public milestones and allocated
// amounts. Internal action records, funding evidence and mail diagnostics are
// not part of this response type.
func GetOwnAccountInvoiceDetails(ctx context.Context, invoiceID int64, ownerID int) (*AccountInvoicePublicDetails, error) {
	if ownerID <= 0 {
		return nil, ErrAccountInvoiceInvalid
	}
	var detail AccountInvoicePublicDetails
	err := accountInvoiceReadSnapshot(ctx, func(tx *gorm.DB) error {
		invoice, err := accountInvoiceByOwner(tx, invoiceID, ownerID)
		if err != nil {
			return err
		}
		detail.AccountInvoice = *invoice
		detail.Allocations = make([]AccountInvoicePublicAllocation, 0)
		err = invoiceAllocationQuery(tx, invoiceID, ownerID).Select(`funding.top_up_id, top_up.trade_no, funding.paid_at, allocation.amount_fen, allocation.red_lettered_fen`).Scan(&detail.Allocations).Error
		if err != nil {
			return err
		}
		detail.Actions, err = listAccountInvoicePublicActions(tx, invoiceID, ownerID)
		if err != nil {
			return err
		}
		var delivery AccountInvoicePublicEmail
		err = tx.Model(&AccountInvoiceEmailDelivery{}).Select("status", "sent_at").Where("invoice_id = ?", invoiceID).Take(&delivery).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err == nil {
			detail.EmailDelivery = &delivery
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &detail, nil
}
