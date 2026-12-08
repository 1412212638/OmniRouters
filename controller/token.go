package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type tokenAutoGroupsInput struct {
	Set    bool
	Groups []string
}

func (input *tokenAutoGroupsInput) UnmarshalJSON(data []byte) error {
	input.Set = true
	if strings.TrimSpace(string(data)) == "null" {
		input.Groups = nil
		return nil
	}
	return common.Unmarshal(data, &input.Groups)
}

type tokenRequest struct {
	model.Token
	AutoGroups tokenAutoGroupsInput `json:"auto_groups"`
	// Pointer distinguishes an omitted update field from an explicit false.
	AllowUserQuotaQuery *bool   `json:"-"`
	OrganizationGroup   *string `json:"-"`
}

const autoRouteStrategyPrice = "price"

func validateAutoRouteStrategy(c *gin.Context, token *model.Token) bool {
	if token.Group != "auto" {
		token.AutoRouteStrategy = ""
		return true
	}
	if token.AutoRouteStrategy != "" && token.AutoRouteStrategy != autoRouteStrategyPrice {
		common.ApiErrorMsg(c, "无效的 Auto 路由策略")
		return false
	}
	return true
}

func (request *tokenRequest) UnmarshalJSON(data []byte) error {
	type tokenRequestAlias tokenRequest
	var parsed tokenRequestAlias
	if err := common.Unmarshal(data, &parsed); err != nil {
		return err
	}
	var optional struct {
		Group               *string `json:"group"`
		AllowUserQuotaQuery *bool   `json:"allow_user_quota_query"`
	}
	if err := common.Unmarshal(data, &optional); err != nil {
		return err
	}
	*request = tokenRequest(parsed)
	request.AllowUserQuotaQuery = optional.AllowUserQuotaQuery
	request.OrganizationGroup = optional.Group
	return nil
}

type tokenResponse struct {
	*model.Token
	AutoGroups      []string                   `json:"auto_groups"`
	Subscription    *tokenSubscriptionResponse `json:"subscription,omitempty"`
	EffectiveStatus string                     `json:"effective_status,omitempty"`
}

// tokenSubscriptionResponse is the read-only subscription snapshot displayed
// alongside a subscription key. It deliberately omits the user's private
// subscription routing and model-entitlement details.
type tokenSubscriptionResponse struct {
	Id              int    `json:"id"`
	PlanId          int    `json:"plan_id"`
	PlanTitle       string `json:"plan_title"`
	BillingMode     string `json:"billing_mode"`
	Status          string `json:"status"`
	StartTime       int64  `json:"start_time"`
	EndTime         int64  `json:"end_time"`
	AmountTotal     int64  `json:"amount_total"`
	AmountUsed      int64  `json:"amount_used"`
	AmountRemaining int64  `json:"amount_remaining"`
	NextResetTime   int64  `json:"next_reset_time"`
}

func maxTokenQuota() int {
	quota, err := common.WalletQuotaFromDecimalStrict(
		decimal.NewFromInt(1_000_000_000).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
	)
	if err != nil {
		return common.MaxWalletQuota
	}
	return quota
}

func buildMaskedTokenResponse(token *model.Token, subscriptionMaps ...map[int]*tokenSubscriptionResponse) *tokenResponse {
	if token == nil {
		return nil
	}
	var subscriptions map[int]*tokenSubscriptionResponse
	if len(subscriptionMaps) > 0 {
		subscriptions = subscriptionMaps[0]
	}
	maskedToken := *token
	maskedToken.Key = token.GetMaskedKey()
	autoGroups, err := token.GetAutoGroups()
	if err != nil {
		common.SysError(fmt.Sprintf("failed to parse auto groups for token %d: %v", token.Id, err))
		autoGroups = nil
	}
	if len(autoGroups) == 0 {
		autoGroups = nil
	}
	response := &tokenResponse{Token: &maskedToken, AutoGroups: autoGroups}
	if token.KeyType == model.TokenKeyTypeSubscription {
		response.Subscription = subscriptions[token.UserSubscriptionId]
		if response.Subscription == nil {
			response.EffectiveStatus = "subscription_unavailable"
		} else {
			response.EffectiveStatus = "enabled"
			if response.Subscription.Status == "cancelled" {
				response.EffectiveStatus = "subscription_cancelled"
			} else if response.Subscription.Status == "expired" ||
				(response.Subscription.EndTime > 0 && response.Subscription.EndTime <= common.GetTimestamp()) {
				response.EffectiveStatus = "subscription_expired"
			}
		}
	}
	return response
}

