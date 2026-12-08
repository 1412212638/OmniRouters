package service

import (
	"sort"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

func GetUserUsableGroups(userGroup string) map[string]string {
	return GetUserUsableGroupsWithExtras(userGroup, nil)
}

func GetUserUsableGroupsWithExtras(userGroup string, extraGroups []string) map[string]string {
	groupsCopy := setting.GetUserUsableGroupsCopy()
	if userGroup != "" {
		specialSettings, b := ratio_setting.GetGroupRatioSetting().GroupSpecialUsableGroup.Get(userGroup)
		if b {
			// 处理特殊可用分组
			for specialGroup, desc := range specialSettings {
				if strings.HasPrefix(specialGroup, "-:") {
					// 移除分组
					groupToRemove := strings.TrimPrefix(specialGroup, "-:")
					delete(groupsCopy, groupToRemove)
				} else if strings.HasPrefix(specialGroup, "+:") {
					// 添加分组
					groupToAdd := strings.TrimPrefix(specialGroup, "+:")
					groupsCopy[groupToAdd] = desc
				} else {
					// 直接添加分组
					groupsCopy[specialGroup] = desc
				}
			}
		}
		// 如果userGroup不在UserUsableGroups中，返回UserUsableGroups + userGroup
		if _, ok := groupsCopy[userGroup]; !ok {
			groupsCopy[userGroup] = "用户分组"
		}
	}
	for _, group := range extraGroups {
		group = strings.TrimSpace(group)
		if group == "" || group == "auto" || group == userGroup {
			continue
		}
		if !ratio_setting.ContainsGroupRatio(group) {
			continue
		}
		groupsCopy[group] = setting.GetUsableGroupDescription(group)
	}
	return groupsCopy
}

func GroupInUserUsableGroups(userGroup, groupName string) bool {
	_, ok := GetUserUsableGroups(userGroup)[groupName]
	return ok
}

func GroupInUserUsableGroupsForContext(c *gin.Context, groupName string) bool {
	_, ok := GetUserUsableGroupsForContext(c)[groupName]
	return ok
}

func IsUserSelectableGroup(userGroup, groupName string) bool {
	return IsSelectableAutoGroup(GetUserUsableGroups(userGroup), groupName)
}

func IsSelectableAutoGroup(usableGroups map[string]string, groupName string) bool {
	if groupName == "" || groupName == "auto" {
		return false
	}
	_, ok := usableGroups[groupName]
	return ok && ratio_setting.ContainsGroupRatio(groupName)
}

func GetUserUsableGroupsForContext(c *gin.Context) map[string]string {
	if org, ok := common.GetContextKeyType[*model.Organization](c, constant.ContextKeyOrganizationRouting); ok {
		return OrganizationUsableGroups(org)
	}
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
	return GetUserUsableGroupsWithExtras(userGroup, getUserExtraGroupsFromContext(c))
}

// GetUserAutoGroup 根据用户分组获取自动分组设置
func GetUserAutoGroup(userGroup string) []string {
	return GetUserAutoGroupWithExtras(userGroup, nil)
}

func GetUserAutoGroupWithExtras(userGroup string, extraGroups []string) []string {
	groups := GetUserUsableGroupsWithExtras(userGroup, extraGroups)
	autoGroups := make([]string, 0)
	seen := make(map[string]struct{})
	for _, group := range setting.GetAutoGroups() {
		if !IsSelectableAutoGroup(groups, group) {
			continue
		}
		if _, ok := seen[group]; ok {
			continue
		}
		seen[group] = struct{}{}
		autoGroups = append(autoGroups, group)
	}
	return autoGroups
}

func GetUserAutoGroupForContext(c *gin.Context) []string {
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
	return GetUserAutoGroupWithExtras(userGroup, getUserExtraGroupsFromContext(c))
}

func FilterUserTokenAutoGroups(userGroup string, groups []string) []string {
	return filterUserTokenAutoGroups(userGroup, groups, nil)
}

func filterUserTokenAutoGroups(userGroup string, groups, extraGroups []string) []string {
	return filterUserTokenAutoGroupsLimit(userGroup, groups, extraGroups, setting.GetMaxTokenAutoGroups())
}

func filterUserTokenAutoGroupsLimit(userGroup string, groups, extraGroups []string, maxCount int) []string {
	if maxCount <= 0 {
		return []string{}
	}
	usableGroups := GetUserUsableGroupsWithExtras(userGroup, extraGroups)
	filtered := make([]string, 0, min(len(groups), maxCount))
	seen := make(map[string]struct{})
	for _, group := range groups {
		if !IsSelectableAutoGroup(usableGroups, group) {
			continue
		}
		if _, ok := seen[group]; ok {
			continue
		}
		seen[group] = struct{}{}
		filtered = append(filtered, group)
		if len(filtered) == maxCount {
			break
		}
	}
	return filtered
}

// GetRequestAutoGroups resolves the token-specific Auto order while applying
// the user's current base and extra-group permissions.
func GetRequestAutoGroups(c *gin.Context, userGroup string) []string {
	value, ok := common.GetContextKey(c, constant.ContextKeyTokenAutoGroups)
	if !ok {
		groups := GetUserAutoGroupWithExtras(userGroup, getUserExtraGroupsFromContext(c))
		return filterSubscriptionAllowedGroups(c, groups)
	}
	groups, ok := value.([]string)
	if !ok {
		return []string{}
	}
	maxCount := setting.GetMaxTokenAutoGroups()
	if common.GetContextKeyString(c, constant.ContextKeyTokenKeyType) == model.TokenKeyTypeSubscription {
		maxCount = len(groups)
	}
	filtered := filterUserTokenAutoGroupsLimit(userGroup, groups, getUserExtraGroupsFromContext(c), maxCount)
	return filterSubscriptionAllowedGroups(c, filtered)
}

// SortAutoGroupsByPrice orders Auto candidates for one model by the effective
// group multiplier. It is kept separate from GetRequestAutoGroups because the
// latter is also used by model-list and pricing endpoints without a model.
func SortAutoGroupsByPrice(c *gin.Context, userGroup, modelName string, groups []string) []string {
	if len(groups) < 2 || modelName == "" || c == nil ||
		common.GetContextKeyString(c, constant.ContextKeyTokenAutoRouteStrategy) != "price" {
		return groups
	}
	userID := common.GetContextKeyInt(c, constant.ContextKeyUserId)
	ordered := append([]string(nil), groups...)
	prices := make(map[string]float64, len(ordered))
	for _, group := range ordered {
		price := GetUserGroupRatio(userGroup, group)
		if modelRatio, matched, _ := ratio_setting.ResolveGroupModelRatio(group, modelName, userID); matched {
			price *= modelRatio
		}
		prices[group] = price
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		return prices[ordered[i]] < prices[ordered[j]]
	})
	return ordered
}

