package model

import (
	"gorm.io/gorm"
)

type accountInvoiceFundingPosition struct {
	AccountInvoiceFunding
	ReservedFen  int64
	IssuedFen    int64
	AvailableFen int64 `gorm:"-"`
}

func addAccountInvoiceFen(total *int64, amount int64) error {
	if amount < 0 || amount > maxAccountInvoiceAmountFen-*total {
		return ErrAccountInvoiceInvalid
	}
	*total += amount
	return nil
}

func accountInvoicePositions(tx *gorm.DB, userID int) ([]accountInvoiceFundingPosition, AccountInvoiceBalance, error) {
	var positions []accountInvoiceFundingPosition
	err := tx.Table("account_invoice_fundings AS funding").
		Select(`funding.*,
			COALESCE(SUM(CASE WHEN invoice.status IN (?, ?, ?) THEN allocation.amount_fen ELSE 0 END), 0) AS reserved_fen,
			COALESCE(SUM(CASE WHEN invoice.status = ? THEN allocation.amount_fen - allocation.red_lettered_fen ELSE 0 END), 0) AS issued_fen`,
			AccountInvoiceStatusPending, AccountInvoiceStatusNeedsInfo, AccountInvoiceStatusProcessing, AccountInvoiceStatusIssued).
		Joins("LEFT JOIN account_invoice_allocations AS allocation ON allocation.funding_id = funding.id").
		Joins("LEFT JOIN account_invoices AS invoice ON invoice.id = allocation.invoice_id AND invoice.user_id = funding.user_id").
		Where("funding.user_id = ?", userID).
		Group("funding.id, funding.user_id, funding.top_up_id, funding.paid_fen, funding.refunded_fen, funding.paid_at, funding.source, funding.evidence_reference, funding.evidence_key, funding.created_at").
		Order("funding.paid_at ASC, funding.id ASC").Scan(&positions).Error
	var balance AccountInvoiceBalance
	if err != nil {
		return nil, balance, err
	}
	for i := range positions {
		position := &positions[i]
		position.AvailableFen, err = invoiceFundingAvailableFen(position.PaidFen, position.RefundedFen, position.ReservedFen, position.IssuedFen)
		if err != nil {
			return nil, balance, err
		}
		if err := addAccountInvoiceFen(&balance.VerifiedPaidFen, position.PaidFen); err != nil {
			return nil, balance, err
		}
		if err := addAccountInvoiceFen(&balance.RefundedFen, position.RefundedFen); err != nil {
			return nil, balance, err
		}
		if err := addAccountInvoiceFen(&balance.ReservedFen, position.ReservedFen); err != nil {
			return nil, balance, err
		}
		if err := addAccountInvoiceFen(&balance.IssuedFen, position.IssuedFen); err != nil {
			return nil, balance, err
		}
		if err := addAccountInvoiceFen(&balance.AvailableFen, position.AvailableFen); err != nil {
			return nil, balance, err
		}
	}
	// A refund can put one payment at a deficit after an allocation. Free
	// amounts on other payments cannot bring account-wide allocations above
	// the verified, unrefunded total.
	netAvailable := balance.VerifiedPaidFen - balance.RefundedFen - balance.ReservedFen - balance.IssuedFen
	available := min(balance.AvailableFen, max(0, netAvailable))
	balance.AdjustmentFen = balance.AvailableFen - available
	balance.AvailableFen = available
	return positions, balance, nil
}

func invoiceFundingAvailableFen(paid, refunded, reserved, issued int64) (int64, error) {
	if !accountInvoiceAmountValid(paid) || refunded < 0 || refunded > paid || reserved < 0 || reserved > maxAccountInvoiceAmountFen || issued < 0 || issued > maxAccountInvoiceAmountFen {
		return 0, ErrAccountInvoiceInvalid
	}
	return max(0, paid-refunded-reserved-issued), nil
}

func GetAccountInvoiceBalance(userID int) (AccountInvoiceBalance, error) {
	if userID <= 0 {
		return AccountInvoiceBalance{}, ErrAccountInvoiceInvalid
	}
	_, balance, err := accountInvoicePositions(DB, userID)
	return balance, err
}

func allocateAccountInvoice(tx *gorm.DB, invoice *AccountInvoice, positions []accountInvoiceFundingPosition) error {
	remaining := invoice.AmountFen
	var allocations []AccountInvoiceAllocation
	for _, position := range positions {
		amount := min(remaining, position.AvailableFen)
		if amount == 0 {
			continue
		}
		allocations = append(allocations, AccountInvoiceAllocation{InvoiceID: invoice.ID, FundingID: position.ID, AmountFen: amount})
		remaining -= amount
		if remaining == 0 {
			break
		}
	}
	if remaining != 0 {
		return ErrAccountInvoiceInsufficient
	}
	return tx.CreateInBatches(allocations, 100).Error
}

func validateAccountInvoiceAllocations(tx *gorm.DB, invoice *AccountInvoice) error {
	positions, balance, err := accountInvoicePositions(tx, invoice.UserID)
	if err != nil {
		return err
	}
	// Refunds on other payments can lower the account-wide issuance limit.
	if invoice.AmountFen > balance.VerifiedPaidFen-balance.RefundedFen-balance.IssuedFen {
		return ErrAccountInvoiceRefundConflict
	}
	byFundingID := make(map[int64]accountInvoiceFundingPosition, len(positions))
	for _, position := range positions {
		byFundingID[position.ID] = position
	}
	var allocations []AccountInvoiceAllocation
	if err := tx.Where("invoice_id = ?", invoice.ID).Find(&allocations).Error; err != nil {
		return err
	}
	var total int64
	for _, allocation := range allocations {
		position, found := byFundingID[allocation.FundingID]
		if !found || allocation.AmountFen <= 0 || allocation.RedLetteredFen != 0 ||
			position.ReservedFen+position.IssuedFen > position.PaidFen-position.RefundedFen {
			return ErrAccountInvoiceRefundConflict
		}
		if err := addAccountInvoiceFen(&total, allocation.AmountFen); err != nil {
			return err
		}
	}
	if total != invoice.AmountFen {
		return ErrAccountInvoiceInvalid
	}
	return nil
}
