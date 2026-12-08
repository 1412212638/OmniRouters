package model

import (
	"context"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

const PancakeCheckoutLifetimeSeconds = 45 * 60

func pancakeTopUps(ctx context.Context) *gorm.DB {
	return DB.WithContext(ctx).Model(&TopUp{}).Where(
		"(payment_provider = ? OR ((payment_provider = '' OR payment_provider IS NULL) AND payment_method = ?))",
		PaymentProviderWaffoPancake, PaymentMethodWaffoPancake)
}

func DuePancakeTopUps(ctx context.Context, now int64, limit int) ([]TopUp, error) {
	due := func() *gorm.DB {
		return pancakeTopUps(ctx).Where("status = ? AND pancake_next_check_at <= ? AND create_time <= ?", common.TopUpStatusPending, now, now-120)
	}
	if limit == 1 {
		var first []TopUp
		err := due().Limit(1).Find(&first).Error
		return first, err
	}
	// Reserve capacity for previously checked orders while importing old rows.
	var retries, rest []TopUp
	if err := due().Where("pancake_next_check_at > 0").Order("pancake_next_check_at, id").Limit(limit / 2).Find(&retries).Error; err != nil {
		return nil, err
	}
	err := due().Where("pancake_next_check_at = 0").Order("id").Limit(limit - len(retries)).Find(&rest).Error
	return append(retries, rest...), err
}

func SchedulePancakeCheck(ctx context.Context, order *TopUp, next int64) (bool, error) {
	result := pancakeTopUps(ctx).Where("id = ? AND status = ? AND pancake_next_check_at = ?", order.Id, common.TopUpStatusPending, order.PancakeNextCheckAt).
		UpdateColumn("pancake_next_check_at", next)
	return result.RowsAffected == 1, result.Error
}

func SavePancakeSession(id int, session string, expiresAt int64) error {
	return DB.Model(&TopUp{}).Where("id = ?", id).Updates(map[string]any{
		"pancake_session_id": session, "pancake_expires_at": expiresAt,
	}).Error
}

func expirePancakeTopUp(query *gorm.DB) (bool, error) {
	result := query.Where("status = ?", common.TopUpStatusPending).Updates(map[string]any{
		"status": common.TopUpStatusExpired, "pancake_verified_expiry": true,
	})
	return result.RowsAffected == 1, result.Error
}

func ExpirePancakeOrder(ctx context.Context, id int) (bool, error) {
	return expirePancakeTopUp(pancakeTopUps(ctx).Where("id = ?", id))
}

func ExpirePancakeSession(ctx context.Context, store, session string) error {
	_, err := expirePancakeTopUp(pancakeTopUps(ctx).Where("pancake_store_id = ? AND pancake_session_id = ?", store, session))
	return err
}
