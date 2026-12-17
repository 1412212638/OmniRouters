package model

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ChannelStatement struct {
	ChannelID int     `json:"channel_id" gorm:"primaryKey;autoIncrement:false"`
	Month     string  `json:"month" gorm:"primaryKey;size:7"`
	Amount    *string `json:"amount" gorm:"size:32"`
	Refund    string  `json:"refund" gorm:"size:32"`
	Note      string  `json:"note" gorm:"type:text"`
	Status    string  `json:"status" gorm:"size:16"`
	Revision  int64   `json:"revision"`
	EditorID  int     `json:"editor_id"`
	UpdatedAt int64   `json:"updated_at"`
}

func statementValue(value string) (decimal.Decimal, error) {
	if len(value) > 24 {
		return decimal.Zero, errors.New("invalid amount")
	}
	for _, r := range value {
		if (r < '0' || r > '9') && r != '.' {
			return decimal.Zero, errors.New("invalid amount")
		}
	}
	amount, err := decimal.NewFromString(value)
	if err != nil || amount.Exponent() < -8 || amount.GreaterThan(decimal.NewFromInt(1000000000000)) {
		return decimal.Zero, errors.New("invalid amount")
	}
	return amount, nil
}

func (s *ChannelStatement) Save(ctx context.Context) error {
	if s.Refund == "" {
		s.Refund = "0"
	}
	refund, err := statementValue(s.Refund)
	if err != nil {
		return err
	}
	if len(s.Note) > 4096 || (s.Status != "pending" && s.Status != "matched" && s.Status != "difference") {
		return errors.New("invalid reconciliation status or note")
	}
	if s.Amount != nil {
		if _, err := statementValue(*s.Amount); err != nil {
			return err
		}
	} else if s.Status != "pending" || !refund.IsZero() {
		return errors.New("supplier amount required")
	}
	db := DB.WithContext(ctx)
	if err := db.Select("id").First(&Channel{}, s.ChannelID).Error; err != nil {
		return err
	}
	rev := s.Revision
	s.Revision++
	s.UpdatedAt = time.Now().Unix()
	var result *gorm.DB
	if rev == 0 {
		result = db.Clauses(clause.OnConflict{DoNothing: true}).Create(s)
	} else {
		result = db.Model(&ChannelStatement{}).Where("channel_id = ? AND month = ? AND revision = ?", s.ChannelID, s.Month, rev).Select("amount", "refund", "note", "status", "revision", "editor_id", "updated_at").Updates(s)
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("statement changed, reload before saving")
	}
	return nil
}

type FinanceSummary struct {
	Label          string            `json:"label"`
	Partial        bool              `json:"partial"`
	CoveredSales   decimal.Decimal   `json:"covered_sales"`
	Sales          decimal.Decimal   `json:"sales"`
	Cost           *decimal.Decimal  `json:"cost"`
	Profit         *decimal.Decimal  `json:"profit"`
	Margin         *decimal.Decimal  `json:"margin"`
	Missing        int64             `json:"missing"`
	Pending        int64             `json:"pending"`
	Historical     int64             `json:"historical"`
	Statement      *ChannelStatement `json:"statement,omitempty"`
	Actual         *decimal.Decimal  `json:"actual"`
	ActualProfit   *decimal.Decimal  `json:"actual_profit"`
	ActualMargin   *decimal.Decimal  `json:"actual_margin"`
	Difference     *decimal.Decimal  `json:"difference"`
	DifferenceRate *decimal.Decimal  `json:"difference_rate"`
}

func percentage(part, whole decimal.Decimal) *decimal.Decimal {
	if !whole.IsPositive() {
		return nil
	}
	rate := part.Shift(2).Div(whole).Round(4)
	return &rate
}

// Net sales include all postings. Margin uses only revenue for which we
// can pair a purchase cost, including explicitly free purchases.
type financeRollup struct {
	FinanceAmounts
	coveredSales, coveredCost int64
	hasCoverage               bool
}

func (v *financeRollup) include(row ChannelFinance) {
	v.add(row.FinanceAmounts)
	if row.Missing != 0 || row.Pending != 0 || row.excludeSales {
		return
	}
	v.coveredSales += row.Sales
	v.coveredCost += row.Cost
	if row.Events > 0 || row.LegacyRequests > 0 || row.Cost != 0 {
		v.hasCoverage = true
	}
}

