package model

import (
	"context"
	"sort"
	"time"

	"github.com/QuantumNous/new-api/pkg/billexport"
	"gorm.io/gorm"
)

var financeLogColumns = []string{"channel_id", "created_at", "model_name", "type", "quota", "prompt_tokens", "completion_tokens", "token_id", "token_name", "content", "other", "user_id", "organization_id", "group", "request_id"}

type FinanceIssue struct {
	ID        string `json:"id"`
	ChannelID int    `json:"channel_id"`
	Day       string `json:"day"`
	Model     string `json:"model"`
	Group     string `json:"group"`
	Customer  string `json:"customer"`
	TaskID    string `json:"task_id,omitempty"`
	RequestID string `json:"request_id,omitempty"`
	Reason    string `json:"reason"`
	Count     int64  `json:"count"`
}

type financeIssuePage struct {
	Rows  []FinanceIssue `json:"rows"`
	More  bool           `json:"more"`
	label *string
	skip  int
}

func (page *financeIssuePage) collect(row ChannelFinance, label string) {
	if row.Missing+row.Pending <= 0 || (page.label != nil && label != *page.label) {
		return
	}
	if page.skip > 0 {
		page.skip--
		return
	}
	if len(page.Rows) >= 50 {
		page.More = true
		return
	}
	issue := FinanceIssue{ID: row.Bucket, ChannelID: row.ChannelID, Day: row.Day, Model: row.ModelName, Group: row.BillingGroup,
		Customer: financeLabel(row, "customer", nil), TaskID: row.TaskRef, Reason: row.IssueCode, Count: row.Missing + row.Pending}
	if issue.TaskID == "" {
		issue.TaskID = row.LegacyTaskID
	}
	if row.Events == 1 {
		issue.RequestID = row.RequestRef
	}
	if row.Pending > 0 {
		issue.Reason = "pending"
	} else if issue.Reason == "" {
		issue.Reason = "unverified_usage"
	}
	page.Rows = append(page.Rows, issue)
}

func GetFinanceIssues(ctx context.Context, id int, month time.Time, dim string, label *string, offset int) (financeIssuePage, error) {
	page := financeIssuePage{Rows: []FinanceIssue{}, label: label, skip: offset}
	_, err := monthlyFinance(ctx, id, month, dim, &page)
	return page, err
}

// Older daily aggregates can combine priced and unpriced requests. Recover
// their split only if retained postings reconcile to the archived totals.
func splitMixedFinance(ctx context.Context, tx *gorm.DB, row ChannelFinance, config ChannelCostConfig, through int64, detail bool) []ChannelFinance {
	singleIssue := detail && row.Events == 1 && row.RequestRef == "" && row.IssueCode != "unpriced"
	if row.Missing == 0 || (row.Events <= row.Missing && !singleIssue) || row.LegacyTaskID != "" || row.PriceAt != 0 || LOG_DB == nil {
		return nil
	}
	day, err := time.ParseInLocation("2006-01-02", row.Day, billexport.Timezone)
	if err != nil {
		return nil
	}
	original := newFinanceRow(&Log{ChannelId: row.ChannelID, CreatedAt: day.Unix(), ModelName: row.ModelName, Group: row.BillingGroup, UserId: row.UserID, OrganizationId: row.OrganizationID})
	if original.Bucket != row.Bucket {
		return nil
	}
	logs := LOG_DB.WithContext(ctx)
	if LOG_DB == DB {
		logs = tx
	}
	q := logs.Model(&Log{}).Select(financeLogColumns).
		Where("channel_id = ? AND user_id = ? AND organization_id = ? AND model_name = ?", row.ChannelID, row.UserID, row.OrganizationID, row.ModelName).
		Where("created_at >= ? AND created_at < ? AND type IN ?", day.Unix(), min(through, day.AddDate(0, 0, 1).Unix()), []int{LogTypeConsume, LogTypeRefund}).
		Where(map[string]any{"group": row.BillingGroup})
	cursor, err := q.Rows()
	if err != nil {
		return nil
	}
	defer cursor.Close()
	var batch financeBatch
	for cursor.Next() {
		var log Log
		if q.ScanRows(cursor, &log) != nil {
			return nil
		}
		if newFinanceRow(&log).Bucket != row.Bucket {
			continue
		}
		var entry financeBatch
		usageFromLog(&log, &entry)
		for _, part := range entry.rows {
			if part.LegacyTaskID != "" || part.TaskRef != "" || part.PriceVersion > 0 || part.PriceAt != 0 {
				continue
			}
			batch.add(part)
		}
	}
	if cursor.Err() != nil {
		return nil
	}
	var check FinanceAmounts
	parts := make([]ChannelFinance, 0, len(batch.rows))
	for _, part := range batch.rows {
		part.estimate(config)
		check.add(part.FinanceAmounts)
		parts = append(parts, part)
	}
	if check.Events != row.Events || check.NetQuota != row.NetQuota || check.Sales != row.Sales || check.Missing != row.Missing || check.Cost != row.Cost {
		return nil
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].Bucket < parts[j].Bucket })
	return parts
}
