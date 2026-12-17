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
	require.Equal(t, "335", report.Total.Cost.String())
	require.True(t, report.Total.Partial)
	require.Nil(t, report.Total.Difference)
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
	require.Equal(t, "82", report.Total.Profit.String())
	require.EqualValues(t, 1, report.Total.Missing)
}

func TestHistoricalTaskFinance(t *testing.T) {
	previous, logs, quota, mode := DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType
	t.Cleanup(func() {
		DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType = previous, logs, quota, mode
	})
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	open := func(name string) *gorm.DB {
		db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), name)))
		require.NoError(t, err)
		sql, err := db.DB()
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, sql.Close()) })
		return db
	}
	DB, LOG_DB = open("main"), open("logs")
	require.NoError(t, DB.AutoMigrate(&Channel{}, &ChannelFinance{}, &ChannelStatement{}, &ChannelUsageCheckpoint{}, &ChannelMonthlyUsage{}, &Task{}, &QuotaData{}))
	require.NoError(t, LOG_DB.AutoMigrate(&Log{}))
	ctx := context.Background()
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, billexport.Timezone)
	at := month.Unix()
	ch := Channel{Id: 84}
	require.NoError(t, DB.Create(&ch).Error)
	entry := Log{CreatedAt: at, ChannelId: 84, UserId: 1, ModelName: "doubao-seedance-2.5", Type: LogTypeConsume, Quota: 200000000,
		Other: `{"is_task":true,"group_ratio":1,"task_id":"task-a"}`}
	require.NoError(t, LOG_DB.Create(&entry).Error)
	extra := entry
	extra.Id, extra.Quota = 0, 38655000
	extra.Other = `{"task_id":"task-a","group_ratio":1,"actual_quota":238655000,"pre_consumed_quota":200000000}`
	require.NoError(t, LOG_DB.Create(&extra).Error)
	task := Task{TaskID: "task-a", UserId: 1, ChannelId: 84, Quota: 238655000, Status: TaskStatusSuccess}
	require.NoError(t, DB.Create(&task).Error)
	// Previous version: one missing submission, one supplement counted as a request.
	old := newFinanceRow(&entry)
	old.FinanceAmounts = FinanceAmounts{Missing: 1, LegacyRequests: 1, LegacyNoTokens: 1, LegacyBase: 38655000, Events: 2, NetQuota: 238655000, Sales: 47731000000}
	require.NoError(t, old.save(DB))
	require.NoError(t, addChannelUsage(DB, usageKey(84, at, entry.ModelName), ChannelUsageTotals{ChargeEvents: 2, NetQuota: old.NetQuota}))
	for _, id := range []int{1, 2} {
		require.NoError(t, DB.Create(&ChannelUsageCheckpoint{ID: id, StartedAt: at + 3600, NextAt: at + 3600}).Error)
	}
	setCost := func(raw string) {
		require.NoError(t, DB.Model(&Channel{}).Where("id = ?", 84).Update("cost_config", raw).Error)
	}
	setCost(`{"enabled":true,"rate":1,"discount":0.6,"rules":[]}`)
	report := func() FinanceSummary {
		r, err := GetFinanceReport(ctx, 84, month, "model")
		require.NoError(t, err)
		require.Len(t, r.Rows, 1)
		return r.Total
	}
	before := report()
	require.True(t, before.Partial)
	require.EqualValues(t, 1, before.Missing)
	require.EqualValues(t, 1, before.Historical)
	for range 2 {
		require.NoError(t, archiveChannelUsageUntil(ctx, at+3600))
		after := report()
		require.Zero(t, after.Missing)
		require.EqualValues(t, 1, after.Historical)
		require.Equal(t, "477.31", after.Sales.String())
		require.Equal(t, "286.386", after.Cost.String())
		require.Equal(t, "190.924", after.Profit.String())
		require.Equal(t, "40", after.Margin.String())
	}
	setCost(`{"enabled":true,"rate":1,"discount":0.5,"rules":[]}`)
	require.Equal(t, "238.655", report().Cost.String())
	// A new task started before procurement was configured. Its refund reduces
	// sales, and the final quota already reflects the lower price.
	entry.Id, entry.CreatedAt, entry.Quota = 0, at+3600, 10000000
	entry.Other = `{"is_task":true,"group_ratio":2,"task_id":"task-b"}`
	require.NoError(t, LOG_DB.Create(&entry).Error)
	task.ID, task.TaskID, task.Status, task.Quota = 0, "task-b", TaskStatusInProgress, entry.Quota
	require.NoError(t, DB.Create(&task).Error)
	require.NoError(t, archiveChannelUsageUntil(ctx, at+7200))
	require.EqualValues(t, 1, report().Pending)
	entry.Id, entry.CreatedAt, entry.Type, entry.Quota = 0, at+7200, LogTypeRefund, 4000000
	entry.Other = `{"task_id":"task-b","actual_quota":6000000,"group_ratio":2}`
	require.NoError(t, LOG_DB.Create(&entry).Error)
	require.NoError(t, DB.Model(&task).Updates(map[string]any{"status": TaskStatusSuccess, "quota": 6000000}).Error)
	require.NoError(t, archiveChannelUsageUntil(ctx, at+10800))
	after := report()
	require.Equal(t, "489.31", after.Sales.String())
	require.Equal(t, "241.655", after.Cost.String())
	require.EqualValues(t, 2, after.Historical)

	// A failed task and its refund carry no net revenue or procurement.
	task.ID, task.TaskID, task.Status, task.Quota = 0, "task-c", TaskStatusFailure, 0
	require.NoError(t, DB.Create(&task).Error)
	entry.Id, entry.CreatedAt, entry.Type = 0, at+10800, LogTypeConsume
	entry.Other = `{"is_task":true,"group_ratio":1,"task_id":"task-c"}`
	require.NoError(t, LOG_DB.Create(&entry).Error)
	entry.Id, entry.Type, entry.Other = 0, LogTypeRefund, `{"task_id":"task-c"}`
	require.NoError(t, LOG_DB.Create(&entry).Error)
	require.NoError(t, archiveChannelUsageUntil(ctx, at+14400))
	require.Equal(t, after, report())

	// Never substitute a different user's task or guess an expired task's cost.
	require.NoError(t, DB.Model(&task).Update("user_id", 2).Error)
	require.EqualValues(t, 1, report().Missing)
	require.Equal(t, after.Profit, report().Profit)
	require.NoError(t, DB.Delete(&task).Error)
	require.EqualValues(t, 1, report().Missing)
}