func buildTokenSubscriptionMap(tokens []*model.Token) map[int]*tokenSubscriptionResponse {
	ids := make([]int, 0)
	seen := make(map[int]struct{})
	owners := make(map[int]int)
	for _, token := range tokens {
		if token == nil || token.KeyType != model.TokenKeyTypeSubscription || token.UserSubscriptionId <= 0 {
			continue
		}
		if _, ok := seen[token.UserSubscriptionId]; ok {
			continue
		}
		seen[token.UserSubscriptionId] = struct{}{}
		owners[token.UserSubscriptionId] = token.UserId
		ids = append(ids, token.UserSubscriptionId)
	}
	result := make(map[int]*tokenSubscriptionResponse, len(ids))
	if len(ids) == 0 {
		return result
	}
	var subscriptions []model.UserSubscription
	if err := model.DB.Where("id IN ?", ids).Find(&subscriptions).Error; err != nil {
		common.SysError("failed to load token subscriptions: " + err.Error())
		return result
	}
	planIds := make([]int, 0, len(subscriptions))
	seenPlans := make(map[int]struct{})
	for _, subscription := range subscriptions {
		if subscription.PlanId > 0 {
			if _, ok := seenPlans[subscription.PlanId]; !ok {
				seenPlans[subscription.PlanId] = struct{}{}
				planIds = append(planIds, subscription.PlanId)
			}
		}
	}
	var plans []model.SubscriptionPlan
	if len(planIds) > 0 {
		if err := model.DB.Where("id IN ?", planIds).Find(&plans).Error; err != nil {
			common.SysError("failed to load token subscription plans: " + err.Error())
		}
	}
	planTitles := make(map[int]string, len(plans))
	for _, plan := range plans {
		planTitles[plan.Id] = plan.Title
	}
	for _, subscription := range subscriptions {
		if owner, ok := owners[subscription.Id]; !ok || owner != subscription.UserId {
			continue
		}
		remaining := subscription.AmountTotal - subscription.AmountUsed
		if remaining < 0 {
			remaining = 0
		}
		result[subscription.Id] = &tokenSubscriptionResponse{
			Id:              subscription.Id,
			PlanId:          subscription.PlanId,
			PlanTitle:       planTitles[subscription.PlanId],
			BillingMode:     subscription.BillingMode,
			Status:          subscription.Status,
			StartTime:       subscription.StartTime,
			EndTime:         subscription.EndTime,
			AmountTotal:     subscription.AmountTotal,
			AmountUsed:      subscription.AmountUsed,
			AmountRemaining: remaining,
			NextResetTime:   subscription.NextResetTime,
		}
	}
	return result
}

func buildMaskedTokenResponses(tokens []*model.Token) []*tokenResponse {
	subscriptions := buildTokenSubscriptionMap(tokens)
	maskedTokens := make([]*tokenResponse, 0, len(tokens))
	for _, token := range tokens {
		maskedTokens = append(maskedTokens, buildMaskedTokenResponse(token, subscriptions))
	}
	return maskedTokens
}

