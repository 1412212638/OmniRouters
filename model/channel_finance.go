package model

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Keep eight decimal places in settlement currency. No customer quota is
// adjusted by this ledger. A hash preserves case on case-insensitive databases.
type ChannelFinance struct {
	Bucket         string `gorm:"primaryKey;size:64"`
	ChannelID      int    `gorm:"index:idx_finance_channel_day"`
	Day            string `gorm:"size:10;index;index:idx_finance_channel_day"`
	ModelName      string `gorm:"type:text"`
	BillingGroup   string `gorm:"type:text"`
	UserID         int
	OrganizationID int
	FinanceAmounts `gorm:"embedded"`
}

type FinanceAmounts struct {
	Sales          int64
	Cost           int64
	Missing        int64
	Pending        int64
	Historical     int64
	Events         int64
	NetQuota       int64
	LegacyBase     int64
	LegacyRequests int64
	LegacyUnknown  int64
	LegacyInput    int64
	LegacyOutput   int64
	LegacyRead     int64
	LegacyWrite    int64
	LegacyNoTokens int64
}

func (v *FinanceAmounts) add(b FinanceAmounts) {
	v.Sales += b.Sales
	v.Cost += b.Cost
	v.Missing += b.Missing
	v.Pending += b.Pending
	v.Historical += b.Historical
	v.Events += b.Events
	v.NetQuota += b.NetQuota
	v.LegacyBase += b.LegacyBase
	v.LegacyRequests += b.LegacyRequests
	v.LegacyUnknown += b.LegacyUnknown
	v.LegacyInput += b.LegacyInput
	v.LegacyOutput += b.LegacyOutput
	v.LegacyRead += b.LegacyRead
	v.LegacyWrite += b.LegacyWrite
	v.LegacyNoTokens += b.LegacyNoTokens
}

func newFinanceRow(l *Log) ChannelFinance {
	day := time.Unix(l.CreatedAt, 0).In(billexport.Timezone).Format("2006-01-02")
	key := fmt.Sprintf("%d/%s/%d/%d/%q/%q", l.ChannelId, day, l.UserId, l.OrganizationId, l.Group, l.ModelName)
	return ChannelFinance{Bucket: fmt.Sprintf("%x", sha256.Sum256([]byte(key))), ChannelID: l.ChannelId, Day: day, ModelName: l.ModelName, BillingGroup: l.Group, UserID: l.UserId, OrganizationID: l.OrganizationId}
}

func (row *ChannelFinance) save(tx *gorm.DB) error {
	updates := map[string]any{}
	for column, value := range map[string]int64{
		"sales": row.Sales, "cost": row.Cost, "missing": row.Missing, "pending": row.Pending,
		"historical": row.Historical, "events": row.Events, "net_quota": row.NetQuota,
		"legacy_base": row.LegacyBase, "legacy_requests": row.LegacyRequests, "legacy_unknown": row.LegacyUnknown,
		"legacy_input": row.LegacyInput, "legacy_output": row.LegacyOutput, "legacy_read": row.LegacyRead, "legacy_write": row.LegacyWrite, "legacy_no_tokens": row.LegacyNoTokens,
	} {
		updates[column] = gorm.Expr("channel_finances."+column+" + ?", value)
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "bucket"}}, DoUpdates: clause.Assignments(updates)}).Create(row).Error
}

func settlementAmount(quota int64) decimal.Decimal {
	rate := operation_setting.GetUsdToCurrencyRate(operation_setting.USDExchangeRate)
	return decimal.NewFromInt(quota).Mul(decimal.NewFromFloat(rate)).Div(decimal.NewFromFloat(common.QuotaPerUnit))
}

func (v *FinanceAmounts) charge(p PurchaseFacts, usage ChannelUsageTotals, facts map[string]any) {
	amount, ok := p.amount(usage, facts)
	if !ok || amount.IsNegative() {
		v.Missing++
		return
	}
	// Bound erroneous supplier reports before storing or aggregating them.
	if _, err := common.QuotaFromDecimalStrict(amount.Mul(decimal.NewFromFloat(common.QuotaPerUnit))); err != nil {
		v.Missing++
		return
	}
	scaled, err := common.WalletQuotaFromDecimalStrict(amount.Shift(8))
	if err != nil {
		v.Missing++
		return
	}
	v.Cost = int64(scaled)
}

type financeBatch struct {
	rows map[string]ChannelFinance
}

func (b *financeBatch) collect(l *Log, usage ChannelUsageTotals, m usageMetadata) {
	row := newFinanceRow(l)
	row.Events = usage.ChargeEvents
	row.NetQuota = usage.NetQuota
	sales, err := common.WalletQuotaFromDecimalStrict(settlementAmount(usage.NetQuota).Shift(8))
	if err != nil || usage.ChargeEvents == 0 || m.SubscriptionMode == SubscriptionBillingModeToken {
		row.Missing++
	}
	row.Sales = int64(sales)
	p := m.Admin.Purchase
	switch {
	case p != nil && p.RevenueOnly:
	case p != nil && p.Pending:
		if m.TaskID != "" {
			row.Bucket = taskPurchaseKey(m.TaskID)
		}
		row.Pending++
	case l.Type == LogTypeRefund:
		// A customer refund alone is not evidence of a supplier credit.
	case m.IsTask:
		row.Missing++
	default:
		if p == nil {
			p = &PurchaseFacts{}
		}
		if p.BaseQuota == nil {
			p.BaseQuota = m.OriginalQuota
			if p.BaseQuota == nil && m.GroupRatio > 0 && m.SubscriptionMode != SubscriptionBillingModeToken && l.Quota > 0 {
				base := float64(l.Quota) / m.GroupRatio
				p.BaseQuota = &base
				if p.Snapshot != nil && p.Snapshot.Rule.Unit == "ratio" {
					row.Historical++
				}
			}
		}
		if p.Snapshot != nil {
			row.charge(*p, usage, m.Facts)
		} else {
			row.LegacyRequests = 1
			row.LegacyInput = max(0, usage.InputTokens-usage.CacheRead-usage.CacheWrite)
			row.LegacyOutput = usage.OutputTokens
			row.LegacyRead = usage.CacheRead
			row.LegacyWrite = usage.CacheWrite
			if usage.TokenEvents == 0 {
				row.LegacyNoTokens = 1
			}
			if p.BaseQuota == nil || *p.BaseQuota < 0 || *p.BaseQuota > common.MaxQuota {
				row.LegacyUnknown = 1
			} else {
				base, err := common.QuotaRoundStrict(*p.BaseQuota)
				if err != nil {
					row.LegacyUnknown = 1
				} else {
					row.LegacyBase = int64(base)
				}
			}
		}
	}
	if b.rows == nil {
		b.rows = make(map[string]ChannelFinance)
	}
	row.add(b.rows[row.Bucket].FinanceAmounts)
	b.rows[row.Bucket] = row
}

