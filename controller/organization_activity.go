package controller

import (
	"errors"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Old wallet and token clients expect an array when pagination is omitted.
func organizationPage(c *gin.Context, query *gorm.DB, legacyLimit int) (*gorm.DB, *common.PageInfo, error) {
	if legacyLimit > 0 && c.Query("p") == "" && c.Query("page_size") == "" {
		return query.Limit(legacyLimit), nil, nil
	}
	page := common.GetPageQuery(c)
	if page.Page < 1 || page.Page > 100000000 || page.PageSize < 1 {
		return nil, nil, errors.New("invalid pagination")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	page.SetTotal(int(total))
	return query.Offset(page.GetStartIdx()).Limit(page.GetPageSize()), page, nil
}
func sendOrganizationPage(c *gin.Context, page *common.PageInfo, items any) {
	if page == nil {
		common.ApiSuccess(c, items)
		return
	}
	page.SetItems(items)
	common.ApiSuccess(c, page)
}

func GetOrganizationActivity(c *gin.Context) {
	org, _ := strconv.Atoi(c.Param("organization_id"))
	actor, err := organizationMember(c, org)
	if err != nil || !model.OrganizationCanManage(actor.Role) {
		common.ApiErrorMsg(c, "organization manager permission required")
		return
	}
	listOrganizationActivity(c, org)
}

func listOrganizationActivity(c *gin.Context, org int) {
	base := model.DB.Table("organization_activities AS a").Where("a.organization_id = ?", org)
	if c.GetInt("role") < common.RoleRootUser {
		base = base.Where("a.action NOT IN ?", []string{"organization_suspended", "organization_restored"})
	}
	query, page, err := organizationPage(c, base, 0)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	rows := []struct {
		model.OrganizationActivity
		ActorName  string `json:"actor_name"`
		TargetName string `json:"target_name"`
	}{}
	err = query.Select("a.*, actor.username AS actor_name, target.username AS target_name").
		Joins("LEFT JOIN users AS actor ON actor.id = a.actor_id").
		Joins("LEFT JOIN users AS target ON target.id = a.target_id AND a.action IN ?", []string{"ownership_transferred", "member_updated", "member_left", "member_removed"}).
		Order("a.id DESC").Scan(&rows).Error
	if err != nil {
		common.ApiError(c, err)
		return
	}
	sendOrganizationPage(c, page, rows)
}
