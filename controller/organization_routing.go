package controller

import (
	"fmt"
	"sort"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

func getPlatformRoutingOptions(c *gin.Context) {
	names := []string{}
	for g := range ratio_setting.GetGroupRatioCopy() {
		if g != "auto" && g != "" {
			names = append(names, g)
		}
	}
	sort.Strings(names)
	models, err := model.OrganizationGroupModels(names)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"groups": names, "models": models})
}

func SetPlatformOrganizationRouting(c *gin.Context) {
	id := platformOrganizationID(c)
	if id == 0 {
		return
	}
	var policy model.OrganizationRouting
	if err := c.ShouldBindJSON(&policy); err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_action", "organization.routing.update")
	c.Set("audit_category", "operation")
	c.Set("audit_target", fmt.Sprintf("organization #%d", id))
	if err := model.SetOrganizationRouting(id, c.GetInt("id"), policy); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func GetOrganizationPricing(c *gin.Context) {
	id := platformOrganizationID(c)
	if id == 0 {
		return
	}
	if _, err := organizationMember(c, id); err != nil {
		common.ApiError(c, err)
		return
	}
	org, err := model.GetOrganizationById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	names := []string{org.Group}
	for group := range service.OrganizationUsableGroups(org) {
		if group != org.Group {
			names = append(names, group)
		}
	}
	sort.Strings(names[1:])
	models, err := model.OrganizationGroupModels(names)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	type price struct {
		Name      string  `json:"name"`
		Factor    float64 `json:"factor"`
		Exclusive bool    `json:"exclusive"`
	}
	type groupPrice struct {
		Name   string  `json:"name"`
		Ratio  float64 `json:"ratio"`
		Models []price `json:"models"`
	}
	allowUnpriced := operation_setting.SelfUseModeEnabled
	if !allowUnpriced {
		settings, err := model.GetUserSetting(c.GetInt("id"), false)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		allowUnpriced = settings.AcceptUnsetRatioModel
	}
	groups := make([]groupPrice, 0, len(names))
	for _, g := range names {
		entry := groupPrice{Name: g, Ratio: service.GetUserGroupRatio(org.Group, g), Models: make([]price, 0, len(models[g]))}
		for _, name := range models[g] {
			billingName := helper.ResolveBillingModelName(name)
			if !allowUnpriced && !helper.HasModelBillingConfig(billingName) {
				continue
			}
			factor, _, exclusive := service.OrganizationModelFactor(org, g, name, billingName)
			entry.Models = append(entry.Models, price{name, factor, exclusive})
		}
		groups = append(groups, entry)
	}
	c.Header("Cache-Control", "private, no-store")
	common.ApiSuccess(c, groups)
}