func TestRepriceArchivedSnapshots(t *testing.T) {
	previous, logs, quota := DB, LOG_DB, common.QuotaPerUnit
	t.Cleanup(func() { DB, LOG_DB, common.QuotaPerUnit = previous, logs, quota })
	common.QuotaPerUnit = 500000
	var err error
	DB, err = gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "prior.db")))
	require.NoError(t, err)
	LOG_DB = DB
	sql, err := DB.DB()
	require.NoError(t, err)
	defer sql.Close()
	require.NoError(t, DB.AutoMigrate(&Channel{}, &ChannelFinance{}, &ChannelStatement{}, &ChannelUsageCheckpoint{}, &ChannelMonthlyUsage{}, &Task{}, &Log{}))
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, billexport.Timezone)
	at := month.Unix()
	price := 0.6
	terms := PurchaseTerms{Enabled: true, Rate: 1, Discount: &price, Rules: []PurchaseRule{}}
	raw, err := common.Marshal(terms)
	require.NoError(t, err)
	text := string(raw)
	channel := Channel{Id: 1, CostConfig: &text}
	require.NoError(t, DB.Create(&channel).Error)
	for _, id := range []int{1, 2} {
		require.NoError(t, DB.Create(&ChannelUsageCheckpoint{ID: id, StartedAt: at + 3600, NextAt: at + 3600}).Error)
	}
	base := float64(5000000)
	snap := PurchaseVersion{PurchaseTerms: terms}.snapshot("llm")
	other := NewLogOther()
	other.SetPurchase(PurchaseFacts{Snapshot: snap, BaseQuota: &base})
	entry := Log{ChannelId: 1, CreatedAt: at, ModelName: "llm", Type: LogTypeConsume, Quota: 5000000, Other: other.JSONString()}
	require.NoError(t, DB.Create(&entry).Error)
	daily := newFinanceRow(&entry)
	daily.FinanceAmounts = FinanceAmounts{Sales: 1000000000, Cost: 600000000, Events: 1, NetQuota: 5000000}
	require.NoError(t, daily.save(DB))
	task := Task{ChannelId: 1, SubmitTime: at, TaskID: "prior", Status: TaskStatusSuccess, Quota: 5000000}
	require.NoError(t, DB.Create(&task).Error)
	other.SetPurchase(PurchaseFacts{Snapshot: snap, Pending: true})
	other.SetPublic("is_task", true)
	other.SetPublic("group_ratio", 1)
	other.SetPublic("task_id", task.TaskID)
	entry.Id, entry.ModelName, entry.Other = 0, "video", other.JSONString()
	require.NoError(t, DB.Create(&entry).Error)
	daily.Bucket, daily.ModelName = taskPurchaseKey(task.TaskID), "video"
	require.NoError(t, daily.save(DB))
	ctx := context.Background()
	check := func(cost string) {
		report, err := GetFinanceReport(ctx, 1, month, "model")
		require.NoError(t, err)
		require.Equal(t, "20", report.Total.Sales.String())
		require.Equal(t, cost, report.Total.Cost.String())
	}
	for range 2 {
		require.NoError(t, archiveChannelUsageUntil(ctx, at+3600))
		check("12")
	}
	discount := 0.55
	terms.Discount = &discount
	raw, err = common.Marshal(ChannelCostConfig{PurchaseTerms: terms, EffectiveAt: at})
	require.NoError(t, err)
	value := string(raw)
	change := Channel{CostConfig: &value}
	require.NoError(t, change.preparePurchaseUpdate(&channel, at+3600))
	require.NoError(t, DB.Model(&channel).Update("cost_config", *change.CostConfig).Error)
	check("11")
}