func summarizeFinance(label string, v financeRollup, s *ChannelStatement) FinanceSummary {
	row := FinanceSummary{Label: label, Sales: decimal.NewFromInt(v.Sales).Shift(-8), Missing: v.Missing, Pending: v.Pending, Historical: v.Historical, Statement: s}
	row.Partial = v.Missing > 0 || v.Pending > 0 || v.coveredSales != v.Sales
	row.CoveredSales = decimal.NewFromInt(v.coveredSales).Shift(-8)
	if !row.Partial || v.hasCoverage {
		cost := decimal.NewFromInt(v.coveredCost).Shift(-8)
		profit := row.CoveredSales.Sub(cost)
		row.Cost = &cost
		row.Profit = &profit
		row.Margin = percentage(profit, row.CoveredSales)
	}
	if s != nil && s.Amount != nil {
		gross, _ := statementValue(*s.Amount)
		refund, _ := statementValue(s.Refund)
		actual := gross.Sub(refund)
		profit := row.Sales.Sub(actual)
		row.Actual = &actual
		row.ActualProfit = &profit
		row.ActualMargin = percentage(profit, row.Sales)
		if !row.Partial && row.Cost != nil {
			diff := actual.Sub(*row.Cost)
			row.Difference = &diff
			row.DifferenceRate = percentage(diff, *row.Cost)
		}
	}
	return row
}

type FinanceReport struct {
	Currency string           `json:"currency"`
	Through  int64            `json:"through"`
	Total    FinanceSummary   `json:"total"`
	Rows     []FinanceSummary `json:"rows"`
}

func financeLabel(row ChannelFinance, dim string, channels map[int]Channel) string {
	switch dim {
	case "channel":
		return fmt.Sprintf("#%d %s", row.ChannelID, channels[row.ChannelID].Name)
	case "customer":
		if row.OrganizationID > 0 {
			return fmt.Sprintf("Org #%d", row.OrganizationID)
		}
		if row.UserID > 0 {
			return fmt.Sprintf("#%d", row.UserID)
		}
	case "group":
		return row.BillingGroup
	case "day":
		return row.Day
	case "model":
		return row.ModelName
	}
	return ""
}

func GetFinanceReport(ctx context.Context, id int, month time.Time, dim string) (FinanceReport, error) {
	if dim == "month" {
		var result FinanceReport
		for i := 0; i < 6; i++ {
			report, err := monthlyFinance(ctx, id, month.AddDate(0, -i, 0), "channel", nil)
			if err != nil {
				return result, err
			}
			if i == 0 {
				result = report
				result.Rows = nil
			}
			result.Rows = append(result.Rows, report.Total)
		}
		return result, nil
	}
	return monthlyFinance(ctx, id, month, dim, nil)
}

