package model

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestChannelFinance(t *testing.T) {
	previous, logs, quota, mode, enabled := DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType, common.LogConsumeEnabled
	t.Cleanup(func() {
		DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType, common.LogConsumeEnabled = previous, logs, quota, mode, enabled
	})
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	var err error
	DB, err = gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "finance.db")))
	require.NoError(t, err)
	LOG_DB = DB
	sql, err := DB.DB()
	require.NoError(t, err)
	defer sql.Close()
	require.NoError(t, DB.AutoMigrate(&Channel{}, &ChannelStatement{}, &ChannelFinance{}, &ChannelMonthlyUsage{}, &ChannelUsageCheckpoint{}, &QuotaData{}, &Log{}))
	raw := `{"enabled":true,"rate":6.7,"discount":0.5,"rules":[{"model":"6.3","unit":"ratio","price":0.6},{"model":"video","unit":"credits","price":0.03125}]}`
	ch := Channel{Id: 9, Name: "supplier", CostConfig: &raw}
	require.NoError(t, DB.Create(&ch).Error)
	ctx := context.Background()
	c := &gin.Context{}
	ch.BindPurchase(c, "6.3")
	require.Equal(t, 0.6, *SelectedPurchase(c).Rule.Price)
	(&Channel{}).BindPurchase(c, "6.3")
	require.Nil(t, SelectedPurchase(c))
	ch.BindPurchase(c, "6.2")
	other := NewLogOther()
	base := float64(50000000)
	other.SetPurchase(PurchaseFacts{Snapshot: SelectedPurchase(c), BaseQuota: &base})
	at := time.Date(2025, 11, 1, 0, 0, 0, 0, billexport.Timezone)
	// Simulate an upgrade where October's net usage was already archived.
	legacy := Log{CreatedAt: at.Unix() - 1, ChannelId: 9, ModelName: "6.2", Quota: 216000000, Type: LogTypeConsume, Other: `{"group_ratio":4.32}`}
	require.NoError(t, DB.Create(&legacy).Error)
	require.NoError(t, addChannelUsage(DB, usageKey(9, legacy.CreatedAt, legacy.ModelName), ChannelUsageTotals{ChargeEvents: 1, NetQuota: int64(legacy.Quota)}))
	require.NoError(t, DB.Create(&ChannelUsageCheckpoint{ID: 1, NextAt: at.Unix(), StartedAt: at.Unix()}).Error)
	entry := Log{CreatedAt: at.Unix(), ChannelId: 9, UserId: 15, Group: "vip", ModelName: "6.2", Quota: 216000000, Type: LogTypeConsume, Other: other.JSONString()}
	require.NoError(t, DB.Create(&entry).Error)
	require.NoError(t, archiveChannelUsageUntil(ctx, at.Unix()+3600))
	require.NoError(t, archiveChannelUsageUntil(ctx, at.Unix()+3600))
	previousMonth, err := GetFinanceReport(ctx, 9, at.AddDate(0, -1, 0), "model")
	require.NoError(t, err)
	require.Equal(t, "432", previousMonth.Total.Sales.String())
	require.Equal(t, "335", previousMonth.Total.Cost.String())
	require.EqualValues(t, 1, previousMonth.Total.Historical)
	monthly, err := GetChannelUsageReport(ctx, 9, at)
	require.NoError(t, err)
	require.EqualValues(t, legacy.Quota, monthly.Months[1].NetQuota)
	require.NoError(t, DB.Model(&Channel{}).Where("id = ?", 9).Update("cost_config", `{"enabled":true,"rate":5,"discount":1,"rules":[]}`).Error)
	report, err := GetFinanceReport(ctx, 9, at, "model")
	require.NoError(t, err)
	require.Len(t, report.Rows, 1)
	require.Equal(t, "432", report.Total.Sales.String())
	require.Equal(t, "335", report.Total.Cost.String())
	require.Equal(t, "97", report.Total.Profit.String())
	require.Equal(t, "22.4537", report.Total.Margin.String())
	amount := "351"
	bill := ChannelStatement{ChannelID: 9, Month: "2025-11", Amount: &amount, Refund: "10", Status: "difference"}
	require.NoError(t, bill.Save(ctx))
	stale := bill
	bill.Note = "checked"
	require.NoError(t, bill.Save(ctx))
	require.Error(t, stale.Save(ctx))
	report, err = GetFinanceReport(ctx, 9, at, "group")
	require.NoError(t, err)
	require.Equal(t, "vip", report.Rows[0].Label)
	require.Equal(t, "6", report.Total.Difference.String())
	require.Equal(t, "91", report.Total.ActualProfit.String())
	report, err = GetFinanceReport(ctx, 0, at, "customer")
	require.NoError(t, err)
	require.Equal(t, "#15", report.Rows[0].Label)
	require.Equal(t, "341", report.Total.Actual.String())

	ch.BindPurchase(c, "video")
	purchase := SelectedPurchase(c)
	other.SetPurchase(PurchaseFacts{Snapshot: purchase, Pending: true})
	other.SetPublic("task_id", "task-c")
	entry.Other = other.JSONString()
	entry.ModelName = "video"
	entry.Quota = 0
	recordUnloggedChannelUsage(&entry)
	report, err = GetFinanceReport(ctx, 9, at, "model")
	require.NoError(t, err)
	require.Nil(t, report.Total.Cost)
	task := Task{TaskID: "task-c", Status: TaskStatusSuccess, ChannelId: 9, UserId: 15, Group: "vip", SubmitTime: at.Unix(), PrivateData: TaskPrivateData{BillingContext: &TaskBillingContext{Purchase: purchase, OriginModelName: "video"}}}
	for range 2 {
		require.NoError(t, RecordTaskPurchase(&task, nil, map[string]any{"credits": 400}, ChannelUsageTotals{}))
	}
	report, err = GetFinanceReport(ctx, 0, at, "channel")
	require.NoError(t, err)
	require.Equal(t, "347.5", report.Total.Cost.String())
	require.Equal(t, "#9 supplier", report.Rows[0].Label)
	task.TaskID = "task-early"
	require.NoError(t, RecordTaskPurchase(&task, nil, map[string]any{"credits": 80}, ChannelUsageTotals{}))
	other.SetPublic("task_id", task.TaskID)
	entry.Other = other.JSONString()
	recordUnloggedChannelUsage(&entry)
	report, err = GetFinanceReport(ctx, 9, at, "month")
	require.NoError(t, err)
	require.Len(t, report.Rows, 6)
	require.Equal(t, "350", report.Rows[0].Cost.String())
	entry.ModelName = "unknown"
	entry.Other = ""
	recordUnloggedChannelUsage(&entry)
	report, err = GetFinanceReport(ctx, 9, at, "day")
	require.NoError(t, err)
	require.Nil(t, report.Total.Profit)
	require.EqualValues(t, 1, report.Total.Missing)
}

