package controller

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"

	"github.com/gin-gonic/gin"
)

func filterPricingByUsableGroups(pricing []model.Pricing, usableGroup map[string]string) []model.Pricing {
	if len(pricing) == 0 {
		return pricing
	}
	if len(usableGroup) == 0 {
		return []model.Pricing{}
	}

	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		if common.StringsContains(item.EnableGroup, "all") {
			filtered = append(filtered, item)
			continue
		}
		for _, group := range item.EnableGroup {
			if _, ok := usableGroup[group]; ok {
				filtered = append(filtered, item)
				break
			}
		}
	}
	return filtered
}

func visiblePricingGroups(groups []string, usableGroup map[string]string) []string {
	if common.StringsContains(groups, "all") {
		groups = make([]string, 0, len(usableGroup))
		for group := range usableGroup {
			if ratio_setting.ContainsGroupRatio(group) {
				groups = append(groups, group)
			}
		}
		sort.Strings(groups)
		return groups
	}

	visible := make([]string, 0, len(groups))
	seen := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		if _, ok := usableGroup[group]; !ok || !ratio_setting.ContainsGroupRatio(group) {
			continue
		}
		if _, ok := seen[group]; ok {
			continue
		}
		seen[group] = struct{}{}
		visible = append(visible, group)
	}
	return visible
}

func filterVisibleGroupRatios(ratios map[string]float64, usableGroup map[string]string) map[string]float64 {
	filtered := make(map[string]float64)
	for group, ratio := range ratios {
		if _, ok := usableGroup[group]; ok {
			filtered[group] = ratio
		}
	}
	return filtered
}

func filterVisibleModelRatios(ratios map[string]map[string]float64, usableGroup map[string]string) map[string]map[string]float64 {
	filtered := make(map[string]map[string]float64)
	for group, models := range ratios {
		if _, ok := usableGroup[group]; !ok {
			continue
		}
		filtered[group] = models
	}
	return filtered
}

func filterVisibleModelRatioExpiry(expiry map[string]map[string]int64, usableGroup map[string]string) map[string]map[string]int64 {
	filtered := make(map[string]map[string]int64)
	for group, models := range expiry {
		if _, ok := usableGroup[group]; !ok {
			continue
		}
		filtered[group] = models
	}
	return filtered
}

// Public video solution listings keep the effective plugin price but omit channel identity.
func hideSolutionProvider(item *model.Pricing) {
	if item.BillingUsageSchema["credits"].PricingDisplay != "per_video_second" {
		return
	}
	item.VendorID, item.DeveloperID = 0, 0
	item.AvailableVendors = nil
	item.OwnerBy, item.VendorName, item.VendorIcon = "", "", ""
	item.DeveloperName, item.DeveloperIcon = "", ""
	for _, field := range []*string{&item.Icon, &item.Description, &item.Tags} {
		if strings.Contains(strings.ToLower(*field), "vidu") || strings.Contains(*field, "生数") {
			*field = ""
		}
	}
	item.BillingPluginVariants = slices.Clone(item.BillingPluginVariants)
	for i := range item.BillingPluginVariants {
		v := &item.BillingPluginVariants[i]
		v.PluginKey, v.PluginName, v.Icon = "option-"+strconv.Itoa(i+1), "", ""
	}
}

