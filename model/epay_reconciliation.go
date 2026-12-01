package model

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// EpayConfirmation carries authenticated payment details. An order expired by
// our polling policy can still receive a matching late payment.
type EpayConfirmation struct {
	PaidFen      int64
	Receipt      string
	FromQuery    bool
	SaveEvidence bool
}

func EpayCheckoutFen(order *TopUp) int64 {
	if order.InvoiceCheckoutFen > 0 {
		return order.InvoiceCheckoutFen
	}
	if math.IsNaN(order.Money) || math.IsInf(order.Money, 0) || order.Money <= 0 {
		return 0
	}
	// Mirror the two-decimal string sent to Purchase, including tie rounding.
	amount, err := decimal.NewFromString(strconv.FormatFloat(order.Money, 'f', 2, 64))
	if err != nil || amount.GreaterThan(decimal.NewFromInt(maxAccountInvoiceAmountFen).Shift(-2)) {
		return 0
	}
	return amount.Shift(2).IntPart()
}

func ConfirmEpayPayment(tradeNo, method, ip string, confirmation EpayConfirmation) (bool, error) {
	_, done, err := rechargeEpay(tradeNo, method, ip, &confirmation)
	return done, err
}

// Epay checkout has always generated USR<userId>NO... merchant references.
// Use that marker together with the payment method before adopting a historic
// order whose provider column was never populated.
func epayPollScope(db *gorm.DB) *gorm.DB {
	return db.Where("(payment_provider = ? OR ((payment_provider = '' OR payment_provider IS NULL) AND trade_no LIKE ? AND payment_method <> '' AND LOWER(payment_method) NOT IN ?))", PaymentProviderEpay, "USR%NO%", []string{PaymentMethodStripe, PaymentMethodCreem, PaymentMethodWaffo, PaymentMethodWaffoPancake, PaymentMethodBalance})
}

func dueEpayOrders(ctx context.Context, now, createdBefore int64) *gorm.DB {
	return epayPollScope(DB.WithContext(ctx).Model(&TopUp{})).Where("epay_next_check_at >= 0 AND epay_next_check_at <= ? AND create_time <= ?", now, createdBefore).
		Where("(status = ? OR (status = ? AND epay_next_check_at > 0) OR (status = ? AND epay_poll_receipt <> ''))", common.TopUpStatusPending, common.TopUpStatusExpired, common.TopUpStatusSuccess)
}

func DueEpayOrders(ctx context.Context, now, createdBefore int64, limit int) ([]TopUp, error) {
	// Reserve half the batch for scheduled checks when importing a large backlog.
	due := func() *gorm.DB { return dueEpayOrders(ctx, now, createdBefore).Order("epay_next_check_at, id") }
	var scheduled, backlog []TopUp
	if err := due().Where("epay_next_check_at > 0").Limit((limit + 1) / 2).Find(&scheduled).Error; err != nil {
		return nil, err
	}
	if len(scheduled) < limit {
		if err := due().Where("epay_next_check_at = 0").Limit(limit - len(scheduled)).Find(&backlog).Error; err != nil {
			return nil, err
		}
	}
	return append(scheduled, backlog...), nil
}

// Claim before contacting the gateway. Both the state and previous due time
// must still match, including when a lease changes hands or a callback wins.
func ScheduleEpayCheck(ctx context.Context, order *TopUp, next int64) (bool, error) {
	query := epayPollScope(DB.WithContext(ctx).Model(&TopUp{})).Where("id = ? AND status = ? AND epay_next_check_at = ?", order.Id, order.Status, order.EpayNextCheckAt)
	updates := map[string]any{"epay_next_check_at": next}
	if order.PaymentProvider == "" {
		if strings.HasPrefix(order.TradeNo, "USR"+strconv.Itoa(order.UserId)+"NO") {
			updates["payment_provider"] = PaymentProviderEpay
		} else {
			result := query.UpdateColumn("epay_next_check_at", -1)
			return false, result.Error
		}
	}
	result := query.Updates(updates)
	return result.RowsAffected == 1, result.Error
}

func ExpireUnpaidEpayOrder(ctx context.Context, order *TopUp, checkAt, next int64) (bool, error) {
	result := DB.WithContext(ctx).Model(&TopUp{}).Where("id = ? AND payment_provider = ? AND status = ? AND epay_next_check_at = ?", order.Id, PaymentProviderEpay, common.TopUpStatusPending, checkAt).Updates(map[string]any{"status": common.TopUpStatusExpired, "epay_next_check_at": next})
	return result.RowsAffected == 1, result.Error
}

// Store the receipt with the wallet credit first. If the evidence write fails,
// the next poll resumes locally even when the gateway never sends a callback.
func FinishEpayPollEvidence(ctx context.Context, order *TopUp) error {
	return DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var paid TopUp
		if err := lockForUpdate(tx).First(&paid, order.Id).Error; err != nil {
			return err
		}
		if strings.TrimSpace(paid.EpayPollReceipt) == "" {
			return nil
		}
		if err := RecordEpayAccountInvoiceFundingTx(tx, &paid, paid.InvoiceCheckoutFen, paid.EpayPollReceipt); err != nil {
			return err
		}
		return tx.Model(&paid).Updates(map[string]any{"epay_poll_receipt": "", "epay_next_check_at": 0}).Error
	})
}
