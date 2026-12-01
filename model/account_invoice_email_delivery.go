package model

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

const (
	AccountInvoiceEmailPending   = "pending"
	AccountInvoiceEmailSending   = "sending"
	AccountInvoiceEmailSent      = "sent"
	AccountInvoiceEmailFailed    = "failed"
	AccountInvoiceEmailUncertain = "uncertain"

	AccountInvoiceEmailMissing         = "email_missing"
	AccountInvoiceEmailSiteURLInvalid  = "site_url_invalid"
	AccountInvoiceEmailTransportFailed = "transport_failed"
	AccountInvoiceEmailDeliveryUnknown = "delivery_uncertain"
)

// AccountInvoiceEmailDelivery is the persistent queue entry and delivery status
// for an official invoice. It never stores an email address or transport error.
type AccountInvoiceEmailDelivery struct {
	InvoiceID  int64  `json:"-" gorm:"primaryKey;autoIncrement:false"`
	Status     string `json:"status" gorm:"type:varchar(16);not null;index:idx_invoice_email_claim,priority:1"`
	Attempts   int64  `json:"attempts" gorm:"not null;default:0"`
	SentAt     int64  `json:"sent_at,omitempty"`
	ErrorCode  string `json:"error_code,omitempty" gorm:"type:varchar(24);not null;default:''"`
	LeaseUntil int64  `json:"-" gorm:"not null;default:0;index:idx_invoice_email_claim,priority:2"`
}

func GetAccountInvoiceEmailRecipient(ctx context.Context, invoiceID int64) (string, error) {
	tx := DB.WithContext(ctx)
	ownerID, err := accountInvoiceOwnerID(tx, invoiceID)
	if err != nil {
		return "", err
	}
	email, err := accountInvoiceDeliveryEmail(tx, ownerID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return email, err
}

func getAccountInvoiceEmailDelivery(tx *gorm.DB, invoiceID int64) (*AccountInvoiceEmailDelivery, error) {
	var delivery AccountInvoiceEmailDelivery
	err := tx.Where("invoice_id = ?", invoiceID).Take(&delivery).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &delivery, nil
}

func RetryAccountInvoiceEmail(ctx context.Context, invoiceID, expectedAttempts int64, actorID int) (*AccountInvoiceEmailDelivery, error) {
	if invoiceID <= 0 || expectedAttempts <= 0 || actorID <= 0 {
		return nil, ErrAccountInvoiceInvalid
	}
	pending := &AccountInvoiceEmailDelivery{InvoiceID: invoiceID, Attempts: expectedAttempts, Status: AccountInvoiceEmailPending}
	err := DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&AccountInvoiceEmailDelivery{}).
			Where("invoice_id = ? AND status = ? AND attempts = ?", invoiceID, AccountInvoiceEmailFailed, expectedAttempts).
			Updates(map[string]interface{}{"status": AccountInvoiceEmailPending, "error_code": ""})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrAccountInvoiceState
		}
		return recordAccountInvoiceEmailAction(tx, invoiceID, accountInvoiceAdminActor(actorID), "email_retry", expectedAttempts+1, "")
	})
	if err != nil {
		return nil, accountInvoiceDBError(err)
	}
	return pending, nil
}

func recordAccountInvoiceEmailAction(tx *gorm.DB, invoiceID int64, actor accountInvoiceActor, action string, attempt int64, errorCode string) error {
	ownerID, err := accountInvoiceOwnerID(tx, invoiceID)
	if err != nil {
		return err
	}
	return recordAccountInvoiceAction(tx, actor, &AccountInvoiceAction{
		UserID: ownerID, InvoiceID: invoiceID, Action: action, EmailAttempt: attempt, EmailErrorCode: errorCode,
	})
}

func ExpireAccountInvoiceEmailClaims(ctx context.Context, now int64) error {
	const batchSize = 64
	var lastID int64
	for {
		var expired []AccountInvoiceEmailDelivery
		err := DB.WithContext(ctx).Select("invoice_id", "attempts").
			Where("status = ? AND lease_until <= ? AND invoice_id > ?", AccountInvoiceEmailSending, now, lastID).
			Order("invoice_id ASC").Limit(batchSize).Find(&expired).Error
		if err != nil {
			return err
		}
		for _, delivery := range expired {
			// An attempt's lease is immutable. A concurrent worker may have
			// finished this attempt or a subsequent attempt may already be running.
			err := FinishAccountInvoiceEmail(ctx, delivery, 0, AccountInvoiceEmailDeliveryUnknown)
			if err != nil && !errors.Is(err, ErrAccountInvoiceState) {
				return err
			}
		}
		if len(expired) < batchSize {
			return nil
		}
		lastID = expired[len(expired)-1].InvoiceID
	}
}

func ClaimAccountInvoiceEmail(ctx context.Context, leaseUntil int64) (*AccountInvoiceEmailDelivery, error) {
	var candidates []AccountInvoiceEmailDelivery
	db := DB.WithContext(ctx)
	if err := db.Select("invoice_id", "attempts").Where("status = ?", AccountInvoiceEmailPending).
		Order("invoice_id ASC").Limit(16).Find(&candidates).Error; err != nil {
		return nil, err
	}
	for _, delivery := range candidates {
		result := db.Model(&AccountInvoiceEmailDelivery{}).
			Where("invoice_id = ? AND status = ? AND attempts = ?", delivery.InvoiceID, AccountInvoiceEmailPending, delivery.Attempts).
			Updates(map[string]interface{}{
				"status": AccountInvoiceEmailSending, "attempts": gorm.Expr("attempts + 1"), "lease_until": leaseUntil,
			})
		if result.Error != nil {
			return nil, result.Error
		}
		if result.RowsAffected == 1 {
			delivery.Status = AccountInvoiceEmailSending
			delivery.Attempts++
			delivery.LeaseUntil = leaseUntil
			return &delivery, nil
		}
	}
	return nil, nil
}

func FinishAccountInvoiceEmail(ctx context.Context, delivery AccountInvoiceEmailDelivery, sentAt int64, errorCode string) error {
	status, action := AccountInvoiceEmailFailed, "email_failed"
	switch errorCode {
	case "":
		if sentAt <= 0 {
			return ErrAccountInvoiceInvalid
		}
		status, action = AccountInvoiceEmailSent, "email_sent"
	case AccountInvoiceEmailDeliveryUnknown:
		status, action = AccountInvoiceEmailUncertain, "email_uncertain"
	case AccountInvoiceEmailMissing, AccountInvoiceEmailSiteURLInvalid, AccountInvoiceEmailTransportFailed:
	default:
		return ErrAccountInvoiceInvalid
	}
	if status != AccountInvoiceEmailSent {
		sentAt = 0
	}
	return DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&AccountInvoiceEmailDelivery{}).
			Where("invoice_id = ? AND status = ? AND attempts = ?", delivery.InvoiceID, AccountInvoiceEmailSending, delivery.Attempts).
			Updates(map[string]interface{}{
				"status": status, "sent_at": sentAt, "error_code": errorCode, "lease_until": 0,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrAccountInvoiceState
		}
		return recordAccountInvoiceEmailAction(tx, delivery.InvoiceID, accountInvoiceActor{kind: accountInvoiceActorSystem}, action, delivery.Attempts, errorCode)
	})
}
