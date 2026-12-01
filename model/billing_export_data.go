package model

import (
	"context"
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const BillingExportRowLimit = 25000
const billingExportLogBatchSize = 2000

var ErrBillingExportTooManyRows = errors.New("billing export exceeds the row limit")

// BillingExportPayment contains the public merchant order number and verified
// CNY amount. An order without payment evidence has no amount.
type BillingExportPayment struct {
	UserID    int
	TradeNo   string
	PostedAt  int64
	AmountFen int64
}

type BillingExportSubscription struct {
	UserID       int
	TradeNo      string
	PostedAt     int64
	WalletCharge *string // nil for external payments, empty for a missing wallet debit snapshot
}

type BillingExportData struct {
	Payments       []BillingExportPayment
	PaymentRefunds []BillingExportPayment
	Subscriptions  []BillingExportSubscription
	Funding        []WalletFundingEntry
	Transfers      []OrganizationWalletTransaction
}

func (data BillingExportData) RowCount() int {
	return len(data.Payments) + len(data.PaymentRefunds) + len(data.Subscriptions) + len(data.Funding) + len(data.Transfers)
}

func LoadBillingExportData(ctx context.Context, scope BillingExport, start, end int64) (BillingExportData, error) {
	var data BillingExportData
	db := DB.WithContext(ctx)
	topups := db.Table("top_ups AS topup").Where("topup.status = ?", common.TopUpStatusSuccess)
	transfers := db.Model(&OrganizationWalletTransaction{}).
		Select("user_id, created_at, amount, type").Where("created_at >= ? AND created_at < ?", start, end).Order("id ASC")
	if scope.OrganizationID == 0 {
		err := loadPersonalBillingFunds(db, topups, scope, start, end, &data)
		if err != nil {
			return data, err
		}
		transfers = transfers.Where("user_id = ? AND type = ?", scope.UserID, "transfer_in")
	} else {
		payments := topups.Select("topup.user_id, topup.complete_time AS posted_at, topup.trade_no").
			Where("topup.organization_id = ? AND topup.complete_time >= ? AND topup.complete_time < ?", scope.OrganizationID, start, end).
			Order("topup.id ASC")
		if err := findBillingRecords(payments, &data.Payments); err != nil {
			return data, err
		}
		transfers = transfers.Where("organization_id = ? AND type IN ?", scope.OrganizationID, []string{"topup", "transfer_in"})
	}
	if err := findBillingRecords(transfers, &data.Transfers); err != nil {
		return data, err
	}
	if data.RowCount() > BillingExportRowLimit {
		return data, ErrBillingExportTooManyRows
	}
	return data, nil
}

func loadPersonalBillingFunds(db, topups *gorm.DB, scope BillingExport, start, end int64, data *BillingExportData) error {
	cutoff := scope.Cutoff()
	orders := topups.Where("topup.user_id = ? AND COALESCE(topup.organization_id, 0) = 0 AND topup.complete_time < ?", scope.UserID, cutoff).
		Where("NOT EXISTS (?)", db.Model(&SubscriptionOrder{}).Select("1").
			Where("subscription_orders.user_id = topup.user_id AND subscription_orders.trade_no = topup.trade_no")).
		Session(&gorm.Session{})
	// A manually verified legacy payment may have a different payment date from
	// the wallet credit. Only evidence already recorded at the cutoff can move it.
	// A verified legacy custom method remains valid if it is later disabled.
	withReceipt := orders.Joins(`LEFT JOIN account_invoice_fundings AS receipt ON receipt.top_up_id = topup.id AND receipt.user_id = topup.user_id
		AND receipt.created_at < ? AND receipt.paid_at > 0 AND receipt.paid_fen BETWEEN 1 AND ?
		AND (topup.payment_provider = ? OR (COALESCE(topup.payment_provider, '') = '' AND LOWER(TRIM(COALESCE(topup.payment_method, ''))) NOT IN ?))`,
		cutoff, maxAccountInvoiceAmountFen, PaymentProviderEpay, []string{PaymentMethodStripe, PaymentMethodCreem, PaymentMethodWaffo, PaymentMethodWaffoPancake, PaymentMethodBalance}).
		Session(&gorm.Session{})
	const paidAt = "COALESCE(receipt.paid_at, topup.complete_time)"
	payments := withReceipt.Select("topup.user_id, topup.trade_no, "+paidAt+" AS posted_at, COALESCE(receipt.paid_fen, 0) AS amount_fen").
		Where(paidAt+" >= ? AND "+paidAt+" < ?", start, end).Order("topup.id ASC")
	if err := findBillingRecords(payments, &data.Payments); err != nil {
		return err
	}
	// The immutable refund action supplies the registration time and increment.
	// The cumulative refunded_fen on the original receipt has no period of its own.
	refunds := withReceipt.Joins("JOIN account_invoice_actions AS refund ON refund.funding_id = receipt.id AND refund.user_id = receipt.user_id").
		Select("refund.user_id, topup.trade_no, refund.created_at AS posted_at, refund.amount_fen").
		Where("refund.action = ? AND refund.created_at >= ? AND refund.created_at < ? AND refund.amount_fen BETWEEN 1 AND ?", "record_refund", start, end, maxAccountInvoiceAmountFen).
		Order("refund.id ASC")
	if err := findBillingRecords(refunds, &data.PaymentRefunds); err != nil {
		return err
	}
	subscriptions := db.Model(&SubscriptionOrder{}).
		Select(`user_id, trade_no, complete_time AS posted_at,
			CASE WHEN payment_provider = ? OR (COALESCE(payment_provider, '') = '' AND payment_method = ?)
			THEN COALESCE(provider_payload, '') END AS wallet_charge`, PaymentProviderBalance, PaymentMethodBalance).
		Where("user_id = ? AND status = ? AND complete_time >= ? AND complete_time < ?", scope.UserID, common.TopUpStatusSuccess, start, end).Order("id ASC")
	if err := findBillingRecords(subscriptions, &data.Subscriptions); err != nil {
		return err
	}
	// A gift, adjustment, or internal reference is never a public order number.
	funding := db.Table("wallet_funding_entries AS entry").
		Joins("LEFT JOIN (?) AS payment ON payment.trade_no = entry.reference AND payment.user_id = entry.user_id AND entry.kind = ? AND entry.source = ?",
			orders.Select("topup.user_id, topup.trade_no"), FundingPaid, "topup").
		Select("entry.user_id, entry.created_at, entry.amount, entry.kind, COALESCE(payment.trade_no, '') AS reference").
		Where("entry.user_id = ? AND entry.created_at >= ? AND entry.created_at < ?", scope.UserID, start, end).Order("entry.id ASC")
	return findBillingRecords(funding, &data.Funding)
}

// VisitBillingExportLogs reads the scoped billing records in bounded batches.
// The caller consumes a batch before returning from visit.
func VisitBillingExportLogs(ctx context.Context, scope BillingExport, start, end int64, visit func([]Log) error) error {
	query := billingExportLogs(ctx, scope, start, end).
		Select("id, user_id, created_at, type, token_id, token_name, model_name, quota, prompt_tokens, completion_tokens, use_time, other")
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		// ClickHouse log IDs may be zero. Stream the rows from the separate log
		// database without relying on an ID or request ID being unique.
		return visitClickHouseBillingExportLogs(query, visit)
	}

	// Fix the upper ID before the first page so new rows appended during the
	// export do not enter later pages, even if their posting time is backdated.
	var lastLog Log
	last := LOG_DB.WithContext(ctx).Model(&Log{}).Select("id").Order("id DESC").Limit(1).Find(&lastLog)
	if last.Error != nil || last.RowsAffected == 0 {
		return last.Error
	}
	query = query.Where("id <= ?", lastLog.Id).
		Order("created_at ASC, id ASC").Limit(billingExportLogBatchSize).
		Session(&gorm.Session{})

	var batch []Log
	var cursor *Log
	for {
		page := query
		if cursor != nil {
			page = page.Where("created_at >= ? AND (created_at > ? OR id > ?)", cursor.CreatedAt, cursor.CreatedAt, cursor.Id)
		}
		if err := page.Find(&batch).Error; err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		lastRow := batch[len(batch)-1]
		if err := visit(batch); err != nil {
			return err
		}
		if len(batch) < billingExportLogBatchSize {
			return nil
		}
		cursor = &lastRow
	}
}