func setTokenAutoGroups(c *gin.Context, token *model.Token, groups []string) bool {
	if len(groups) == 0 {
		if err := token.SetAutoGroups(nil); err != nil {
			common.ApiError(c, err)
			return false
		}
		return true
	}

	maxCount := setting.GetMaxTokenAutoGroups()
	if len(groups) > maxCount {
		common.ApiErrorI18n(c, i18n.MsgTokenAutoGroupsTooMany, map[string]any{"Max": maxCount})
		return false
	}

	user, err := model.GetUserCache(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return false
	}
	usableGroups := service.GetUserUsableGroupsWithExtras(user.Group, user.GetExtraGroups())
	seen := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		if _, ok := seen[group]; ok {
			common.ApiErrorI18n(c, i18n.MsgTokenAutoGroupsDuplicate, map[string]any{"Group": group})
			return false
		}
		seen[group] = struct{}{}
		if !service.IsSelectableAutoGroup(usableGroups, group) {
			common.ApiErrorI18n(c, i18n.MsgTokenAutoGroupsInvalid, map[string]any{"Group": group})
			return false
		}
	}

	if err := token.SetAutoGroups(groups); err != nil {
		common.ApiError(c, err)
		return false
	}
	return true
}

func GetAllTokens(c *gin.Context) {
	userId := c.GetInt("id")
	organizationID := common.GetContextKeyInt(c, constant.ContextKeyOrganizationId)
	pageInfo := common.GetPageQuery(c)
	tokens, err := model.GetAllUserTokens(userId, pageInfo.GetStartIdx(), pageInfo.GetPageSize(), organizationID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	total, _ := model.CountUserTokens(userId, organizationID)
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(buildMaskedTokenResponses(tokens))
	common.ApiSuccess(c, pageInfo)
}

func SearchTokens(c *gin.Context) {
	userId := c.GetInt("id")
	keyword := c.Query("keyword")
	token := c.Query("token")

	pageInfo := common.GetPageQuery(c)

	tokens, total, err := model.SearchUserTokens(userId, keyword, token, pageInfo.GetStartIdx(), pageInfo.GetPageSize(), common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(buildMaskedTokenResponses(tokens))
	common.ApiSuccess(c, pageInfo)
}

func GetToken(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")
	if err != nil {
		common.ApiError(c, err)
		return
	}
	token, err := model.GetTokenByIds(id, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, buildMaskedTokenResponse(token, buildTokenSubscriptionMap([]*model.Token{token})))
}

func GetTokenAutoGroups(c *gin.Context) {
	groups := []string{}
	// Organization keys use their workspace group and have no editable Auto order.
	if common.GetContextKeyInt(c, constant.ContextKeyOrganizationId) == 0 {
		user, err := model.GetUserCache(c.GetInt("id"))
		if err != nil {
			common.ApiError(c, err)
			return
		}
		groups = service.GetUserAutoGroupWithExtras(user.Group, user.GetExtraGroups())
	}
	common.ApiSuccess(c, gin.H{
		"groups":    groups,
		"max_count": setting.GetMaxTokenAutoGroups(),
	})
}

func GetTokenKey(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")
	if err != nil {
		common.ApiError(c, err)
		return
	}
	token, err := model.GetTokenByIds(id, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_target", fmt.Sprintf("%s (#%d)", token.Name, token.Id))
	common.ApiSuccess(c, gin.H{
		"key": token.GetFullKey(),
	})
}

func GetTokenStatus(c *gin.Context) {
	tokenId := c.GetInt("token_id")
	userId := c.GetInt("id")
	token, err := model.GetTokenByIds(tokenId, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	expiredAt := token.ExpiredTime
	if expiredAt == -1 {
		expiredAt = 0
	}
	c.JSON(http.StatusOK, gin.H{
		"object":          "credit_summary",
		"total_granted":   token.RemainQuota,
		"total_used":      0, // not supported currently
		"total_available": token.RemainQuota,
		"expires_at":      expiredAt * 1000,
	})
}

func GetTokenUsage(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "No Authorization header",
		})
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Invalid Bearer token",
		})
		return
	}
	tokenKey := parts[1]

	token, err := model.GetTokenByKey(strings.TrimPrefix(tokenKey, "sk-"), false)
	if err != nil {
		common.SysError("failed to get token by key: " + err.Error())
		common.ApiErrorI18n(c, i18n.MsgTokenGetInfoFailed)
		return
	}

	expiredAt := token.ExpiredTime
	if expiredAt == -1 {
		expiredAt = 0
	}

	data := gin.H{
		"object":               "token_usage",
		"name":                 token.Name,
		"total_granted":        token.RemainQuota + token.UsedQuota,
		"total_used":           token.UsedQuota,
		"total_available":      token.RemainQuota,
		"unlimited_quota":      token.UnlimitedQuota,
		"model_limits":         token.GetModelLimitsMap(),
		"model_limits_enabled": token.ModelLimitsEnabled,
		"expires_at":           expiredAt,
	}
	if token.AllowUserQuotaQuery {
		userQuota, quotaErr := model.GetUserQuota(token.UserId, false)
		userUsedQuota := 0
		if quotaErr == nil {
			userUsedQuota, quotaErr = model.GetUserUsedQuota(token.UserId)
		}
		if quotaErr != nil {
			common.SysError(fmt.Sprintf("failed to get user quota: %s", quotaErr.Error()))
			common.ApiErrorI18n(c, i18n.MsgTokenGetInfoFailed)
			return
		}
		data["user_quota"] = gin.H{
			"total_available": userQuota,
			"total_used":      userUsedQuota,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    true,
		"message": "ok",
		"data":    data,
	})
}

