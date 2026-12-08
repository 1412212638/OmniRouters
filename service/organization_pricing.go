package service

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

func OrganizationUsableGroups(org *model.Organization) map[string]string {
	groups := map[string]string{org.Group: setting.GetUsableGroupDescription(org.Group)}
	for _, g := range org.ExtraGroups {
		if ratio_setting.ContainsGroupRatio(g) {
			groups[g] = setting.GetUsableGroupDescription(g)
		}
	}
	return groups
}

func OrganizationModelFactor(org *model.Organization, group, origin, billingName string) (factor float64, matched, exclusive bool) {
	if value, ok := org.ModelRatios[group][origin]; ok {
		return value, true, true
	}
	if value, ok := org.ModelRatios[group][billingName]; ok {
		return value, true, true
	}
	return ratio_setting.ResolveGroupModelRatio(group, billingName, 0)
}

// Use the organization policy read during authentication throughout this request.
func RequestModelFactor(c *gin.Context, orgID, userID int, group, origin, billingName string) (float64, bool, bool) {
	if orgID > 0 {
		if org, ok := common.GetContextKeyType[*model.Organization](c, constant.ContextKeyOrganizationRouting); ok && org.Id == orgID {
			factor, matched, _ := OrganizationModelFactor(org, group, origin, billingName)
			return factor, matched, false
		}
		userID = 0
	}
	return ratio_setting.ResolveGroupModelRatio(group, billingName, userID)
}
