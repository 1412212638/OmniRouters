package model

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

func RegisterHistoricalAccountInvoice(userID, actorID int, input AccountInvoiceHistoryInput) (*AccountInvoice, error) {
	input.InvoiceNumber = strings.TrimSpace(input.InvoiceNumber)
	input.Note = strings.TrimSpace(input.Note)
	key, err := newAccountInvoiceRequestKey(input.RequestKey, "historical")
	if err != nil || actorID <= 0 || !accountInvoiceAmountValid(input.AmountFen) || input.IssuedAt <= 0 || input.IssuedAt > common.GetTimestamp() ||
		!accountInvoiceReferenceValid(input.InvoiceNumber, 128) || !accountInvoiceTextValid(input.Note, 1000, true) {
		return nil, ErrAccountInvoiceInvalid
	}
	numberKey := accountInvoiceKey("invoice_number", strings.ToUpper(input.InvoiceNumber))
	digest := accountInvoiceKey(numberKey, strconv.FormatInt(input.AmountFen, 10), strconv.FormatInt(input.IssuedAt, 10), input.Note)
	var invoice *AccountInvoice
	err = accountInvoiceTx(userID, func(tx *gorm.DB) error {
		var err error
		invoice, err = accountInvoiceByRequest(tx, userID, key, digest)
		if err != nil || invoice != nil {
			return err
		}
		invoice = &AccountInvoice{
			UserID: userID, RequestKey: key, RequestDigest: digest, Status: AccountInvoiceStatusIssued,
			AmountFen: input.AmountFen, InvoiceNumber: input.InvoiceNumber, InvoiceNumberKey: &numberKey,
			IssuedAt: input.IssuedAt, Historical: true, Version: 1,
		}
		return insertAccountInvoice(tx, invoice, accountInvoiceAdminActor(actorID), "register_historical", input.Note)
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

func RecordAccountInvoiceRedLetter(invoiceID int64, actorID int, input AccountInvoiceRedLetterInput) (*AccountInvoice, error) {
	input.EvidenceReference = strings.TrimSpace(input.EvidenceReference)
	input.Note = strings.TrimSpace(input.Note)
	if actorID <= 0 || !accountInvoiceAmountValid(input.AmountFen) ||
		!accountInvoiceReferenceValid(input.EvidenceReference, 255) || !accountInvoiceTextValid(input.Note, 1000, false) {
		return nil, ErrAccountInvoiceInvalid
	}
	userID, err := GetAccountInvoiceOwnerID(invoiceID)
	if err != nil {
		return nil, err
	}
	key := accountInvoiceKey("red_letter", input.EvidenceReference)
	digest := accountInvoiceKey(strconv.FormatInt(invoiceID, 10), strconv.FormatInt(input.AmountFen, 10), input.Note)
	var invoice *AccountInvoice
	err = accountInvoiceTx(userID, func(tx *gorm.DB) error {
		var err error
		invoice, err = accountInvoiceByOwner(tx, invoiceID, userID)
		if err != nil {
			return err
		}
		prior, err := accountInvoiceActionExists(tx, key, digest)
		if err != nil || prior {
			return err
		}
		if invoice.Status != AccountInvoiceStatusIssued {
			return ErrAccountInvoiceState
		}
		if invoice.RedLetteredFen < 0 || invoice.RedLetteredFen > invoice.AmountFen || input.AmountFen > invoice.AmountFen-invoice.RedLetteredFen {
			return ErrAccountInvoiceInvalid
		}
		if err := applyAccountInvoiceRedLetter(tx, invoice, input.AmountFen); err != nil {
			return err
		}
		if err := tx.Model(invoice).Updates(map[string]any{
			"red_lettered_fen": invoice.RedLetteredFen + input.AmountFen,
			"version":          invoice.Version + 1,
		}).Error; err != nil {
			return err
		}
		if err := recordAccountInvoiceAction(tx, accountInvoiceAdminActor(actorID), &AccountInvoiceAction{
			UserID: userID, InvoiceID: invoiceID, Action: "red_letter",
			FromStatus: invoice.Status, ToStatus: invoice.Status, AmountFen: input.AmountFen,
			Note: input.Note, Reference: input.EvidenceReference, ActionKey: &key, RequestDigest: digest,
		}); err != nil {
			return err
		}
		invoice, err = accountInvoiceByOwner(tx, invoiceID, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

func applyAccountInvoiceRedLetter(tx *gorm.DB, invoice *AccountInvoice, amount int64) error {
	positions, _, err := accountInvoicePositions(tx, invoice.UserID)
	if err != nil {
		return err
	}
	var allocations []AccountInvoiceAllocation
	if err := tx.Where("invoice_id = ?", invoice.ID).Find(&allocations).Error; err != nil {
		return err
	}
	byFundingID := make(map[int64]*AccountInvoiceAllocation, len(allocations))
	var allocated, priorRedLettered int64
	for i := range allocations {
		allocation := &allocations[i]
		if !accountInvoiceAmountValid(allocation.AmountFen) || allocation.RedLetteredFen < 0 || allocation.RedLetteredFen > allocation.AmountFen {
			return ErrAccountInvoiceInvalid
		}
		if err := addAccountInvoiceFen(&allocated, allocation.AmountFen); err != nil {
			return err
		}
		if err := addAccountInvoiceFen(&priorRedLettered, allocation.RedLetteredFen); err != nil {
			return err
		}
		byFundingID[allocation.FundingID] = allocation
	}
	if allocated != invoice.AmountFen || priorRedLettered != invoice.RedLetteredFen {
		return ErrAccountInvoiceInvalid
	}

	remaining := amount
	changes := make(map[int64]int64, len(allocations))
	// Resolve the deficits caused by refunds first. Additional credit releases
	// newer allocations before older ones, preserving the original FIFO order.
	for _, position := range positions {
		allocation := byFundingID[position.ID]
		if allocation == nil {
			continue
		}
		deficit := position.ReservedFen + position.IssuedFen - (position.PaidFen - position.RefundedFen)
		applied := min(remaining, max(0, deficit), allocation.AmountFen-allocation.RedLetteredFen)
		changes[position.ID] = applied
		remaining -= applied
	}
	for i := len(positions) - 1; i >= 0 && remaining > 0; i-- {
		fundingID := positions[i].ID
		allocation := byFundingID[fundingID]
		if allocation == nil {
			continue
		}
		applied := min(remaining, allocation.AmountFen-allocation.RedLetteredFen-changes[fundingID])
		changes[fundingID] += applied
		remaining -= applied
	}
	if remaining != 0 {
		return ErrAccountInvoiceInvalid
	}
	for _, allocation := range allocations {
		if applied := changes[allocation.FundingID]; applied > 0 {
			if err := tx.Model(&allocation).UpdateColumn("red_lettered_fen", allocation.RedLetteredFen+applied).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
