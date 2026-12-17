package model

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sort"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Counts distinguish an observed zero from a missing breakdown.
type ChannelUsageTotals struct {
	NetQuota       int64 `json:"net_quota"`
	InputTokens    int64 `json:"input_tokens"`
	OutputTokens   int64 `json:"output_tokens"`
	CacheRead      int64 `json:"cache_read"`
	CacheWrite     int64 `json:"cache_write"`
	ChargeEvents   int64 `json:"charge_events"`
	TokenEvents    int64 `json:"token_events"`
	ReadEvents     int64 `json:"read_events"`
	WriteEvents    int64 `json:"write_events"`
	CacheOnlyHours int64 `json:"cache_only_hours"`
}

func (t *ChannelUsageTotals) add(v ChannelUsageTotals) {
	t.NetQuota += v.NetQuota
	t.InputTokens += v.InputTokens
	t.OutputTokens += v.OutputTokens
	t.CacheRead += v.CacheRead
	t.CacheWrite += v.CacheWrite
	t.ChargeEvents += v.ChargeEvents
	t.TokenEvents += v.TokenEvents
	t.ReadEvents += v.ReadEvents
	t.WriteEvents += v.WriteEvents
	t.CacheOnlyHours += v.CacheOnlyHours
}

type ChannelMonthlyUsage struct {
	ChannelID          int    `json:"-" gorm:"primaryKey;autoIncrement:false"`
	Month              string `json:"month" gorm:"primaryKey;size:7"`
	ModelKey           string `json:"-" gorm:"primaryKey;size:64"`
	ModelName          string `json:"model_name" gorm:"type:text"`
	ChannelUsageTotals `gorm:"embedded"`
}

// The checkpoint and its contributions commit together in the main database,
// including when the source logs live on another server.
type ChannelUsageCheckpoint struct {
	ID        int `gorm:"primaryKey;autoIncrement:false"`
	NextAt    int64
	StartedAt int64
}

type usageBucket struct {
	channel      int
	month, model string
}

func usageKey(channel int, at int64, model string) usageBucket {
	return usageBucket{channel, time.Unix(at, 0).In(billexport.Timezone).Format("2006-01"), model}
}

func addChannelUsage(db *gorm.DB, key usageBucket, v ChannelUsageTotals) error {
	// A fixed, case-sensitive key also handles long provider model IDs on MySQL.
	row := ChannelMonthlyUsage{ChannelID: key.channel, Month: key.month, ModelKey: fmt.Sprintf("%x", sha256.Sum256([]byte(key.model))), ModelName: key.model, ChannelUsageTotals: v}
	updates := map[string]any{}
	for column, delta := range map[string]int64{
		"net_quota": v.NetQuota, "input_tokens": v.InputTokens, "output_tokens": v.OutputTokens,
		"cache_read": v.CacheRead, "cache_write": v.CacheWrite, "charge_events": v.ChargeEvents,
		"token_events": v.TokenEvents, "cache_only_hours": v.CacheOnlyHours,
		"read_events": v.ReadEvents, "write_events": v.WriteEvents,
	} {
		updates[column] = gorm.Expr("channel_monthly_usages."+column+" + ?", delta)
	}
	return db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "channel_id"}, {Name: "month"}, {Name: "model_key"}}, DoUpdates: clause.Assignments(updates)}).Create(&row).Error
}

type usageMetadata struct {
	TaskID        string         `json:"task_id"`
	ActualQuota   any            `json:"actual_quota"`
	GroupRatio    float64        `json:"group_ratio"`
	OriginalQuota *float64       `json:"original_quota"`
	IsTask        bool           `json:"is_task"`
	Facts         map[string]any `json:"usage_facts"`
	Admin         struct {
		Purchase   *PurchaseFacts `json:"purchase"`
		UnpricedAt int64          `json:"unpriced_at"`
	} `json:"admin_info"`
	InputTotal       int64  `json:"input_tokens_total"`
	Read             *int64 `json:"cache_tokens"`
	Write            *int64 `json:"cache_write_tokens"`
	Creation         *int64 `json:"cache_creation_tokens"`
	FiveMin          int64  `json:"cache_creation_tokens_5m"`
	OneHour          int64  `json:"cache_creation_tokens_1h"`
	TwelveHour       int64  `json:"cache_creation_tokens_12h"`
	Semantic         string `json:"usage_semantic"`
	Claude           bool   `json:"claude"`
	SubscriptionMode string `json:"subscription_billing_mode"`
	FundingSource    string `json:"billing_source"`
	SubscriptionID   int    `json:"subscription_id"`
}

