package controller

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type platformOrganization struct {
	model.Organization
	OwnerName  string `json:"owner_name"`
	MemberRole string `json:"member_role,omitempty"`
}

func platformOrganizationQuery() *gorm.DB {
	return model.DB.Table("organizations AS o").Joins("LEFT JOIN users AS owner ON owner.id = o.owner_user_id").Select("o.*, owner.username AS owner_name")
}

func ListPlatformOrganizations(c *gin.Context) {
	q := platformOrganizationQuery()
	if c.Query("user_id") != "" {
		id, err := strconv.Atoi(c.Query("user_id"))
		if err != nil || id <= 0 {
			common.ApiErrorMsg(c, "invalid user id")
			return
		}
		q = q.Joins("JOIN organization_members AS m ON m.organization_id=o.id AND m.user_id=? AND m.status=?", id, model.OrganizationMemberActive).Select("o.*, owner.username AS owner_name, m.role AS member_role")
	}
	if word := strings.TrimSpace(c.Query("search")); word != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(word) + "%"
		members := model.DB.Table("organization_members AS m").Select("m.organization_id").Joins("JOIN users AS u ON u.id=m.user_id").Where("m.status=?", model.OrganizationMemberActive)
		match := model.DB.Where("o.name LIKE ? ESCAPE '!'", pattern)
		if id, err := strconv.Atoi(word); err == nil && id > 0 {
			match = match.Or("o.id=?", id)
			members = members.Where("(u.username LIKE ? ESCAPE '!' OR m.user_id=?)", pattern, id)
		} else {
			members = members.Where("u.username LIKE ? ESCAPE '!'", pattern)
		}
		q = q.Where(match.Or("o.id IN (?)", members))
	}
	query, page, err := organizationPage(c, q, 0)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	rows := []platformOrganization{}
	if err = query.Order("o.id DESC").Scan(&rows).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	sendOrganizationPage(c, page, rows)
}

func platformOrganizationID(c *gin.Context) int {
	id, err := strconv.Atoi(c.Param("organization_id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid organization id")
		return 0
	}
	return id
}

func GetPlatformOrganization(c *gin.Context) {
	id := platformOrganizationID(c)
	if id == 0 {
		return
	}
	var org platformOrganization
	if err := platformOrganizationQuery().Where("o.id=?", id).Take(&org).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, org)
}