func monthlyFinance(ctx context.Context, id int, month time.Time, dim string, issues *financeIssuePage) (FinanceReport, error) {
	db := DB.WithContext(ctx)
	report := FinanceReport{Rows: []FinanceSummary{}, Currency: operation_setting.GetCurrencySymbol()}
	if report.Currency == "" {
		report.Currency = "$"
	}
	filter := func(q *gorm.DB) *gorm.DB {
		if id > 0 {
			return q.Where("channel_id = ?", id)
		}
		return q
	}
	var list []Channel
	q := db.Select("id", "name", "cost_config")
	if id > 0 {
		q = q.Where("id = ?", id)
	}
	if err := q.Find(&list).Error; err != nil {
		return report, err
	}
	if id > 0 && len(list) == 0 {
		return report, gorm.ErrRecordNotFound
	}
	channels := map[int]Channel{}
	configs := map[int]ChannelCostConfig{}
	for _, ch := range list {
		channels[ch.Id] = ch
		cfg, err := ch.PurchaseConfig()
		if err == nil {
			configs[ch.Id] = cfg
		}
	}
	cp, err := channelUsageCheckpoint(ctx, time.Now().Unix())
	if err != nil {
		return report, err
	}
	report.Through = cp.NextAt
	var statements []ChannelStatement
	if err := filter(db.Where("month = ?", month.Format("2006-01"))).Find(&statements).Error; err != nil {
		return report, err
	}
	bills := map[int]*ChannelStatement{}
	byChannel := map[int]financeRollup{}
	for i, s := range statements {
		bills[s.ChannelID] = &statements[i]
		byChannel[s.ChannelID] = financeRollup{}
	}
	groups := map[string]financeRollup{}
	var total financeRollup
	type source struct {
		channel int
		model   string
	}
	archived := map[source]FinanceAmounts{}
	type taskKey struct {
		channel, user, org int
		id                 string
	}
	unresolved := map[taskKey]bool{}
	adjustments := map[taskKey][]ChannelFinance{}
	add := func(row ChannelFinance) {
		label := financeLabel(row, dim, channels)
		if issues != nil {
			issues.collect(row, label)
			return
		}
		v := groups[label]
		v.include(row)
		groups[label] = v
		c := byChannel[row.ChannelID]
		c.include(row)
		byChannel[row.ChannelID] = c
		total.include(row)
	}
	// Read a consistent monthly snapshot even while the archiver is advancing.
	err = db.Transaction(func(tx *gorm.DB) error {
		var batch []ChannelFinance
		result := filter(tx.Where("day >= ? AND day < ?", month.Format("2006-01-02"), month.AddDate(0, 1, 0).Format("2006-01-02"))).FindInBatches(&batch, 1000, func(_ *gorm.DB, _ int) error {
			if err := resolveLegacyTasks(tx, batch, configs); err != nil {
				return err
			}
			for _, row := range batch {
				if row.Pending < 0 {
					continue
				}
				row.estimate(configs[row.ChannelID])
				key := source{row.ChannelID, row.ModelName}
				v := archived[key]
				v.add(row.FinanceAmounts)
				archived[key] = v
				taskID := row.TaskRef
				if taskID == "" {
					taskID = row.LegacyTaskID
				}
				if taskID != "" {
					task := taskKey{row.ChannelID, row.UserID, row.OrganizationID, taskID}
					if row.Adjustment {
						adjustments[task] = append(adjustments[task], row)
						continue
					}
					if row.Pending > 0 || row.Missing > 0 {
						unresolved[task] = true
					}
				}
				if issues != nil && (issues.More || (issues.label != nil && *issues.label != financeLabel(row, dim, channels))) {
					continue
				}
				if parts := splitMixedFinance(ctx, tx, row, configs[row.ChannelID], cp.NextAt, issues != nil); len(parts) > 0 {
					for _, part := range parts {
						add(part)
					}
					continue
				}
				add(row)
			}
			return nil
		})
		if result.Error != nil {
			return result.Error
		}
		for key, rows := range adjustments {
			for _, row := range rows {
				row.excludeSales = unresolved[key]
				add(row)
			}
		}
		var monthly []ChannelMonthlyUsage
		if err := filter(tx.Where("month = ?", month.Format("2006-01"))).Order("channel_id, model_key").Find(&monthly).Error; err != nil {
			return err
		}
		for _, old := range monthly {
			have := archived[source{old.ChannelID, old.ModelName}]
			gap := old.ChargeEvents - have.Events
			if gap <= 0 {
				continue
			}
			// Logs may already have expired before this feature was installed.
			sales, err := common.WalletQuotaFromDecimalStrict(settlementAmount(old.NetQuota - have.NetQuota).Shift(8))
			if err != nil {
				return err
			}
			add(ChannelFinance{Bucket: fmt.Sprintf("gap/%d/%s", old.ChannelID, old.ModelKey), ChannelID: old.ChannelID, ModelName: old.ModelName, IssueCode: "archive_gap", FinanceAmounts: FinanceAmounts{Sales: int64(sales), Missing: gap}})
		}
		return nil
	})
	if err != nil || issues != nil {
		return report, err
	}
	report.Total = summarizeFinance(month.Format("2006-01"), total, bills[id])
	actualSum := decimal.Zero
	allBilled := len(byChannel) > 0
	for cid, v := range byChannel {
		label := financeLabel(ChannelFinance{ChannelID: cid}, "channel", channels)
		row := summarizeFinance(label, v, bills[cid])
		if dim == "channel" {
			report.Rows = append(report.Rows, row)
		}
		if row.Actual == nil {
			allBilled = false
		} else {
			actualSum = actualSum.Add(*row.Actual)
		}
	}
	if id == 0 && allBilled {
		report.Total.Actual = &actualSum
		profit := report.Total.Sales.Sub(actualSum)
		report.Total.ActualProfit = &profit
		report.Total.ActualMargin = percentage(profit, report.Total.Sales)
		if !report.Total.Partial && report.Total.Cost != nil {
			diff := actualSum.Sub(*report.Total.Cost)
			report.Total.Difference = &diff
			report.Total.DifferenceRate = percentage(diff, *report.Total.Cost)
		}
	}
	if dim != "channel" {
		for label, v := range groups {
			report.Rows = append(report.Rows, summarizeFinance(label, v, nil))
		}
	}
	sort.Slice(report.Rows, func(i, j int) bool {
		a, b := report.Rows[i], report.Rows[j]
		if dim == "day" || a.Sales.Equal(b.Sales) {
			return a.Label < b.Label
		}
		return a.Sales.GreaterThan(b.Sales)
	})
	return report, nil
}