func visitClickHouseBillingExportLogs(query *gorm.DB, visit func([]Log) error) error {
	rows, err := query.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()

	batch := make([]Log, 0, billingExportLogBatchSize)
	for rows.Next() {
		batch = batch[:len(batch)+1]
		if err := query.ScanRows(rows, &batch[len(batch)-1]); err != nil {
			return err
		}
		if len(batch) == billingExportLogBatchSize {
			if err := visit(batch); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(batch) > 0 {
		return visit(batch)
	}
	return nil
}

func findBillingRecords[T any](query *gorm.DB, rows *[]T) error {
	if err := query.Limit(BillingExportRowLimit + 1).Find(rows).Error; err != nil {
		return err
	}
	if len(*rows) > BillingExportRowLimit {
		return ErrBillingExportTooManyRows
	}
	return nil
}

func BillingTaskSources(ctx context.Context, scope BillingExport, taskIDs []string) (map[string]Task, error) {
	tasks := make(map[string]Task, len(taskIDs))
	for start := 0; start < len(taskIDs); start += 400 {
		end := min(start+400, len(taskIDs))
		query := DB.WithContext(ctx).Model(&Task{}).Select("task_id, user_id, submit_time, start_time, finish_time, private_data").Where("task_id IN ?", taskIDs[start:end])
		if scope.OrganizationID == 0 {
			query = query.Where("user_id = ? AND COALESCE(organization_id, 0) = 0", scope.UserID)
		} else {
			query = query.Where("organization_id = ?", scope.OrganizationID)
		}
		var batch []Task
		if err := query.Find(&batch).Error; err != nil {
			return nil, err
		}
		for _, task := range batch {
			tasks[task.TaskID] = task
		}
	}
	return tasks, nil
}

func BillingSubscriptionModes(ctx context.Context, userID int, subscriptionIDs []int) (map[int]string, error) {
	modes := make(map[int]string, len(subscriptionIDs))
	for start := 0; start < len(subscriptionIDs); start += 400 {
		end := min(start+400, len(subscriptionIDs))
		var subscriptions []UserSubscription
		err := DB.WithContext(ctx).Model(&UserSubscription{}).Select("id, billing_mode").
			Where("user_id = ? AND id IN ?", userID, subscriptionIDs[start:end]).Find(&subscriptions).Error
		if err != nil {
			return nil, err
		}
		for _, subscription := range subscriptions {
			modes[subscription.Id] = subscription.BillingMode
		}
	}
	return modes, nil
}
