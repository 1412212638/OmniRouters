package model

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestChannelMonthlyUsageArchive(t *testing.T) {
	oldDB, oldLog, enabled := DB, LOG_DB, common.LogConsumeEnabled
	t.Cleanup(func() { DB, LOG_DB, common.LogConsumeEnabled = oldDB, oldLog, enabled })
	open := func(name string) *gorm.DB {
		db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), name)))
		require.NoError(t, err)
		sql, err := db.DB()
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, sql.Close()) })
		return db
	}
	DB, LOG_DB = open("main"), open("logs")
	require.NoError(t, DB.AutoMigrate(&Channel{}, &QuotaData{}, &ChannelMonthlyUsage{}, &ChannelUsageCheckpoint{}, &ChannelFinance{}, &ChannelStatement{}))
	require.NoError(t, LOG_DB.AutoMigrate(&Log{}))
	require.NoError(t, DB.Create(&Channel{Id: 1, Key: "test", UsedQuota: 99}).Error)
	dec := time.Date(2025, 12, 1, 0, 0, 0, 0, billexport.Timezone)
	at := dec.Unix()
	require.NoError(t, LOG_DB.Create(&[]Log{
		{ChannelId: 1, ModelName: "text", Type: LogTypeConsume, CreatedAt: at - 1, Quota: 150, PromptTokens: 100, CompletionTokens: 8, Other: `{"cache_tokens":60}`},
		{ChannelId: 1, ModelName: "text", Type: LogTypeConsume, CreatedAt: at - 2, Quota: 900, TokenName: "模型测试", Content: "模型测试"},
		{ChannelId: 2, ModelName: "text", Type: LogTypeConsume, CreatedAt: at - 1, Quota: 90},
		{ChannelId: 1, ModelName: "text", Type: LogTypeRefund, CreatedAt: at, Quota: 40},
		{ChannelId: 1, ModelName: "text", Type: LogTypeConsume, CreatedAt: at + 1, Quota: 20, PromptTokens: 10, CompletionTokens: 9, Other: `{"usage_semantic":"anthropic","cache_tokens":50,"cache_creation_tokens":10,"cache_creation_tokens_5m":4,"cache_creation_tokens_12h":6}`},
		{ChannelId: 1, ModelName: "TEXT", Type: LogTypeConsume, CreatedAt: at + 2, Quota: 300, PromptTokens: 10, CompletionTokens: 20, Other: `{"subscription_billing_mode":"token","usage_semantic":"anthropic","cache_tokens":7,"cache_write_tokens":2,"input_tokens_total":50}`},
	}).Error)
	require.NoError(t, DB.Create(&[]QuotaData{
		{ChannelID: 1, TokenID: 1, CreatedAt: at - 3600, ModelName: "text", CacheReadTokens: 60, Quota: 150},
		{ChannelID: 1, TokenID: 1, CreatedAt: at - 3600, ModelName: "archive-only", CacheReadTokens: 24, CacheCreationTokens: 6, Quota: 88, TokenUsed: 100},
	}).Error)
	ctx := context.Background()
	cp, err := channelUsageCheckpoint(ctx, at+7200)
	require.NoError(t, err)
	require.Equal(t, at-3600, cp.NextAt)
	// Two masters with the same checkpoint can only publish this hour once.
	require.NoError(t, archiveChannelUsageInterval(ctx, cp, at))
	require.NoError(t, archiveChannelUsageInterval(ctx, cp, at))
	// Removing the remaining logs forces their archival before deletion.
	deleted, err := DeleteOldLog(ctx, at+3600, 100)
	require.NoError(t, err)
	require.EqualValues(t, 6, deleted)
	require.NoError(t, ResetChannelUsedQuota(1))
	report, err := GetChannelUsageReport(ctx, 1, dec)
	require.NoError(t, err)
	require.Len(t, report.Months, 6)
	nov, december := report.Months[1], report.Months[0]
	require.Equal(t, "2025-11", nov.Month)
	require.EqualValues(t, 150, nov.NetQuota)
	require.EqualValues(t, 100, nov.InputTokens)
	require.EqualValues(t, 8, nov.OutputTokens)
	require.EqualValues(t, 84, nov.CacheRead)
	require.EqualValues(t, 6, nov.CacheWrite)
	require.Len(t, nov.Models, 2)
	require.Zero(t, nov.Models[1].ChargeEvents)
	require.Zero(t, nov.Models[1].TokenEvents)
	require.EqualValues(t, -20, december.NetQuota)
	require.EqualValues(t, 120, december.InputTokens)
	require.EqualValues(t, 29, december.OutputTokens)
	require.EqualValues(t, 57, december.CacheRead)
	require.EqualValues(t, 12, december.CacheWrite)
	require.Len(t, december.Models, 2)
	require.Empty(t, report.Months[2].Models)
	_, err = GetChannelUsageReport(ctx, 77, dec)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	// Both enabled/disabled sources remain independent of the resettable counter.
	common.LogConsumeEnabled = false
	RecordConsumeLog(nil, 1, RecordConsumeLogParams{ChannelId: 1, ModelName: "unlogged", Quota: 9, PromptTokens: 15})
	RecordTaskBillingLog(RecordTaskBillingLogParams{ChannelId: 1, ModelName: "unlogged", LogType: LogTypeConsume, Quota: 5})
	var live ChannelMonthlyUsage
	require.NoError(t, DB.Where("model_name = ?", "unlogged").Take(&live).Error)
	require.EqualValues(t, 14, live.NetQuota)
	require.EqualValues(t, 15, live.InputTokens)
	require.Zero(t, live.ReadEvents)
}