func (b *financeBatch) save(tx *gorm.DB) error {
	for _, row := range b.rows {
		if err := row.save(tx); err != nil {
			return err
		}
	}
	return nil
}

func (row *ChannelFinance) estimate(config ChannelCostConfig) {
	if row.LegacyRequests == 0 {
		return
	}
	snap := config.resolve(row.ModelName)
	if snap == nil {
		row.Missing += row.LegacyRequests
		return
	}
	price := decimal.NewFromFloat(*snap.Rule.Price)
	var amount decimal.Decimal
	switch snap.Rule.Unit {
	case "ratio":
		row.Missing += row.LegacyUnknown
		amount = decimal.NewFromInt(row.LegacyBase).Div(decimal.NewFromFloat(snap.PerUnit)).Mul(decimal.NewFromFloat(snap.Rate)).Mul(price)
	case "request":
		amount = price.Mul(decimal.NewFromInt(row.LegacyRequests))
	case "tokens":
		row.Missing += row.LegacyNoTokens
		amount, _ = (PurchaseFacts{Snapshot: snap}).amount(ChannelUsageTotals{InputTokens: row.LegacyInput + row.LegacyRead + row.LegacyWrite, CacheRead: row.LegacyRead, CacheWrite: row.LegacyWrite, OutputTokens: row.LegacyOutput, TokenEvents: 1}, nil)
	default:
		row.Missing += row.LegacyRequests
		return
	}
	scaled, err := common.WalletQuotaFromDecimalStrict(amount.Shift(8))
	if err != nil {
		row.Missing += row.LegacyRequests
		return
	}
	row.Cost += int64(scaled)
	row.Historical += row.LegacyRequests
}

// Checkpoint 2 only covers the retained logs predating rollout. Freeze its
// upper bound before advancing checkpoint 1, including during log cleanup.
func backfillChannelFinance(ctx context.Context) error {
	db := DB.WithContext(ctx)
	var cp ChannelUsageCheckpoint
	if err := db.Where("id = ?", 2).Limit(1).Find(&cp).Error; err != nil {
		return err
	}
	if cp.ID == 0 {
		live, err := channelUsageCheckpoint(ctx, time.Now().Unix())
		if err != nil {
			return err
		}
		cp = ChannelUsageCheckpoint{ID: 2, NextAt: live.NextAt, StartedAt: live.NextAt}
		var earliest []int64
		if err := LOG_DB.WithContext(ctx).Model(&Log{}).Where("channel_id > 0 AND created_at > 0 AND created_at < ?", live.NextAt).Order("created_at").Limit(1).Pluck("created_at", &earliest).Error; err != nil {
			return err
		}
		if len(earliest) > 0 {
			cp.NextAt = earliest[0]
		}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&cp).Error; err != nil {
			return err
		}
		if err := db.First(&cp, 2).Error; err != nil {
			return err
		}
	}
	for cp.NextAt < cp.StartedAt {
		if err := archiveChannelUsageInterval(ctx, cp, cp.StartedAt); err != nil {
			return err
		}
		if err := db.First(&cp, 2).Error; err != nil {
			return err
		}
	}
	return nil
}

func taskPurchaseKey(id string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("task/"+id)))
}

// The submission log owns revenue. One idempotent terminal entry resolves its
// outstanding cost even when actual and reserved customer charges are equal.
func RecordTaskPurchase(task *Task, base *float64, facts map[string]any, usage ChannelUsageTotals) error {
	bc := task.PrivateData.BillingContext
	if bc == nil || bc.Purchase == nil || task.TaskID == "" {
		return nil
	}
	row := newFinanceRow(&Log{CreatedAt: task.SubmitTime, ChannelId: task.ChannelId, UserId: task.UserId, OrganizationId: task.PrivateData.OrganizationId, Group: task.Group, ModelName: bc.OriginModelName})
	row.Bucket = taskPurchaseKey(task.TaskID)
	row.Pending = -1
	if task.Status == TaskStatusSuccess {
		if pending, _ := facts["reconciliation_pending"].(bool); pending {
			row.Missing++
		} else {
			row.charge(PurchaseFacts{Snapshot: bc.Purchase, BaseQuota: base}, usage, facts)
		}
	}
	// Terminal data can arrive before the delayed log archive. -1 waits for
	// that submission, +1 waits for final usage and 0 is already settled.
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
		return tx.Model(&ChannelFinance{}).Where("bucket = ? AND pending = 1", row.Bucket).Updates(map[string]any{
			"pending": 0, "cost": row.Cost, "missing": gorm.Expr("missing + ?", row.Missing),
		}).Error
	})
}
