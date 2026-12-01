package model

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const (
	accountInvoiceFundingEpay         = "epay_callback"
	accountInvoiceFundingManual       = "verified_history"
	maxAccountInvoiceAmountFen  int64 = 1<<53 - 1
)

func accountInvoiceAmountValid(amount int64) bool {
	return amount > 0 && amount <= maxAccountInvoiceAmountFen
}

func accountInvoiceTextValid(value string, max int, required bool) bool {
	if required && strings.TrimSpace(value) == "" {
		return false
	}
	return utf8.ValidString(value) && utf8.RuneCountInString(value) <= max && !strings.ContainsRune(value, 0)
}

func accountInvoiceReferenceValid(value string, max int) bool {
	return accountInvoiceTextValid(value, max, true) && strings.IndexFunc(value, unicode.IsControl) < 0
}

func accountInvoiceKey(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		_, _ = hash.Write([]byte(strconv.Itoa(len(part))))
		_, _ = hash.Write([]byte{':'})
		_, _ = hash.Write([]byte(part))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func accountInvoiceDBError(err error) error {
	var sqliteErr interface{ Code() int }
	var mysqlErr *mysql.MySQLError
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &sqliteErr):
		code := sqliteErr.Code()
		switch code {
		case 1555, 2067: // SQLITE_CONSTRAINT_PRIMARYKEY, SQLITE_CONSTRAINT_UNIQUE
			return ErrAccountInvoiceConflict
		}
		if primaryCode := code & 255; primaryCode == 5 || primaryCode == 6 {
			return ErrAccountInvoiceBusy
		}
	case errors.As(err, &mysqlErr):
		switch mysqlErr.Number {
		case 1062:
			return ErrAccountInvoiceConflict
		case 1205, 1213:
			return ErrAccountInvoiceBusy
		}
	case errors.As(err, &pgErr):
		switch pgErr.Code {
		case "23505":
			return ErrAccountInvoiceConflict
		case "40001", "40P01", "55P03":
			return ErrAccountInvoiceBusy
		}
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrAccountInvoiceConflict
	}
	return err
}

