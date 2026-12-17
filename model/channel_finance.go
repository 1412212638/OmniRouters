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
	Bucket           string `gorm:"primaryKey;size:64"`
	ChannelID        int    `gorm:"index:idx_finance_channel_day"`
	Day              string `gorm:"size:10;index;index:idx_finance_channel_day"`
	ModelName        string `gorm:"type:text"`
	BillingGroup     string `gorm:"type:text"`
	UserID           int
	OrganizationID   int
	LegacyTaskID     string `gorm:"size:191"`
	LegacyGroupRatio float64
	PriceAt          int64
	PriceVersion     int64
	IssueCode        string `gorm:"size:32"`
	TaskRef          string `gorm:"size:191"`
	RequestRef       string `gorm:"size:64"`
	Adjustment       bool   `gorm:"default:false"`
	excludeSales     bool
	FinanceAmounts   `gorm:"embedded"`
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
	BaseFraction   int64 `gorm:"default:0"`
	CreditMicros   int64 `gorm:"default:0"`
	SecondMicros   int64 `gorm:"default:0"`
	CreditEvents   int64 `gorm:"default:0"`
	SecondEvents   int64 `gorm:"default:0"`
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
	v.BaseFraction += b.BaseFraction
	v.CreditMicros += b.CreditMicros
	v.SecondMicros += b.SecondMicros
	v.CreditEvents += b.CreditEvents
	v.SecondEvents += b.SecondEvents
}

func newFinanceRow(l *Log) ChannelFinance {
	day := time.Unix(l.CreatedAt, 0).In(billexport.Timezone).Format("2006-01-02")
	key := fmt.Sprintf("%d/%s/%d/%d/%q/%q", l.ChannelId, day, l.UserId, l.OrganizationId, l.Group, l.ModelName)
	return ChannelFinance{Bucket: fmt.Sprintf("%x", sha256.Sum256([]byte(key))), ChannelID: l.ChannelId, Day: day, ModelName: l.ModelName, BillingGroup: l.Group, UserID: l.UserId, OrganizationID: l.OrganizationId}
}

func (row *ChannelFinance) basisColumns() map[string]any {
	return map[string]any{
		"legacy_base": row.LegacyBase, "legacy_requests": row.LegacyRequests, "legacy_unknown": row.LegacyUnknown,
		"legacy_input": row.LegacyInput, "legacy_output": row.LegacyOutput, "legacy_read": row.LegacyRead, "legacy_write": row.LegacyWrite, "legacy_no_tokens": row.LegacyNoTokens,
		"base_fraction": row.BaseFraction, "credit_micros": row.CreditMicros, "second_micros": row.SecondMicros,
		"credit_events": row.CreditEvents, "second_events": row.SecondEvents,
	}
}

