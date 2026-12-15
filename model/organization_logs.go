package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// GetOrganizationLogs returns organization-scoped usage with the same public
// field visibility as personal usage logs. userId=0 is reserved for managers.
func GetOrganizationLogs(organizationId, userId, logType int, startTimestamp, endTimestamp int64, modelName, tokenName string, startIdx, num int, tokenIds ...int) (logs []*Log, total int64, err error) {
	return getOrganizationLogs(customerLogs(LOG_DB), organizationId, userId, logType, startTimestamp, endTimestamp, modelName, tokenName, startIdx, num, tokenIds...)
}

// GetPlatformOrganizationLogs keeps all attempts in the platform's organization
// view, with the same field redaction as other organization logs.
func GetPlatformOrganizationLogs(organizationId, startIdx, num int) ([]*Log, int64, error) {
	return getOrganizationLogs(LOG_DB, organizationId, 0, 0, 0, 0, "", "", startIdx, num)
}

func getOrganizationLogs(tx *gorm.DB, organizationId, userId, logType int, startTimestamp, endTimestamp int64, modelName, tokenName string, startIdx, num int, tokenIds ...int) (logs []*Log, total int64, err error) {
	if organizationId <= 0 {
		return nil, 0, errors.New("organization id is required")
	}
	if startIdx < 0 {
		startIdx = 0
	}
	if num <= 0 || num > 100 {
		num = 20
	}
	tx = tx.Model(&Log{}).Where("organization_id = ?", organizationId)
	if userId > 0 {
		tx = tx.Where("user_id = ?", userId)
	}
	if logType != LogTypeUnknown {
		tx = tx.Where("type = ?", logType)
	}
	if startTimestamp > 0 {
		tx = tx.Where("created_at >= ?", startTimestamp)
	}
	if endTimestamp > 0 {
		tx = tx.Where("created_at <= ?", endTimestamp)
	}
	if tx, err = applyExplicitLogTextFilter(tx, "model_name", modelName); err != nil {
		return nil, 0, err
	}
	if len(tokenIds) > 0 && tokenIds[0] > 0 {
		tx = tx.Where("token_id = ?", tokenIds[0])
	}
	if tokenName != "" {
		tx = tx.Where("token_name = ?", tokenName)
	}
	if err = tx.Limit(logSearchCountLimit).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "id desc"
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		order = clickHouseLogOrder("")
	}
	if err = tx.Order(order).Offset(startIdx).Limit(num).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	for _, log := range logs {
		normalizeAdminLogType(log)
	}
	formatUserLogs(logs, startIdx)
	return logs, total, nil
}