func usageFromLog(l *Log, batch *financeBatch) (ChannelUsageTotals, bool) {
	var v ChannelUsageTotals
	if l.ChannelId <= 0 || (l.Type != LogTypeConsume && l.Type != LogTypeRefund) || (l.TokenId == 0 && l.TokenName == "模型测试" && l.Content == "模型测试") {
		return v, false
	}
	var m usageMetadata
	metadataOK := l.Other == "" || common.UnmarshalJsonStr(l.Other, &m) == nil
	isSubscription := m.FundingSource == "subscription" || m.SubscriptionID > 0
	if metadataOK && (!isSubscription || m.SubscriptionMode == SubscriptionBillingModeQuota || m.SubscriptionMode == SubscriptionBillingModeToken) {
		v.ChargeEvents = 1
		if m.SubscriptionMode != SubscriptionBillingModeToken {
			v.NetQuota = int64(l.Quota)
		}
	}
	if l.Type == LogTypeRefund {
		v.NetQuota = -v.NetQuota
		if batch != nil {
			batch.collect(l, v, m)
		}
		return v, true
	}
	if m.Read != nil {
		v.ReadEvents = 1
		v.CacheRead = max(0, *m.Read)
	}
	if m.Write != nil {
		v.CacheWrite = max(0, *m.Write)
	} else {
		v.CacheWrite = max(0, m.FiveMin+m.OneHour+m.TwelveHour)
		if m.Creation != nil {
			v.CacheWrite = max(v.CacheWrite, *m.Creation)
		}
	}
	if m.Write != nil || m.Creation != nil || v.CacheWrite > 0 {
		v.WriteEvents = 1
	}
	v.InputTokens = max(0, int64(l.PromptTokens))
	if m.InputTotal > 0 {
		v.InputTokens = m.InputTotal
	} else if m.Semantic == "anthropic" || (m.Semantic == "" && m.Claude) {
		v.InputTokens += v.CacheRead + v.CacheWrite
	}
	v.OutputTokens = max(0, int64(l.CompletionTokens))
	if v.InputTokens > 0 || v.OutputTokens > 0 || v.CacheRead > 0 || v.CacheWrite > 0 {
		v.TokenEvents = 1
	}
	if batch != nil {
		batch.collect(l, v, m)
	}
	return v, true
}

// Requests without a consumption log cannot be picked up by the archive.
func recordUnloggedChannelUsage(l *Log) {
	var batch financeBatch
	if v, ok := usageFromLog(l, &batch); ok {
		if err := DB.Transaction(func(tx *gorm.DB) error {
			if err := addChannelUsage(tx, usageKey(l.ChannelId, l.CreatedAt, l.ModelName), v); err != nil {
				return err
			}
			return batch.save(tx)
		}); err != nil {
			common.SysError(fmt.Sprintf("record unlogged monthly usage for channel %d: %v", l.ChannelId, err))
		}
	}
}

func channelUsageCheckpoint(ctx context.Context, now int64) (ChannelUsageCheckpoint, error) {
	var cp ChannelUsageCheckpoint
	result := DB.WithContext(ctx).Where("id = ?", 1).Limit(1).Find(&cp)
	if result.Error != nil || cp.ID != 0 {
		return cp, result.Error
	}
	start := now
	for _, q := range []*gorm.DB{LOG_DB.Model(&Log{}), DB.Model(&QuotaData{})} {
		var oldest []int64
		if err := q.WithContext(ctx).Where("created_at > 0 AND channel_id > 0").Order("created_at").Limit(1).Pluck("created_at", &oldest).Error; err != nil {
			return cp, err
		}
		if len(oldest) > 0 {
			start = min(start, oldest[0])
		}
	}
	cp = ChannelUsageCheckpoint{ID: 1, NextAt: start - start%3600, StartedAt: now}
	if err := DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&cp).Error; err != nil {
		return cp, err
	}
	err := DB.WithContext(ctx).First(&cp, 1).Error
	return cp, err
}