func SetPlatformOrganizationStatus(c *gin.Context) {
	id := platformOrganizationID(c)
	if id == 0 {
		return
	}
	var body struct {
		Suspended *bool  `json:"suspended"`
		Reason    string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Suspended == nil {
		common.ApiErrorMsg(c, "invalid organization status")
		return
	}
	action := "organization.restore"
	if *body.Suspended {
		action = "organization.suspend"
	}
	c.Set("audit_action", action)
	c.Set("audit_category", "operation")
	if err := model.SetOrganizationSuspended(id, c.GetInt("id"), *body.Suspended, body.Reason); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// Only select display fields. There is no key material in this response.
func listPlatformKeys(c *gin.Context, org, user int) {
	q := model.DB.Model(&model.Token{}).Joins("JOIN organizations AS o ON o.id=tokens.organization_id").Joins("LEFT JOIN users AS u ON u.id=tokens.user_id")
	if org > 0 {
		q = q.Where("tokens.organization_id=?", org)
	}
	if user > 0 {
		q = q.Where("tokens.user_id=?", user)
	}
	query, page, err := organizationPage(c, q, 0)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	rows := []struct {
		Id               int    `json:"id"`
		Name             string `json:"name"`
		Status           int    `json:"status"`
		UserId           int    `json:"user_id"`
		CreatorName      string `json:"creator_name"`
		OrganizationId   int    `json:"organization_id"`
		OrganizationName string `json:"organization_name"`
		Suspended        bool   `json:"suspended"`
		Group            string `json:"group"`
		AccessedTime     int64  `json:"accessed_time"`
	}{}
	err = query.Select("tokens.id, tokens.name, tokens.status, tokens." + query.Statement.Quote("group") + ", tokens.accessed_time, tokens.user_id, tokens.organization_id, u.username AS creator_name, o.name AS organization_name, o.suspended").Order("tokens.id DESC").Scan(&rows).Error
	if err != nil {
		common.ApiError(c, err)
		return
	}
	sendOrganizationPage(c, page, rows)
}

func ListPlatformOrganizationKeys(c *gin.Context) {
	user, err := strconv.Atoi(c.Query("user_id"))
	if err != nil || user <= 0 {
		common.ApiErrorMsg(c, "invalid user id")
		return
	}
	listPlatformKeys(c, 0, user)
}

func GetPlatformOrganizationSection(c *gin.Context) {
	id := platformOrganizationID(c)
	if id == 0 {
		return
	}
	switch c.Param("section") {
	case "routing-options":
		getPlatformRoutingOptions(c)
	case "members":
		q := model.DB.Model(&model.OrganizationMember{}).Joins("LEFT JOIN users AS u ON u.id=organization_members.user_id").Where("organization_members.organization_id=? AND organization_members.status=?", id, model.OrganizationMemberActive)
		query, page, err := organizationPage(c, q, 0)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		rows := []struct {
			model.OrganizationMember
			Username string `json:"username"`
		}{}
		if err = query.Select("organization_members.*, u.username").Order("organization_members.id").Scan(&rows).Error; err != nil {
			common.ApiError(c, err)
			return
		}
		sendOrganizationPage(c, page, rows)
	case "keys":
		listPlatformKeys(c, id, 0)
	case "wallet":
		listOrganizationWalletTransactions(c, id, 0)
	case "activity":
		listOrganizationActivity(c, id)
	case "logs":
		p := common.GetPageQuery(c)
		logs, total, err := model.GetOrganizationLogs(id, 0, 0, 0, 0, "", "", p.GetStartIdx(), p.GetPageSize())
		if err != nil {
			common.ApiError(c, err)
			return
		}
		p.SetTotal(int(total))
		if logs == nil {
			logs = []*model.Log{}
		}
		sendOrganizationPage(c, p, logs)
	default:
		common.ApiError(c, errors.New("unknown organization section"))
	}
}

func attachLogOrganizationNames(logs []*model.Log) {
	var unresolved []int
	for _, log := range logs {
		if log.OrganizationId == 0 && log.TokenId > 0 {
			unresolved = append(unresolved, log.TokenId)
		}
	}
	if len(unresolved) > 0 {
		var tokens []model.Token
		// Key ownership is immutable. A soft-deleted key still identifies its workspace.
		if err := model.DB.Unscoped().Select("id", "organization_id").Where("id IN ?", unresolved).Find(&tokens).Error; err == nil {
			owners := make(map[int]int, len(tokens))
			for _, token := range tokens {
				owners[token.Id] = token.OrganizationId
			}
			for _, log := range logs {
				if org, ok := owners[log.TokenId]; ok && log.OrganizationId == 0 {
					log.OrganizationId = org
					log.PersonalKey = org == 0
				}
			}
		} else {
			common.SysError("log key ownership lookup: " + err.Error())
		}
	}
	ids := map[int]string{}
	for _, log := range logs {
		if log.OrganizationId > 0 {
			ids[log.OrganizationId] = ""
		}
	}
	if len(ids) == 0 {
		return
	}
	keys := make([]int, 0, len(ids))
	for id := range ids {
		keys = append(keys, id)
	}
	var rows []model.Organization
	if err := model.DB.Select("id", "name").Where("id IN ?", keys).Find(&rows).Error; err != nil {
		common.SysError("organization log name lookup: " + err.Error())
		return
	}
	for _, row := range rows {
		ids[row.Id] = row.Name
	}
	for _, log := range logs {
		log.OrganizationName = ids[log.OrganizationId]
	}
}