func TestPurchaseHistory(t *testing.T) {
	previous := DB
	t.Cleanup(func() { DB = previous })
	var err error
	DB, err = gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "history.db")))
	require.NoError(t, err)
	sql, err := DB.DB()
	require.NoError(t, err)
	defer sql.Close()
	require.NoError(t, DB.AutoMigrate(&Channel{}, &Ability{}))
	ch := Channel{Id: 84, Name: "supplier", Models: "video", Group: "default"}
	require.NoError(t, DB.Create(&ch).Error)
	first := `{"enabled":true,"rate":1,"discount":0.6,"rules":[]}`
	initial := ch
	ch.CostConfig = &first
	require.NoError(t, ch.UpdateFromEditor(&initial))
	cfg, err := ch.PurchaseConfig()
	require.NoError(t, err)
	require.Equal(t, 0.6, *cfg.versionAt(1).Discount)
	require.Empty(t, cfg.History)
	tomorrow := time.Now().In(billexport.Timezone).AddDate(0, 0, 1)
	at := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, billexport.Timezone).Unix()
	draft := func(discount float64, effective int64, revision int64) Channel {
		raw, err := common.Marshal(ChannelCostConfig{PurchaseTerms: PurchaseTerms{Enabled: true, Rate: 1, Discount: &discount, Rules: []PurchaseRule{}}, Revision: revision, EffectiveAt: effective})
		require.NoError(t, err)
		value := string(raw)
		next := ch
		next.CostConfig = &value
		return next
	}
	scheduled := draft(0.55, at, 1)
	require.NoError(t, scheduled.UpdateFromEditor(&ch))
	stale := draft(0.3, at, 1)
	require.Error(t, stale.UpdateFromEditor(&ch))
	require.Error(t, stale.preparePurchaseUpdate(&scheduled, at-1))
	noon := at - 43200
	change := draft(0.58, 0, 2)
	require.NoError(t, change.preparePurchaseUpdate(&scheduled, noon))
	past := draft(0.5, at-86400, 3)
	require.NoError(t, past.preparePurchaseUpdate(&change, noon+100))
	corrected := draft(0.51, at-86400, 4)
	require.NoError(t, corrected.preparePurchaseUpdate(&past, at+1))
	cfg, err = corrected.PurchaseConfig()
	require.NoError(t, err)
	for ts, expected := range map[int64]float64{at - 86401: 0.6, at - 86400: 0.51, noon - 1: 0.51, noon: 0.58, at - 1: 0.58, at: 0.55} {
		require.Equal(t, expected, *cfg.versionAt(ts).Discount)
	}
	invalid := draft(0.7, noon-1, 5)
	require.Error(t, invalid.preparePurchaseUpdate(&corrected, at+1))
}