func publicPricingVendors(vendors []model.PricingVendor, pricing []model.Pricing) []model.PricingVendor {
	visible := map[int]bool{}
	for _, item := range pricing {
		visible[item.VendorID] = true
		visible[item.DeveloperID] = true
		for _, vendor := range item.AvailableVendors {
			visible[vendor.ID] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(vendors), func(v model.PricingVendor) bool {
		return !visible[v.ID] && (strings.Contains(strings.ToLower(v.Name+" "+v.Icon), "vidu") || strings.Contains(v.Name, "生数"))
	})
}

func GetPricing(c *gin.Context) {
	// This public endpoint also returns customer-specific prices when logged in.
	// Never let a browser or shared proxy reuse one identity's prices for another.
	c.Header("Cache-Control", "private, no-store")
	c.Writer.Header().Add("Vary", "Authorization, Cookie, New-Api-User, New-Api-Organization")
	pricing := model.GetPricing()
	userId, exists := c.Get("id")
	usableGroup := map[string]string{}
	groupRatio := ratio_setting.GetGroupRatioCopy()
	var group string
	userID := 0
	var extraGroups []string
	organization, orgPricing := common.GetContextKeyType[*model.Organization](c, constant.ContextKeyOrganizationRouting)
	if orgPricing {
		group = organization.Group
	} else if exists {
		userID = userId.(int)
		user, err := model.GetUserCache(userID)
		if err == nil {
			group = user.Group
			extraGroups = user.GetExtraGroups()
		}
	}

	for g := range groupRatio {
		if special, ok := ratio_setting.GetGroupGroupRatio(group, g); ok {
			groupRatio[g] = special
		}
	}
	autoGroups := service.GetUserAutoGroupWithExtras(group, extraGroups)
	usableGroup = service.GetUserUsableGroupsWithExtras(group, extraGroups)
	if orgPricing {
		usableGroup = service.OrganizationUsableGroups(organization)
		autoGroups = []string{}
	}
	pricing = filterPricingByUsableGroups(pricing, usableGroup)
	groupRatio = filterVisibleGroupRatios(groupRatio, usableGroup)
	modelGroupRatios := filterVisibleModelRatios(ratio_setting.GetGroupModelRatioForUser(userID), usableGroup)
	globalExpiry := ratio_setting.GetGroupModelRatioExpiry()
	modelGroupRatioExpiry := filterVisibleModelRatioExpiry(globalExpiry, usableGroup)
	if orgPricing { // Populate organization factors from the same resolver used during relay.
		modelGroupRatios = make(map[string]map[string]float64, len(groupRatio))
		for g := range groupRatio {
			modelGroupRatios[g] = map[string]float64{}
			modelGroupRatioExpiry[g] = map[string]int64{}
		}
	}
	for i := range pricing {
		billingName := ""
		if orgPricing {
			billingName = helper.ResolveBillingModelName(pricing[i].ModelName)
		}
		pricing[i].EnableGroup = visiblePricingGroups(pricing[i].EnableGroup, usableGroup)
		resolved := make(map[string]float64, len(groupRatio))
		for g, base := range groupRatio {
			resolved[g] = base
			if orgPricing {
				name := pricing[i].ModelName
				factor, matched, exclusive := service.OrganizationModelFactor(organization, g, name, billingName)
				if matched {
					modelGroupRatios[g][name] = factor
				}
				if expiry := globalExpiry[g][billingName]; !exclusive && expiry > 0 {
					modelGroupRatioExpiry[g][name] = expiry
				}
			}
			if modelRatio, ok := modelGroupRatios[g][pricing[i].ModelName]; ok {
				resolved[g] = base * modelRatio
			}
		}
		pricing[i].ModelGroupRatio = resolved
		pricing[i].RateLimits = setting.GetModelRateLimits(pricing[i].EnableGroup)
		hideSolutionProvider(&pricing[i])
	}

	c.JSON(200, gin.H{
		"success":                  true,
		"data":                     pricing,
		"vendors":                  publicPricingVendors(model.GetVendors(), pricing),
		"group_ratio":              groupRatio,
		"group_model_ratio":        modelGroupRatios,
		"group_model_ratio_expiry": modelGroupRatioExpiry,
		"usable_group":             usableGroup,
		"supported_endpoint":       model.GetSupportedEndpointMap(),
		"auto_groups":              autoGroups,
		"pricing_version":          "group-model-ratio-v1",
	})
}

func ResetModelRatio(c *gin.Context) {
	defaultStr := ratio_setting.DefaultModelRatio2JSONString()
	err := model.UpdateOption("ModelRatio", defaultStr)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	err = ratio_setting.UpdateModelRatioByJSONString(defaultStr)
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"success": true,
		"message": "重置模型倍率成功",
	})
}