// All writes for one wallet are serialized. On SQLite this must be the first
// write-transaction statement so it obtains the database write lock before reads.
func lockAccountInvoiceUser(tx *gorm.DB, userID int) error {
	if userID <= 0 {
		return ErrAccountInvoiceInvalid
	}
	if tx.Dialector.Name() == "sqlite" {
		result := tx.Model(&User{}).Where("id = ?", userID).UpdateColumn("id", gorm.Expr("id"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	}
	var user User
	return lockForUpdate(tx).Select("id").Take(&user, userID).Error
}

func accountInvoiceTx(userID int, work func(*gorm.DB) error) error {
	return accountInvoiceDBError(DB.Transaction(func(tx *gorm.DB) error {
		if err := lockAccountInvoiceUser(tx, userID); err != nil {
			return err
		}
		return work(tx)
	}))
}

func insertAccountInvoiceFunding(tx *gorm.DB, funding AccountInvoiceFunding, actorID int, note string) (*AccountInvoiceFunding, error) {
	funding.EvidenceKey = accountInvoiceKey(PaymentProviderEpay, funding.EvidenceReference)
	// The wallet lock serializes writes to the same top-up. The unique evidence
	// key also protects against reusing one gateway payment across wallets.
	var existing AccountInvoiceFunding
	err := tx.Where("top_up_id = ?", funding.TopUpID).Take(&existing).Error
	if err == nil {
		if existing.UserID != funding.UserID || existing.EvidenceKey != funding.EvidenceKey || existing.PaidFen != funding.PaidFen ||
			(existing.Source != accountInvoiceFundingEpay && funding.Source != accountInvoiceFundingEpay && existing.PaidAt != funding.PaidAt) {
			return nil, ErrAccountInvoiceConflict
		}
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := tx.Create(&funding).Error; err != nil {
		return nil, err
	}
	if actorID > 0 {
		action := AccountInvoiceAction{UserID: funding.UserID, FundingID: funding.ID, Action: "verify_payment", AmountFen: funding.PaidFen, Note: note, Reference: funding.EvidenceReference}
		if err := recordAccountInvoiceAction(tx, accountInvoiceAdminActor(actorID), &action); err != nil {
			return nil, err
		}
	}
	return &funding, nil
}

func VerifyAccountInvoicePayment(userID, actorID int, input AccountInvoiceReconcileInput) (*AccountInvoiceFunding, error) {
	input.EvidenceReference = strings.TrimSpace(input.EvidenceReference)
	input.Note = strings.TrimSpace(input.Note)
	if actorID <= 0 || input.TopUpID <= 0 || !accountInvoiceAmountValid(input.PaidFen) || input.PaidAt <= 0 || input.PaidAt > common.GetTimestamp() ||
		!accountInvoiceReferenceValid(input.EvidenceReference, 255) || !accountInvoiceTextValid(input.Note, 1000, true) {
		return nil, ErrAccountInvoiceInvalid
	}
	var funding *AccountInvoiceFunding
	err := accountInvoiceTx(userID, func(tx *gorm.DB) error {
		// Completed payment facts are stable. A plain read keeps this transaction
		// from inverting the Epay callback's TopUp → User locking order.
		var topUp TopUp
		lookup := eligibleAccountInvoiceOrders(tx).Where("topup.id = ? AND topup.user_id = ?", input.TopUpID, userID)
		if err := lookup.Take(&topUp).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				var count int64
				if check := tx.Model(&TopUp{}).Where("id = ? AND user_id = ?", input.TopUpID, userID).Count(&count).Error; check != nil {
					return check
				}
				if count > 0 {
					return ErrAccountInvoiceInvalid
				}
			}
			return err
		}
		if topUp.InvoiceCheckoutFen > 0 && input.PaidFen != topUp.InvoiceCheckoutFen {
			return ErrAccountInvoicePaymentMismatch
		}
		var err error
		funding, err = insertAccountInvoiceFunding(tx, AccountInvoiceFunding{
			UserID: userID, TopUpID: topUp.Id, PaidFen: input.PaidFen, PaidAt: input.PaidAt,
			Source: accountInvoiceFundingManual, EvidenceReference: input.EvidenceReference,
		}, actorID, input.Note)
		return err
	})
	return funding, err
}

func RecordAccountInvoiceRefund(userID, actorID int, input AccountInvoiceRefundInput) (*AccountInvoiceFunding, error) {
	input.EvidenceReference = strings.TrimSpace(input.EvidenceReference)
	input.Note = strings.TrimSpace(input.Note)
	if actorID <= 0 || input.TopUpID <= 0 || !accountInvoiceAmountValid(input.AmountFen) ||
		!accountInvoiceReferenceValid(input.EvidenceReference, 255) || !accountInvoiceTextValid(input.Note, 1000, true) {
		return nil, ErrAccountInvoiceInvalid
	}
	var funding AccountInvoiceFunding
	err := accountInvoiceTx(userID, func(tx *gorm.DB) error {
		if err := tx.Where("top_up_id = ? AND user_id = ?", input.TopUpID, userID).Take(&funding).Error; err != nil {
			return err
		}
		key := accountInvoiceKey("refund", input.EvidenceReference)
		digest := accountInvoiceKey(strconv.FormatInt(funding.ID, 10), strconv.FormatInt(input.AmountFen, 10), input.Note)
		prior, err := accountInvoiceActionExists(tx, key, digest)
		if err != nil || prior {
			return err
		}
		if funding.RefundedFen < 0 || funding.RefundedFen > funding.PaidFen || input.AmountFen > funding.PaidFen-funding.RefundedFen {
			return ErrAccountInvoiceInvalid
		}
		funding.RefundedFen += input.AmountFen
		if err := tx.Model(&funding).Update("refunded_fen", funding.RefundedFen).Error; err != nil {
			return err
		}
		return recordAccountInvoiceAction(tx, accountInvoiceAdminActor(actorID), &AccountInvoiceAction{
			UserID: userID, FundingID: funding.ID, Action: "record_refund", AmountFen: input.AmountFen,
			Note: input.Note, Reference: input.EvidenceReference, ActionKey: &key, RequestDigest: digest,
		})
	})
	if err != nil {
		return nil, err
	}
	return &funding, nil
}

func accountInvoiceActionExists(tx *gorm.DB, key, digest string) (bool, error) {
	var existing AccountInvoiceAction
	err := tx.Where("action_key = ?", key).Take(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if existing.RequestDigest != digest {
		return false, ErrAccountInvoiceConflict
	}
	return true, nil
}