func TestPricePeriods(t *testing.T) {
	previous, quota, mode := DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType
	t.Cleanup(func() {
		DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType = previous, quota, mode
	})
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	var err error
	DB, err = gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "periods.db")))
	require.NoError(t, err)
	sql, err := DB.DB()
	require.NoError(t, err)
	defer sql.Close()
	require.NoError(t, DB.AutoMigrate(&Channel{}, &ChannelFinance{}, &ChannelStatement{}, &ChannelUsageCheckpoint{}, &ChannelMonthlyUsage{}))
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, billexport.Timezone)
	at := month.AddDate(0, 0, 15).Unix()
	require.NoError(t, DB.Create(&ChannelUsageCheckpoint{ID: 1, NextAt: at + 3600, StartedAt: at + 3600}).Error)
	initial := `{"enabled":true,"rate":1,"discount":0.6,"rules":[{"model":"video","unit":"credits","price":0.03}]}`
	ch := Channel{Id: 1, CostConfig: &initial}
	require.NoError(t, DB.Create(&ch).Error)
	change := func(raw string) ChannelCostConfig {
		next := Channel{Id: 1, CostConfig: &raw}
		require.NoError(t, next.preparePurchaseUpdate(&ch, at+3600))
		require.NoError(t, DB.Model(&ch).Update("cost_config", *next.CostConfig).Error)
		cfg, err := next.PurchaseConfig()
		require.NoError(t, err)
		return cfg
	}
	write := func(terms PurchaseTerms, effective, revision int64) ChannelCostConfig {
		raw, err := common.Marshal(ChannelCostConfig{PurchaseTerms: terms, EffectiveAt: effective, Revision: revision})
		require.NoError(t, err)
		return change(string(raw))
	}
	terms := func(d, price float64) PurchaseTerms {
		return PurchaseTerms{Enabled: true, Rate: 1, Discount: &d, Rules: []PurchaseRule{{Model: "video", Unit: "credits", Price: &price}}}
	}
	cfg := write(terms(0.55, 0.02), at, 0)
	base := float64(50000000)
	for _, ts := range []int64{at - 86401, at - 1, at, at + 1} {
		snap := cfg.versionAt(ts).snapshot("llm")
		snap.SelectedAt = ts
		other := NewLogOther()
		other.SetPurchase(PurchaseFacts{Snapshot: snap, BaseQuota: &base})
		recordUnloggedChannelUsage(&Log{ChannelId: 1, CreatedAt: ts, ModelName: "llm", Type: LogTypeConsume, Quota: 50000000, Other: other.JSONString()})
	}
	snap := cfg.versionAt(at - 1).snapshot("video")
	snap.SelectedAt = at - 1
	task := Task{TaskID: "overnight", ChannelId: 1, SubmitTime: at - 1, Status: TaskStatusSuccess, PrivateData: TaskPrivateData{BillingContext: &TaskBillingContext{Purchase: snap, OriginModelName: "video"}}}
	other := NewLogOther()
	other.SetPublic("task_id", task.TaskID)
	other.SetPurchase(PurchaseFacts{Snapshot: snap, Pending: true})
	recordUnloggedChannelUsage(&Log{ChannelId: 1, CreatedAt: at - 1, ModelName: "video", Type: LogTypeConsume, Quota: 5000000, Other: other.JSONString()})
	for range 2 {
		require.NoError(t, RecordTaskPurchase(&task, nil, map[string]any{"credits": 100}, ChannelUsageTotals{}))
	}
	check := func(cost string) {
		report, err := GetFinanceReport(context.Background(), 1, month, "day")
		require.NoError(t, err)
		require.Len(t, report.Rows, 3)
		require.Equal(t, "410", report.Total.Sales.String())
		require.Equal(t, cost, report.Total.Cost.String())
	}
	check("233")
	write(terms(0.5, 0.01), at-86400, 1)
	check("221")
	write(terms(0.54, 0.02), at, 2)
	check("219")
}

