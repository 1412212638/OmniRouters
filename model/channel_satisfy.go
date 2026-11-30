package model

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

// channelModelFallbacks lists routing names after an exact match is exhausted.
// Keep explicit wildcard channels ahead of the unmodified base model.
func channelModelFallbacks(modelName string) []string {
	var names []string
	formatted := ratio_setting.FormatMatchingModelName(modelName)
	if formatted != "" && formatted != modelName {
		names = append(names, formatted)
	}
	if base := ratio_setting.RoutingMatchModelName(modelName); base != "" && base != modelName && base != formatted {
		names = append(names, base)
	}
	return names
}

func IsChannelEnabledForGroupModel(group string, modelName string, channelID int) bool {
	if group == "" || modelName == "" || channelID <= 0 {
		return false
	}
	if !common.MemoryCacheEnabled {
		return isChannelEnabledForGroupModelDB(group, modelName, channelID)
	}

	channelSyncLock.RLock()
	defer channelSyncLock.RUnlock()

	if group2model2channels == nil {
		return false
	}

	if isChannelIDInList(group2model2channels[group][modelName], channelID) {
		return true
	}
	for _, name := range channelModelFallbacks(modelName) {
		if isChannelIDInList(group2model2channels[group][name], channelID) {
			return true
		}
	}
	return false
}

func IsChannelEnabledForAnyGroupModel(groups []string, modelName string, channelID int) bool {
	if len(groups) == 0 {
		return false
	}
	for _, g := range groups {
		if IsChannelEnabledForGroupModel(g, modelName, channelID) {
			return true
		}
	}
	return false
}

func isChannelEnabledForGroupModelDB(group string, modelName string, channelID int) bool {
	var count int64
	names := append([]string{modelName}, channelModelFallbacks(modelName)...)
	err := DB.Model(&Ability{}).
		Where(commonGroupCol+" = ? and model IN ? and channel_id = ? and enabled = ?", group, names, channelID, true).
		Count(&count).Error
	return err == nil && count > 0
}

func isChannelIDInList(list []int, channelID int) bool {
	for _, id := range list {
		if id == channelID {
			return true
		}
	}
	return false
}