func (row *ChannelFinance) save(tx *gorm.DB) error {
	updates := row.basisColumns()
	updates["sales"], updates["cost"], updates["missing"], updates["pending"] = row.Sales, row.Cost, row.Missing, row.Pending
	updates["historical"], updates["events"], updates["net_quota"] = row.Historical, row.Events, row.NetQuota
	for column, value := range updates {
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
	// During upgrade keep corrections together with the original daily bucket.
	repairs      map[string]map[string]ChannelFinance
	settledTasks []ChannelFinance
}

func (b *financeBatch) moveCost(daily, detail ChannelFinance) {
	b.add(daily)
	if b.repairs[daily.Bucket] == nil {
		b.repairs[daily.Bucket] = make(map[string]ChannelFinance)
	}
	group := b.repairs[daily.Bucket]
	detail.add(group[detail.Bucket].FinanceAmounts)
	group[detail.Bucket] = detail
}

// Keep the quantities needed for explicit historical corrections. A missing
// measurement must remain distinct from a supplier reporting zero units.
func (row *ChannelFinance) retainBasis(p PurchaseFacts, usage ChannelUsageTotals, facts map[string]any) {
	row.LegacyRequests = 1
	row.LegacyInput = max(0, usage.InputTokens-usage.CacheRead-usage.CacheWrite)
	row.LegacyOutput = usage.OutputTokens
	row.LegacyRead = usage.CacheRead
	row.LegacyWrite = usage.CacheWrite
	if usage.TokenEvents == 0 {
		row.LegacyNoTokens = 1
	}
	row.LegacyUnknown = 1
	if p.BaseQuota != nil && *p.BaseQuota >= 0 && *p.BaseQuota <= common.MaxQuota {
		if base, err := common.QuotaRoundStrict(*p.BaseQuota); err == nil {
			row.LegacyBase = int64(base)
			row.LegacyUnknown = 0
			if p.Snapshot != nil {
				row.BaseFraction = decimal.NewFromFloat(*p.BaseQuota).Sub(decimal.NewFromInt(row.LegacyBase)).Shift(6).Round(0).IntPart()
			}
		}
	}
	if len(facts) == 0 {
		return
	}
	if quantity, ok := purchaseQuantity("credits", facts); ok {
		row.CreditMicros, row.CreditEvents = quantity.Shift(6).Round(0).IntPart(), 1
	}
	if quantity, ok := purchaseQuantity("second", facts); ok {
		row.SecondMicros, row.SecondEvents = quantity.Shift(6).Round(0).IntPart(), 1
	}
}

func (row *ChannelFinance) pricePurchase(p PurchaseFacts, usage ChannelUsageTotals, facts map[string]any, at int64, task bool) {
	if p.Snapshot != nil {
		row.charge(p, usage, facts)
		if p.Unknown || row.Missing > 0 {
			return
		}
		row.PriceVersion = max(1, p.Snapshot.Version)
		if p.Snapshot.SelectedAt > 0 {
			at = p.Snapshot.SelectedAt
		}
		if !task {
			// One bucket per selection day and price period, even for streams
			// that finish the day after selection. Backfills start at midnight.
			at = purchasePeriodStart(at, p.Snapshot.EffectiveAt)
		}
		row.PriceAt = at
	}
	row.retainBasis(p, usage, facts)
}

// Keep requests with different available measurements separate. A later
// switch of purchase unit can then exclude just the unmatched revenue.
func (row *ChannelFinance) splitBasis() {
	if row.TaskRef != "" || row.LegacyTaskID != "" || row.Pending != 0 {
		return
	}
	if row.LegacyRequests == 0 && row.Missing == 0 {
		return
	}
	key := fmt.Sprintf("%s/%d/%d/%s/%d/%d/%d/%d", row.Bucket, row.PriceAt, row.PriceVersion,
		row.IssueCode, row.LegacyUnknown, row.LegacyNoTokens, row.CreditEvents, row.SecondEvents)
	row.Bucket = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
}

func purchaseIssue(p PurchaseFacts) string {
	if p.Unknown || p.Snapshot == nil {
		return "unverified_usage"
	}
	return "missing_" + p.Snapshot.Rule.Unit
}

func (b *financeBatch) collect(l *Log, usage ChannelUsageTotals, m usageMetadata) {
	legacyTask := m.Admin.Purchase == nil && m.TaskID != "" && len(m.TaskID) <= 191 &&
		l.Type == LogTypeConsume && usage.ChargeEvents == 1 && m.SubscriptionMode != SubscriptionBillingModeToken
	repair := b.repairs != nil
	p := m.Admin.Purchase
	oldSnapshot := p != nil && p.Snapshot != nil && p.Snapshot.Version == 0 && !p.RevenueOnly
	if repair && !oldSnapshot && (!legacyTask || (!m.IsTask && m.ActualQuota == nil)) {
		return
	}
	row := newFinanceRow(l)
	if len(l.RequestId) <= 64 {
		row.RequestRef = l.RequestId
	}
	if repair && oldSnapshot && p.Pending {
		if m.TaskID != "" && len(m.TaskID) <= 191 {
			row.Bucket = taskPurchaseKey(m.TaskID)
			row.LegacyTaskID, row.LegacyGroupRatio, row.PriceAt = m.TaskID, m.GroupRatio, l.CreatedAt
			b.settledTasks = append(b.settledTasks, row)
		}
		return
	}
	if legacyTask && m.IsTask {
		daily := row
		row.Bucket = taskPurchaseKey(m.TaskID)
		row.LegacyTaskID = m.TaskID
		row.LegacyGroupRatio = m.GroupRatio
		row.PriceAt = l.CreatedAt
		if repair {
			daily.Missing = -1
			b.moveCost(daily, row)
			return
		}
	}
	row.Events = usage.ChargeEvents
	row.NetQuota = usage.NetQuota
	sales, err := common.WalletQuotaFromDecimalStrict(settlementAmount(usage.NetQuota).Shift(8))
	if err != nil || usage.ChargeEvents == 0 || m.SubscriptionMode == SubscriptionBillingModeToken {
		row.Missing++
		row.IssueCode = "sales_basis"
	}
	row.Sales = int64(sales)
	switch {
	case p != nil && p.RevenueOnly:
	case p != nil && p.Pending:
		if m.TaskID != "" {
			row.Bucket = taskPurchaseKey(m.TaskID)
			if len(m.TaskID) <= 191 {
				row.TaskRef = m.TaskID
			}
		}
		row.Pending++
	case l.Type == LogTypeRefund:
		// A customer refund alone is not evidence of a supplier credit.
	case row.LegacyTaskID != "":
		// Resolve the final task quota when reporting, including late settlements.
	case legacyTask && m.ActualQuota != nil && !repair:
		// Additional customer charges are already included in the final quota.
	case m.IsTask:
		row.Missing++
		row.IssueCode = "task_unavailable"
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
		row.PriceAt = m.Admin.UnpricedAt
		row.pricePurchase(*p, usage, m.Facts, l.CreatedAt, false)
		if row.Missing > 0 && row.IssueCode == "" {
			row.IssueCode = purchaseIssue(*p)
		}
	}
	if !repair && m.TaskID != "" && len(m.TaskID) <= 191 && (l.Type == LogTypeRefund || (p != nil && p.RevenueOnly) || (legacyTask && !m.IsTask && m.ActualQuota != nil)) {
		row.TaskRef = m.TaskID
		row.Adjustment = true
		row.Bucket = fmt.Sprintf("%x", sha256.Sum256([]byte(row.Bucket+"/adjustment/"+row.TaskRef)))
	}
	if !repair || oldSnapshot {
		// Multiple validation failures on one posting still represent one issue.
		if row.Missing > 0 {
			row.Missing = 1
		}
		row.splitBasis()
	}
	if repair && oldSnapshot {
		if row.PriceVersion > 0 {
			daily := newFinanceRow(l)
			daily.Cost, daily.Historical = -row.Cost, -row.Historical
			row.Sales, row.Events, row.NetQuota = 0, 0, 0
			b.moveCost(daily, row)
		}
		return
	}
	if repair {
		// Undo only the old purchase estimate for a positive task adjustment.
		row.FinanceAmounts = FinanceAmounts{
			LegacyRequests: -row.LegacyRequests, LegacyUnknown: -row.LegacyUnknown,
			LegacyNoTokens: -row.LegacyNoTokens, LegacyBase: -row.LegacyBase,
			LegacyInput: -row.LegacyInput, LegacyOutput: -row.LegacyOutput,
			LegacyRead: -row.LegacyRead, LegacyWrite: -row.LegacyWrite,
		}
	}
	b.add(row)
}

func (b *financeBatch) add(row ChannelFinance) {
	if b.rows == nil {
		b.rows = make(map[string]ChannelFinance)
	}
	row.add(b.rows[row.Bucket].FinanceAmounts)
	b.rows[row.Bucket] = row
}

func (b *financeBatch) save(tx *gorm.DB) error {
	// Retain the booked amount until an explicit correction covers this task.
	// Only settled rows from before the upgrade lack a price version.
	for _, task := range b.settledTasks {
		err := tx.Model(&ChannelFinance{}).
			Where("bucket = ? AND channel_id = ? AND user_id = ? AND organization_id = ?", task.Bucket, task.ChannelID, task.UserID, task.OrganizationID).
			Where("pending = 0 AND missing = 0 AND (price_version IS NULL OR price_version = 0)").
			Updates(map[string]any{"price_at": task.PriceAt, "price_version": 1, "legacy_task_id": task.LegacyTaskID, "legacy_group_ratio": task.LegacyGroupRatio}).Error
		if err != nil {
			return err
		}
	}
	for _, row := range b.rows {
		if b.repairs != nil {
			var original ChannelFinance
			if err := tx.Where("bucket = ?", row.Bucket).Limit(1).Find(&original).Error; err != nil {
				return err
			}
			if original.Bucket == "" || original.Cost < -row.Cost || original.Historical < -row.Historical ||
				original.Missing < -row.Missing || original.LegacyRequests < -row.LegacyRequests ||
				original.LegacyBase < -row.LegacyBase || original.LegacyUnknown < -row.LegacyUnknown ||
				original.LegacyNoTokens < -row.LegacyNoTokens || original.LegacyInput < -row.LegacyInput ||
				original.LegacyOutput < -row.LegacyOutput || original.LegacyRead < -row.LegacyRead ||
				original.LegacyWrite < -row.LegacyWrite {
				continue
			}
			for _, detail := range b.repairs[row.Bucket] {
				if err := detail.save(tx); err != nil {
					return err
				}
			}
		}
		if err := row.save(tx); err != nil {
			return err
		}
	}
	return nil
}

// Read only settlement fields. Task payloads and credentials are not needed.
func resolveLegacyTasks(tx *gorm.DB, rows []ChannelFinance, configs map[int]ChannelCostConfig) error {
	var ids []string
	for i := range rows {
		row := &rows[i]
		if row.PriceVersion > 0 && row.LegacyTaskID != "" && configs[row.ChannelID].versionAt(row.PriceAt).ordinal <= row.PriceVersion {
			// Already settled. No price correction needs the original task.
			row.LegacyTaskID = ""
		}
		if row.LegacyTaskID != "" {
			ids = append(ids, row.LegacyTaskID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	type settlement struct {
		TaskID                            string
		UserID, OrganizationID, ChannelID int
		Status                            TaskStatus
		SubmitTime                        int64
		Quota                             int
	}
	tasks := make(map[string]settlement, len(ids))
	for start := 0; start < len(ids); start += 400 {
		var batch []settlement
		if err := tx.Model(&Task{}).Select("task_id", "user_id", "organization_id", "channel_id", "status", "quota", "submit_time").
			Where("task_id IN ?", ids[start:min(start+400, len(ids))]).Find(&batch).Error; err != nil {
			return err
		}
		for _, task := range batch {
			tasks[task.TaskID] = task
		}
	}
	for i := range rows {
		row := &rows[i]
		if row.LegacyTaskID == "" {
			continue
		}
		task, ok := tasks[row.LegacyTaskID]
		if !ok || task.UserID != row.UserID || task.ChannelID != row.ChannelID || task.OrganizationID != row.OrganizationID {
			row.Missing++
			row.IssueCode = "task_unavailable"
			continue
		}
		switch task.Status {
		case TaskStatusSuccess:
			if task.SubmitTime > 0 {
				row.PriceAt = task.SubmitTime
			}
			row.LegacyRequests = 1
			row.LegacyNoTokens = 1
			if row.LegacyGroupRatio <= 0 || task.Quota <= 0 {
				row.LegacyUnknown = 1
				continue
			}
			base, err := common.QuotaRoundStrict(float64(task.Quota) / row.LegacyGroupRatio)
			if err != nil {
				row.LegacyUnknown = 1
				continue
			}
			row.LegacyBase = int64(base)
		case TaskStatusFailure:
			// Failed generations carry no estimated purchase cost.
		default:
			row.Pending++
		}
	}
	return nil
}

func (row *ChannelFinance) estimate(config ChannelCostConfig) {
	if row.LegacyRequests == 0 {
		return
	}
	if row.IssueCode == "sales_basis" && row.Missing > 0 {
		return
	}
	at := row.PriceAt
	if at == 0 {
		day, err := time.ParseInLocation("2006-01-02", row.Day, billexport.Timezone)
		if err != nil {
			row.Missing += row.LegacyRequests
			row.IssueCode = "archive_gap"
			return
		}
		at = day.Unix()
	}
	version := config.versionAt(at)
	if row.PriceVersion > 0 {
		if version.ordinal <= row.PriceVersion {
			return
		}
		row.Cost, row.Historical = 0, 0
	}
	snap := version.snapshot(row.ModelName)
	if snap == nil {
		row.Missing += row.LegacyRequests
		row.IssueCode = "unpriced"
		return
	}
	price := decimal.NewFromFloat(*snap.Rule.Price)
	var amount decimal.Decimal
	before := row.Missing
	switch snap.Rule.Unit {
	case "ratio":
		row.Missing += row.LegacyUnknown
		base := decimal.NewFromInt(row.LegacyBase).Add(decimal.NewFromInt(row.BaseFraction).Shift(-6))
		amount = base.Div(decimal.NewFromFloat(snap.PerUnit)).Mul(decimal.NewFromFloat(snap.Rate)).Mul(price)
	case "credits":
		row.Missing += row.LegacyRequests - row.CreditEvents
		amount = price.Mul(decimal.NewFromInt(row.CreditMicros).Shift(-6))
	case "second":
		row.Missing += row.LegacyRequests - row.SecondEvents
		amount = price.Mul(decimal.NewFromInt(row.SecondMicros).Shift(-6))
	case "request":
		amount = price.Mul(decimal.NewFromInt(row.LegacyRequests))
	case "tokens":
		row.Missing += row.LegacyNoTokens
		amount, _ = (PurchaseFacts{Snapshot: snap}).amount(ChannelUsageTotals{InputTokens: row.LegacyInput + row.LegacyRead + row.LegacyWrite, CacheRead: row.LegacyRead, CacheWrite: row.LegacyWrite, OutputTokens: row.LegacyOutput, TokenEvents: 1}, nil)
	default:
		row.Missing += row.LegacyRequests
		row.IssueCode = "unverified_usage"
		return
	}
	if row.Missing > before {
		row.IssueCode = "missing_" + snap.Rule.Unit
	}
	scaled, err := common.WalletQuotaFromDecimalStrict(amount.Shift(8))
	if err != nil {
		row.Missing = before + row.LegacyRequests
		row.IssueCode = "invalid_cost"
		return
	}
	row.Cost += int64(scaled)
	row.Historical += row.LegacyRequests
}

// A previously archived task has revenue in its daily bucket. Replay only its
// cost classification, bounded by the older of the two unfinished archives.
const taskFinanceRepairID = 3

func repairTaskFinance(ctx context.Context, history ChannelUsageCheckpoint) error {
	db := DB.WithContext(ctx)
	var cp ChannelUsageCheckpoint
	if err := db.Where("id = ?", taskFinanceRepairID).Limit(1).Find(&cp).Error; err != nil {
		return err
	}
	if cp.ID == 0 {
		cp.ID = taskFinanceRepairID
		if history.ID != 0 {
			live, err := channelUsageCheckpoint(ctx, time.Now().Unix())
			if err != nil {
				return err
			}
			cp.StartedAt = live.NextAt
			if history.NextAt < history.StartedAt {
				cp.StartedAt = history.NextAt
			}
			cp.NextAt = cp.StartedAt
			var oldest []int64
			err = LOG_DB.WithContext(ctx).Model(&Log{}).
				Where("channel_id > 0 AND type = ? AND created_at > 0 AND created_at < ? AND (other LIKE ? OR other LIKE ?)", LogTypeConsume, cp.StartedAt, `%"task_id"%`, `%"purchase"%`).
				Order("created_at").Limit(1).Pluck("created_at", &oldest).Error
			if err != nil {
				return err
			}
			if len(oldest) > 0 {
				cp.NextAt = oldest[0]
			}
		}
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&cp).Error; err != nil {
			return err
		}
		if err := db.First(&cp, taskFinanceRepairID).Error; err != nil {
			return err
		}
	}
	return runFinanceBackfill(ctx, cp)
}

// Checkpoint 2 only covers the retained logs predating rollout. Freeze its
// upper bound before advancing checkpoint 1, including during log cleanup.
func backfillChannelFinance(ctx context.Context) error {
	db := DB.WithContext(ctx)
	var cp ChannelUsageCheckpoint
	if err := db.Where("id = ?", 2).Limit(1).Find(&cp).Error; err != nil {
		return err
	}
	if err := repairTaskFinance(ctx, cp); err != nil {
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
	return runFinanceBackfill(ctx, cp)
}

func runFinanceBackfill(ctx context.Context, cp ChannelUsageCheckpoint) error {
	for cp.NextAt < cp.StartedAt {
		if err := archiveChannelUsageInterval(ctx, cp, cp.StartedAt); err != nil {
			return err
		}
		if err := DB.WithContext(ctx).First(&cp, cp.ID).Error; err != nil {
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
	if len(task.TaskID) <= 191 {
		row.TaskRef = task.TaskID
	}
	row.Pending = -1
	if task.Status == TaskStatusSuccess {
		if pending, _ := facts["reconciliation_pending"].(bool); pending {
			row.Missing++
			row.IssueCode = "unverified_usage"
		} else {
			row.pricePurchase(PurchaseFacts{Snapshot: bc.Purchase, BaseQuota: base}, usage, facts, task.SubmitTime, true)
			if row.Missing > 0 {
				row.IssueCode = purchaseIssue(PurchaseFacts{Snapshot: bc.Purchase})
			}
		}
	}
	// Terminal data can arrive before the delayed log archive. -1 waits for
	// that submission, +1 waits for final usage and 0 is already settled.
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
		updates := row.basisColumns()
		updates["pending"], updates["cost"], updates["missing"] = 0, row.Cost, gorm.Expr("missing + ?", row.Missing)
		updates["price_at"], updates["price_version"] = row.PriceAt, row.PriceVersion
		updates["issue_code"], updates["task_ref"] = row.IssueCode, row.TaskRef
		return tx.Model(&ChannelFinance{}).Where("bucket = ? AND pending = 1", row.Bucket).Updates(updates).Error
	})
}