func TestPartialFinance(t *testing.T) {
	previous, logs, quota, mode := DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType
	t.Cleanup(func() {
		DB, LOG_DB, common.QuotaPerUnit, operation_setting.GetGeneralSetting().QuotaDisplayType = previous, logs, quota, mode
	})
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	var err error
	DB, err = gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "partial.db")))
	require.NoError(t, err)
	LOG_DB = DB
	sql, err := DB.DB()
	require.NoError(t, err)
	defer sql.Close()
	require.NoError(t, DB.AutoMigrate(&Channel{}, &ChannelFinance{}, &ChannelStatement{}, &ChannelUsageCheckpoint{}, &ChannelMonthlyUsage{}, &Log{}))
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, billexport.Timezone)
	at := month.Unix()
	cost := `{"enabled":true,"rate":1,"discount":0.6,"rules":[]}`
	require.NoError(t, DB.Create(&Channel{Id: 61, CostConfig: &cost}).Error)
	require.NoError(t, DB.Create(&ChannelUsageCheckpoint{ID: 1, StartedAt: at + 3600, NextAt: at + 3600}).Error)
	model := "gpt-6.3-astra"
	good := Log{ChannelId: 61, UserId: 2, Group: "pro", CreatedAt: at, ModelName: model, Type: LogTypeConsume, RequestId: "success", Quota: 50000000, Other: `{"group_ratio":1}`}
	bad := good
	bad.RequestId, bad.Other, bad.Quota = "missing-base", "", 5000000
	require.NoError(t, DB.Create(&[]Log{good, bad}).Error)
	mixed := newFinanceRow(&good)
	mixed.FinanceAmounts = FinanceAmounts{Sales: 11000000000, NetQuota: 55000000, Events: 2, LegacyRequests: 2, LegacyBase: 50000000, LegacyUnknown: 1, LegacyNoTokens: 2}
	require.NoError(t, mixed.save(DB))
	ctx := context.Background()
	check := func() {
		for _, dim := range []string{"model", "channel", "customer", "day", "group", "month"} {
			report, err := GetFinanceReport(ctx, 61, month, dim)
			require.NoError(t, err)
			for _, summary := range []FinanceSummary{report.Total, report.Rows[0]} {
				require.True(t, summary.Partial)
				require.EqualValues(t, 1, summary.Missing)
				require.Equal(t, "110", summary.Sales.String())
				require.Equal(t, "100", summary.CoveredSales.String())
				require.NotNil(t, summary.Cost)
				require.Equal(t, "60", summary.Cost.String())
				require.Equal(t, "40", summary.Profit.String())
				require.Equal(t, "40", summary.Margin.String())
			}
		}
		page, err := GetFinanceIssues(ctx, 61, month, "model", &model, 0)
		require.NoError(t, err)
		require.Len(t, page.Rows, 1)
		require.Equal(t, "missing_ratio", page.Rows[0].Reason)
		require.Equal(t, "missing-base", page.Rows[0].RequestID)
		other := "gpt-6.2-astra"
		page, err = GetFinanceIssues(ctx, 61, month, "model", &other, 0)
		require.NoError(t, err)
		require.Empty(t, page.Rows)
	}
	check()
	require.NoError(t, DB.Delete(&mixed).Error)
	recordUnloggedChannelUsage(&bad)
	report, err := GetFinanceReport(ctx, 61, month, "model")
	require.NoError(t, err)
	require.Nil(t, report.Total.Cost)
	require.Nil(t, report.Total.Profit)
	recordUnloggedChannelUsage(&good)
	check()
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