// An interval never crosses an hour boundary, so each historic dashboard row
// is eligible exactly once. Never add hourly totals on top of matching logs.
func archiveChannelUsageInterval(ctx context.Context, cp ChannelUsageCheckpoint, end int64) error {
	// A cleanup cutoff within a historic hour must preserve its whole fallback bucket.
	hourEnd := cp.NextAt - cp.NextAt%3600 + 3600
	end = min(end, hourEnd)
	if cp.NextAt%3600 == 0 && hourEnd <= cp.StartedAt-120 && end > cp.NextAt {
		end = hourEnd
	}
	if end <= cp.NextAt {
		return nil
	}
	totals := map[usageBucket]ChannelUsageTotals{}
	var batch financeBatch
	seenConsume := map[usageBucket]bool{}
	q := LOG_DB.WithContext(ctx).Model(&Log{}).Select(financeLogColumns).
		Where("channel_id > 0 AND created_at >= ? AND created_at < ? AND type IN ?", cp.NextAt, end, []int{LogTypeConsume, LogTypeRefund})
	if cp.ID == taskFinanceRepairID {
		batch.repairs = make(map[string]map[string]ChannelFinance)
		q = q.Where("type = ? AND (other LIKE ? OR other LIKE ?)", LogTypeConsume, `%"task_id"%`, `%"purchase"%`)
	}
	rows, err := q.Rows()
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var l Log
		if err := q.ScanRows(rows, &l); err != nil {
			return err
		}
		key := usageKey(l.ChannelId, l.CreatedAt, l.ModelName)
		if l.Type == LogTypeConsume {
			seenConsume[key] = true
		}
		if v, ok := usageFromLog(&l, &batch); ok && cp.ID == 1 {
			value := totals[key]
			value.add(v)
			totals[key] = value
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if cp.ID == 1 && cp.NextAt%3600 == 0 && end-cp.NextAt == 3600 && end <= cp.StartedAt {
		var cache []struct {
			ChannelID             int
			ModelName             string
			CacheRead, CacheWrite int64
		}
		err := DB.WithContext(ctx).Model(&QuotaData{}).Select("channel_id, model_name, SUM(cache_read_tokens) AS cache_read, SUM(cache_creation_tokens) AS cache_write").
			Where("created_at = ? AND channel_id > 0 AND token_id > 0", cp.NextAt).Group("channel_id, model_name").Scan(&cache).Error
		if err != nil {
			return err
		}
		for _, row := range cache {
			key := usageKey(row.ChannelID, cp.NextAt, row.ModelName)
			if !seenConsume[key] {
				v := totals[key]
				v.add(ChannelUsageTotals{CacheRead: row.CacheRead, CacheWrite: row.CacheWrite, CacheOnlyHours: 1})
				totals[key] = v
			}
		}
	}
	return DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		claim := tx.Model(&ChannelUsageCheckpoint{}).Where("id = ? AND next_at = ?", cp.ID, cp.NextAt).Update("next_at", end)
		if claim.Error != nil || claim.RowsAffected == 0 {
			return claim.Error
		}
		if err := batch.save(tx); err != nil {
			return err
		}
		for key, v := range totals {
			if err := addChannelUsage(tx, key, v); err != nil {
				return err
			}
		}
		return nil
	})
}

func archiveChannelUsageUntil(ctx context.Context, end int64) error {
	if err := backfillChannelFinance(ctx); err != nil {
		return err
	}
	for {
		cp, err := channelUsageCheckpoint(ctx, time.Now().Unix())
		if err != nil || cp.NextAt >= end {
			return err
		}
		if err := archiveChannelUsageInterval(ctx, cp, end); err != nil {
			return err
		}
	}
}

func RunChannelUsageArchive(ctx context.Context) {
	for ctx.Err() == nil {
		if err := archiveChannelUsageUntil(ctx, time.Now().Add(-2*time.Minute).Unix()); err != nil && ctx.Err() == nil {
			common.SysError("archive channel monthly usage: " + err.Error())
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}

type ChannelUsageMonth struct {
	Month string `json:"month"`
	ChannelUsageTotals
	Models []ChannelMonthlyUsage `json:"models"`
}

type ChannelUsageReport struct {
	Months        []ChannelUsageMonth `json:"months"`
	Through       int64               `json:"through"`
	TrackingSince int64               `json:"tracking_since"`
}

func GetChannelUsageReport(ctx context.Context, id int, end time.Time) (ChannelUsageReport, error) {
	report := ChannelUsageReport{}
	var channel Channel
	if err := DB.WithContext(ctx).Select("id").First(&channel, id).Error; err != nil {
		return report, err
	}
	cp, err := channelUsageCheckpoint(ctx, time.Now().Unix())
	if err != nil {
		return report, err
	}
	report.Through, report.TrackingSince = cp.NextAt, cp.StartedAt
	byMonth := map[string]int{}
	for i := 0; i < 6; i++ {
		month := end.AddDate(0, -i, 0).Format("2006-01")
		byMonth[month] = i
		report.Months = append(report.Months, ChannelUsageMonth{Month: month, Models: []ChannelMonthlyUsage{}})
	}
	var records []ChannelMonthlyUsage
	err = DB.WithContext(ctx).Where("channel_id = ? AND month >= ? AND month <= ?", id, report.Months[5].Month, report.Months[0].Month).Find(&records).Error
	for _, row := range records {
		month := &report.Months[byMonth[row.Month]]
		month.ChannelUsageTotals.add(row.ChannelUsageTotals)
		month.Models = append(month.Models, row)
	}
	for i := range report.Months {
		models := report.Months[i].Models
		sort.Slice(models, func(i, j int) bool {
			if models[i].NetQuota == models[j].NetQuota {
				return models[i].ModelName < models[j].ModelName
			}
			return models[i].NetQuota > models[j].NetQuota
		})
	}
	return report, err
}