func filterSubscriptionAllowedGroups(c *gin.Context, groups []string) []string {
	value, ok := common.GetContextKey(c, constant.ContextKeySubscriptionAllowedGroups)
	if !ok {
		return groups
	}
	allowedGroups, ok := value.([]string)
	if !ok || len(allowedGroups) == 0 {
		return groups
	}
	allowed := make(map[string]struct{}, len(allowedGroups))
	for _, group := range allowedGroups {
		allowed[group] = struct{}{}
	}
	filtered := make([]string, 0, len(groups))
	for _, group := range groups {
		if _, ok := allowed[group]; ok {
			filtered = append(filtered, group)
		}
	}
	return filtered
}

func SubscriptionGroupAllowedForContext(c *gin.Context, group string) bool {
	value, ok := common.GetContextKey(c, constant.ContextKeySubscriptionAllowedGroups)
	if !ok {
		return true
	}
	allowedGroups, ok := value.([]string)
	if !ok || len(allowedGroups) == 0 {
		return true
	}
	for _, allowed := range allowedGroups {
		if allowed == group {
			return true
		}
	}
	return false
}

func GetGroupsEnabledModels(groups []string) []string {
	seen := make(map[string]struct{})
	models := make([]string, 0)
	for _, group := range groups {
		for _, modelName := range model.GetGroupEnabledModels(group) {
			if _, ok := seen[modelName]; ok {
				continue
			}
			seen[modelName] = struct{}{}
			models = append(models, modelName)
		}
	}
	return models
}

func getUserExtraGroupsFromContext(c *gin.Context) []string {
	value, ok := common.GetContextKey(c, constant.ContextKeyUserExtraGroups)
	if !ok {
		return nil
	}
	groups, ok := value.([]string)
	if !ok {
		return nil
	}
	return groups
}

// GetUserGroupRatio 获取用户使用某个分组的倍率
// userGroup 用户分组
// group 需要获取倍率的分组
func GetUserGroupRatio(userGroup, group string) float64 {
	ratio, ok := ratio_setting.GetGroupGroupRatio(userGroup, group)
	if ok {
		return ratio
	}
	return ratio_setting.GetGroupRatio(group)
}
