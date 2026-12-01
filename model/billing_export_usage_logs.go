package model

import (
	"context"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// Both the report and its drill-down use posting time and the same workspace.
func billingExportLogs(ctx context.Context, scope BillingExport, start, end int64) *gorm.DB {
	query := LOG_DB.WithContext(ctx).Model(&Log{}).
		Where("created_at >= ? AND created_at < ? AND type IN ?", start, end, []int{LogTypeConsume, LogTypeRefund})
	if scope.OrganizationID > 0 {
		return query.Where("organization_id = ?", scope.OrganizationID)
	}
	return query.Where("user_id = ? AND COALESCE(organization_id, 0) = 0", scope.UserID)
}

type BillingUsageLogFilter struct {
	Start, End                                        int64 // exclusive end, as in the statement
	Model, Token, Group, RequestID, UpstreamRequestID string
	EmptyModel                                        bool
	Type                                              int
}

func ListBillingUsageLogs(ctx context.Context, scope BillingExport, f BillingUsageLogFilter, offset, limit int) ([]*Log, int64, error) {
	query := billingExportLogs(ctx, scope, f.Start, f.End)
	if f.Type != LogTypeUnknown {
		query = query.Where("type = ?", f.Type)
	}
	if f.Model != "" || f.EmptyModel {
		query = query.Where("COALESCE(model_name, '') = ?", f.Model)
	}
	if f.Token != "" {
		query = query.Where("token_name = ?", f.Token)
	}
	if f.Group != "" {
		query = query.Where(logGroupCol+" = ?", f.Group)
	}
	if f.RequestID != "" {
		query = query.Where("request_id = ?", f.RequestID)
	}
	if f.UpstreamRequestID != "" {
		query = query.Where("upstream_request_id = ?", f.UpstreamRequestID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "created_at DESC, id DESC"
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		order = clickHouseLogOrder("")
	}
	logs := make([]*Log, 0)
	if err := query.Order(order).Offset(offset).Limit(limit).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	formatUserLogs(logs, offset)
	return logs, total, nil
}