func TestPurchaseUnits(t *testing.T) {
	raw := `{"enabled":true,"rate":7,"discount":0.5,"rules":[{"model":"llm","unit":"tokens","price":2,"output":8,"read":0.1,"write":3},{"model":"video","unit":"credits","price":0.03125},{"model":"ad","unit":"second","price":0.5}]}`
	cfg, err := (&Channel{CostConfig: &raw}).PurchaseConfig()
	require.NoError(t, err)
	p := PurchaseFacts{Snapshot: cfg.resolve("llm")}
	amount, ok := p.amount(ChannelUsageTotals{TokenEvents: 1, InputTokens: 1000000, CacheRead: 500000, CacheWrite: 100000, OutputTokens: 100000}, nil)
	require.True(t, ok)
	require.Equal(t, "1.95", amount.String())
	p.Snapshot = cfg.resolve("video")
	for _, facts := range []map[string]any{nil, {"credits": -1}, {"credits": 4, "reconciliation_pending": true}, {"credits": 1e20}} {
		_, ok = p.amount(ChannelUsageTotals{}, facts)
		require.False(t, ok)
	}
	zero, ok := p.amount(ChannelUsageTotals{}, map[string]any{"credits": 0})
	require.True(t, ok)
	require.True(t, zero.IsZero())
	p.Snapshot = cfg.resolve("ad")
	seconds, ok := p.amount(ChannelUsageTotals{}, map[string]any{"duration": 12})
	require.True(t, ok)
	require.Equal(t, "6", seconds.String())
	for _, bad := range []string{`{"rate":1,"discount":-1}`, `{"rate":1,"discount":0,"rules":[{"model":"x","unit":"tokens","price":0}]}`} {
		_, err = (&Channel{CostConfig: &bad}).PurchaseConfig()
		require.Error(t, err)
	}
}