func AddToken(c *gin.Context) {
	if required, err := service.RealNameRequiredForUser(c.GetInt("id")); err != nil {
		common.ApiError(c, err)
		return
	} else if required {
		common.ApiErrorMsg(c, "请先完成实名认证后再创建 API Key")
		return
	}
	request := tokenRequest{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	token := request.Token
	if organizationID := common.GetContextKeyInt(c, constant.ContextKeyOrganizationId); organizationID > 0 {
		created, err := model.CreateOrganizationToken(organizationID, c.GetInt("id"), token.Name, token.Group)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		common.ApiSuccess(c, buildMaskedTokenResponse(created))
		return
	}
	if len(token.Name) > 50 {
		common.ApiErrorI18n(c, i18n.MsgTokenNameTooLong)
		return
	}
	// 非无限额度时，检查额度值是否超出有效范围
	if !token.UnlimitedQuota {
		if token.RemainQuota < 0 {
			common.ApiErrorI18n(c, i18n.MsgTokenQuotaNegative)
			return
		}
		maxQuotaValue := maxTokenQuota()
		if token.RemainQuota > maxQuotaValue {
			common.ApiErrorI18n(c, i18n.MsgTokenQuotaExceedMax, map[string]any{"Max": maxQuotaValue})
			return
		}
	}
	// 检查用户令牌数量是否已达上限
	maxTokens := operation_setting.GetMaxUserTokens()
	count, err := model.CountUserTokens(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if int(count) >= maxTokens {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": fmt.Sprintf("已达到最大令牌数量限制 (%d)", maxTokens),
		})
		return
	}
	if !validateAutoRouteStrategy(c, &token) {
		return
	}
	if token.Group == "auto" {
		if !setTokenAutoGroups(c, &token, request.AutoGroups.Groups) {
			return
		}
	} else {
		token.CrossGroupRetry = false
		_ = token.SetAutoGroups(nil)
	}
	key, err := common.GenerateKey()
	if err != nil {
		common.ApiErrorI18n(c, i18n.MsgTokenGenerateFailed)
		common.SysLog("failed to generate token key: " + err.Error())
		return
	}
	cleanToken := model.Token{
		UserId:              c.GetInt("id"),
		Name:                token.Name,
		Key:                 key,
		CreatedTime:         common.GetTimestamp(),
		AccessedTime:        common.GetTimestamp(),
		ExpiredTime:         token.ExpiredTime,
		RemainQuota:         token.RemainQuota,
		UnlimitedQuota:      token.UnlimitedQuota,
		ModelLimitsEnabled:  token.ModelLimitsEnabled,
		ModelLimits:         token.ModelLimits,
		AllowIps:            token.AllowIps,
		Group:               token.Group,
		CrossGroupRetry:     token.CrossGroupRetry,
		AutoRouteStrategy:   token.AutoRouteStrategy,
		AutoGroups:          token.AutoGroups,
		AllowUserQuotaQuery: request.AllowUserQuotaQuery == nil || *request.AllowUserQuotaQuery,
		KeyType:             model.TokenKeyTypeGeneral,
	}
	err = cleanToken.Insert()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_target", fmt.Sprintf("%s (#%d)", cleanToken.Name, cleanToken.Id))
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func DeleteToken(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userId := c.GetInt("id")
	token, err := model.GetTokenByIds(id, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_target", fmt.Sprintf("%s (#%d)", token.Name, token.Id))
	err = model.DeleteTokenById(id, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func UpdateToken(c *gin.Context) {
	userId := c.GetInt("id")
	statusOnly := c.Query("status_only")
	request := tokenRequest{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	token := request.Token
	if len(token.Name) > 50 {
		common.ApiErrorI18n(c, i18n.MsgTokenNameTooLong)
		return
	}
	if !token.UnlimitedQuota {
		if token.RemainQuota < 0 {
			common.ApiErrorI18n(c, i18n.MsgTokenQuotaNegative)
			return
		}
		maxQuotaValue := maxTokenQuota()
		if token.RemainQuota > maxQuotaValue {
			common.ApiErrorI18n(c, i18n.MsgTokenQuotaExceedMax, map[string]any{"Max": maxQuotaValue})
			return
		}
	}
	cleanToken, err := model.GetTokenByIds(token.Id, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	original := *cleanToken
	c.Set("audit_target", fmt.Sprintf("%s (#%d)", original.Name, original.Id))
	if cleanToken.OrganizationId > 0 {
		var name *string
		if statusOnly == "" {
			name = &token.Name
		}
		var status *int
		if statusOnly != "" {
			if token.Status != common.TokenStatusEnabled && token.Status != common.TokenStatusDisabled {
				common.ApiErrorMsg(c, "invalid organization token status")
				return
			}
			status = &token.Status
		}
		var group *string
		if statusOnly == "" {
			group = request.OrganizationGroup
		}
		updated, err := model.UpdateOrganizationToken(cleanToken.OrganizationId, cleanToken.Id, userId, name, status, group)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		recordTokenAuditChanges(c, &original, updated)
		common.ApiSuccess(c, buildMaskedTokenResponse(updated))
		return
	}
	if token.Status == common.TokenStatusEnabled {
		if cleanToken.Status == common.TokenStatusExpired && cleanToken.ExpiredTime <= common.GetTimestamp() && cleanToken.ExpiredTime != -1 {
			common.ApiErrorI18n(c, i18n.MsgTokenExpiredCannotEnable)
			return
		}
		if cleanToken.Status == common.TokenStatusExhausted && cleanToken.RemainQuota <= 0 && !cleanToken.UnlimitedQuota {
			common.ApiErrorI18n(c, i18n.MsgTokenExhaustedCannotEable)
			return
		}
	}
	if cleanToken.KeyType == model.TokenKeyTypeSubscription && statusOnly == "" {
		cleanToken.Name = token.Name
		if err := cleanToken.Update(); err != nil {
			common.ApiError(c, err)
			return
		}
		recordTokenAuditChanges(c, &original, cleanToken)
		common.ApiSuccess(c, buildMaskedTokenResponse(cleanToken, buildTokenSubscriptionMap([]*model.Token{cleanToken})))
		return
	}
	if statusOnly != "" {
		cleanToken.Status = token.Status
	} else {
		// If you add more fields, please also update token.Update()
		cleanToken.Name = token.Name
		cleanToken.ExpiredTime = token.ExpiredTime
		cleanToken.RemainQuota = token.RemainQuota
		cleanToken.UnlimitedQuota = token.UnlimitedQuota
		cleanToken.ModelLimitsEnabled = token.ModelLimitsEnabled
		cleanToken.ModelLimits = token.ModelLimits
		cleanToken.AllowIps = token.AllowIps
		if request.AllowUserQuotaQuery != nil {
			cleanToken.AllowUserQuotaQuery = *request.AllowUserQuotaQuery
		}
		cleanToken.Group = token.Group
		cleanToken.AutoRouteStrategy = token.AutoRouteStrategy
		if !validateAutoRouteStrategy(c, cleanToken) {
			return
		}
		cleanToken.CrossGroupRetry = token.CrossGroupRetry
		if token.Group != "auto" {
			cleanToken.CrossGroupRetry = false
			_ = cleanToken.SetAutoGroups(nil)
		} else if request.AutoGroups.Set {
			if !setTokenAutoGroups(c, cleanToken, request.AutoGroups.Groups) {
				return
			}
		}
	}
	err = cleanToken.Update()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordTokenAuditChanges(c, &original, cleanToken)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    buildMaskedTokenResponse(cleanToken, buildTokenSubscriptionMap([]*model.Token{cleanToken})),
	})
}

// Use editable fields only. List contents and IP restrictions are redacted.
func recordTokenAuditChanges(c *gin.Context, before, after *model.Token) {
	changes := make(map[string]model.AuditChange)
	for field, change := range map[string]model.AuditChange{
		"name":                   {Before: before.Name, After: after.Name},
		"group":                  {Before: before.Group, After: after.Group},
		"status":                 {Before: before.Status, After: after.Status},
		"expired_time":           {Before: before.ExpiredTime, After: after.ExpiredTime},
		"remain_quota":           {Before: before.RemainQuota, After: after.RemainQuota},
		"unlimited_quota":        {Before: before.UnlimitedQuota, After: after.UnlimitedQuota},
		"model_limits_enabled":   {Before: before.ModelLimitsEnabled, After: after.ModelLimitsEnabled},
		"allow_user_quota_query": {Before: before.AllowUserQuotaQuery, After: after.AllowUserQuotaQuery},
		"cross_group_retry":      {Before: before.CrossGroupRetry, After: after.CrossGroupRetry},
		"auto_route_strategy":    {Before: before.AutoRouteStrategy, After: after.AutoRouteStrategy},
	} {
		if change.Before != change.After {
			changes[field] = change
		}
	}
	ipRestriction := func(token *model.Token) string {
		if token.AllowIps == nil {
			return ""
		}
		return *token.AllowIps
	}
	for field, changed := range map[string]bool{
		"model_limits": before.ModelLimits != after.ModelLimits,
		"auto_groups":  before.AutoGroups != after.AutoGroups,
		"allow_ips":    ipRestriction(before) != ipRestriction(after),
	} {
		if changed {
			changes[field] = model.AuditChange{Before: "[REDACTED]", After: "[REDACTED]"}
		}
	}
	c.Set("audit_changes", changes)
}

type TokenBatch struct {
	Ids []int `json:"ids"`
}

func DeleteTokenBatch(c *gin.Context) {
	tokenBatch := TokenBatch{}
	if err := c.ShouldBindJSON(&tokenBatch); err != nil || len(tokenBatch.Ids) == 0 {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	userId := c.GetInt("id")
	count, err := model.BatchDeleteTokens(tokenBatch.Ids, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    count,
	})
}

func GetTokenKeysBatch(c *gin.Context) {
	tokenBatch := TokenBatch{}
	if err := c.ShouldBindJSON(&tokenBatch); err != nil || len(tokenBatch.Ids) == 0 {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	if len(tokenBatch.Ids) > 100 {
		common.ApiErrorI18n(c, i18n.MsgBatchTooMany, map[string]any{"Max": 100})
		return
	}
	userId := c.GetInt("id")
	tokens, err := model.GetTokenKeysByIds(tokenBatch.Ids, userId, common.GetContextKeyInt(c, constant.ContextKeyOrganizationId))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	keysMap := make(map[int]string)
	for _, t := range tokens {
		keysMap[t.Id] = t.GetFullKey()
	}
	common.ApiSuccess(c, gin.H{"keys": keysMap})
}
