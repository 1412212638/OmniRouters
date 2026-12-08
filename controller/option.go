package controller

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/console_setting"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/gin-gonic/gin"
)

var completionRatioMetaOptionKeys = []string{
	"ModelPrice",
	"ModelRatio",
	"CompletionRatio",
	"CacheRatio",
	"CreateCacheRatio",
	"ImageRatio",
	"AudioRatio",
	"AudioCompletionRatio",
}

var pricingOptionKeys = map[string]struct{}{
	"ModelPrice":                                   {},
	"ModelRatio":                                   {},
	"CompletionRatio":                              {},
	"CacheRatio":                                   {},
	"CreateCacheRatio":                             {},
	"ImageRatio":                                   {},
	"AudioRatio":                                   {},
	"AudioCompletionRatio":                         {},
	"billing_setting.billing_mode":                 {},
	"billing_setting.billing_expr":                 {},
	billing_setting.PluginBillingExprOption:        {},
	"billing_setting.sora_per_request_pricing":     {},
	"group_ratio_setting.group_model_ratio":        {},
	"group_ratio_setting.group_model_user_ratio":   {},
	"group_ratio_setting.group_model_ratio_expiry": {},
}

func shouldRefreshPricingForOption(key string) bool {
	_, ok := pricingOptionKeys[key]
	return ok
}

func isVisiblePublicKeyOption(key string) bool {
	switch key {
	case "WaffoPancakeWebhookPublicKey", "WaffoPancakeWebhookTestKey":
		return true
	default:
		return false
	}
}

func isSensitiveOptionKey(key string) bool {
	if strings.HasPrefix(key, "real_name_verification.") && strings.HasSuffix(key, "app_code") {
		return true
	}
	return strings.HasSuffix(key, "Token") ||
		strings.HasSuffix(key, "Secret") ||
		strings.HasSuffix(key, "Key") ||
		strings.HasSuffix(key, "secret") ||
		strings.HasSuffix(key, "api_key") ||
		strings.HasSuffix(key, "private_key")
}

func normalizeOptionUpdateValue(value any) string {
	switch value.(type) {
	case bool:
		return common.Interface2String(value.(bool))
	case float64:
		return common.Interface2String(value.(float64))
	case int:
		return common.Interface2String(value.(int))
	default:
		return fmt.Sprintf("%v", value)
	}
}

func collectModelNamesFromOptionValue(raw string, modelNames map[string]struct{}) {
	if strings.TrimSpace(raw) == "" {
		return
	}

	var parsed map[string]any
	if err := common.UnmarshalJsonStr(raw, &parsed); err != nil {
		return
	}

	for modelName := range parsed {
		modelNames[modelName] = struct{}{}
	}
}

func buildCompletionRatioMetaValue(optionValues map[string]string) string {
	modelNames := make(map[string]struct{})
	for _, key := range completionRatioMetaOptionKeys {
		collectModelNamesFromOptionValue(optionValues[key], modelNames)
	}

	meta := make(map[string]ratio_setting.CompletionRatioInfo, len(modelNames))
	for modelName := range modelNames {
		meta[modelName] = ratio_setting.GetCompletionRatioInfo(modelName)
	}

	jsonBytes, err := common.Marshal(meta)
	if err != nil {
		return "{}"
	}
	return string(jsonBytes)
}

func GetOptions(c *gin.Context) {
	var options []*model.Option
	optionValues := make(map[string]string)
	common.OptionMapRWMutex.Lock()
	for k, v := range common.OptionMap {
		if k == common.SMSConfiguredOption || k == "ResendKeyConfigured" || k == service.RealNamePersonalConfiguredOption || k == service.RealNameEnterpriseConfiguredOption {
			continue
		}
		value := common.Interface2String(v)
		if isSensitiveOptionKey(k) && !isVisiblePublicKeyOption(k) {
			continue
		}
		options = append(options, &model.Option{
			Key:   k,
			Value: value,
		})
		for _, optionKey := range completionRatioMetaOptionKeys {
			if optionKey == k {
				optionValues[k] = value
				break
			}
		}
	}
	resendConfigured := strings.TrimSpace(common.Interface2String(common.OptionMap["ResendApiKey"])) != ""
	smsSealed, smsSeed := common.OptionMap[common.SMSCredentialOption], common.OptionMap[common.SMSKeyOption]
	personalAppCodeConfigured := strings.TrimSpace(common.Interface2String(common.OptionMap[service.RealNamePersonalAppCodeOption])) != ""
	enterpriseAppCodeConfigured := strings.TrimSpace(common.Interface2String(common.OptionMap[service.RealNameEnterpriseAppCodeOption])) != ""
	common.OptionMapRWMutex.Unlock()
	smsCredentials, _ := common.ResolveSMSCredentials(smsSealed, smsSeed)
	options = append(options, &model.Option{Key: common.SMSConfiguredOption, Value: strconv.FormatBool(smsCredentials.ID != "" && smsCredentials.Key != "")})
	options = append(options, &model.Option{Key: "ResendKeyConfigured", Value: strconv.FormatBool(resendConfigured)})
	options = append(options,
		&model.Option{Key: service.RealNamePersonalConfiguredOption, Value: strconv.FormatBool(personalAppCodeConfigured)},
		&model.Option{Key: service.RealNameEnterpriseConfiguredOption, Value: strconv.FormatBool(enterpriseAppCodeConfigured)},
	)
	// This value is used by the payment settings form and must reflect the
	// persisted option even if the in-memory option map was reinitialized.
	var pancakeUnitPrice model.Option
	pancakeValue := strconv.FormatFloat(setting.WaffoPancakeUnitPrice, 'f', -1, 64)
	if err := model.DB.Where(model.CommonKeyColumn()+" = ?", "WaffoPancakeUnitPrice").First(&pancakeUnitPrice).Error; err == nil && pancakeUnitPrice.Value != "" {
		pancakeValue = pancakeUnitPrice.Value
	}
	filtered := options[:0]
	for _, option := range options {
		if option.Key == "WaffoPancakeUnitPrice" {
			continue
		}
		filtered = append(filtered, option)
	}
	options = append(filtered, &model.Option{Key: "WaffoPancakeUnitPrice", Value: pancakeValue})
	options = append(options, &model.Option{
		Key:   "CompletionRatioMeta",
		Value: buildCompletionRatioMetaValue(optionValues),
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    options,
	})
	return
}

type OptionUpdateRequest struct {
	SMSSecretID  string `json:"sms_secret_id"`
	SMSSecretKey string `json:"sms_secret_key"`
	Key          string `json:"key"`
	Value        any    `json:"value"`
}

func UpdateOption(c *gin.Context) {
	var option OptionUpdateRequest
	err := common.DecodeJson(c.Request.Body, &option)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "无效的参数",
		})
		return
	}
	option.Value = normalizeOptionUpdateValue(option.Value)
	c.Set("audit_action", "option.update")
	c.Set("audit_category", "operation")
	c.Set("audit_target", option.Key)
	// Values are opt-in: arbitrary options can contain credentials or templates.
	var auditBefore string
	auditSafe := false
	switch option.Key {
	case "ModelRatio", "CompletionRatio", "ModelPrice", "GroupRatio", "ModelRequestRateLimitEnabled", "PasswordLoginEnabled", "RegisterEnabled":
		var prior model.Option
		if readErr := model.DB.Where(&model.Option{Key: option.Key}).First(&prior).Error; readErr == nil {
			auditSafe = true
			auditBefore = prior.Value
		}
	}
	switch option.Key {
	case "AuthHeroMediaURL":
		raw := strings.TrimSpace(option.Value.(string))
		if raw != "" {
			u, parseErr := url.ParseRequestURI(raw)
			if parseErr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
				common.ApiError(c, fmt.Errorf("请输入有效的 HTTP 或 HTTPS 媒体直链"))
				return
			}
		}
		option.Value = raw
	case common.SMSConfiguredOption, common.SMSCredentialOption, common.SMSKeyOption:
		common.ApiError(c, fmt.Errorf("请通过腾讯云短信设置更新凭据"))
		return
	case service.RealNameEnabledOption:
		if option.Value == "false" && service.GetRealNameConfig().Required {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "请先关闭强制实名认证服务访问开关"})
			return
		}
	case service.RealNameRequiredOption:
		if option.Value == "true" {
			cfg := service.GetRealNameConfig()
			if !cfg.Enabled || (!cfg.PersonalAvailable() && !cfg.EnterpriseAvailable()) {
				c.JSON(http.StatusOK, gin.H{"success": false, "message": "启用强制实名认证前，请先启用实名认证并配置至少一种认证方式"})
				return
			}
		}
	case service.RealNamePersonalEnabledOption:
		if option.Value == "false" {
			cfg := service.GetRealNameConfig()
			if cfg.Required && !cfg.EnterpriseAvailable() {
				c.JSON(http.StatusOK, gin.H{"success": false, "message": "强制实名认证开启时至少保留一种可用认证方式"})
				return
			}
		}
		if option.Value == "true" && !service.GetRealNameConfig().EncryptionConfigured {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "请先配置 REAL_NAME_ENCRYPTION_KEY"})
			return
		}
		if option.Value == "true" && service.GetRealNameConfig().PersonalAppCode == "" {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "请先配置个人认证 AppCode"})
			return
		}
	case service.RealNameEnterpriseEnabledOption:
		if option.Value == "false" {
			cfg := service.GetRealNameConfig()
			if cfg.Required && !cfg.PersonalAvailable() {
				c.JSON(http.StatusOK, gin.H{"success": false, "message": "强制实名认证开启时至少保留一种可用认证方式"})
				return
			}
		}
		if option.Value == "true" && !service.GetRealNameConfig().EncryptionConfigured {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "请先配置 REAL_NAME_ENCRYPTION_KEY"})
			return
		}
		if option.Value == "true" && service.GetRealNameConfig().EnterpriseAppCode == "" {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "请先配置企业认证 AppCode"})
			return
		}
	case service.RealNamePersonalAppCodeOption, service.RealNameEnterpriseAppCodeOption:
		if strings.TrimSpace(option.Value.(string)) == "" {
			cfg := service.GetRealNameConfig()
			if cfg.Required {
				if option.Key == service.RealNamePersonalAppCodeOption && cfg.PersonalEnabled && !cfg.EnterpriseAvailable() {
					c.JSON(http.StatusOK, gin.H{"success": false, "message": "强制实名认证开启时不能清空唯一可用认证方式"})
					return
				}
				if option.Key == service.RealNameEnterpriseAppCodeOption && cfg.EnterpriseEnabled && !cfg.PersonalAvailable() {
					c.JSON(http.StatusOK, gin.H{"success": false, "message": "强制实名认证开启时不能清空唯一可用认证方式"})
					return
				}
			}
		}
	case "GitHubOAuthEnabled":
		if option.Value == "true" && common.GitHubClientId == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 GitHub OAuth，请先填入 GitHub Client Id 以及 GitHub Client Secret！",
			})
			return
		}
	case "discord.enabled":
		if option.Value == "true" && system_setting.GetDiscordSettings().ClientId == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 Discord OAuth，请先填入 Discord Client Id 以及 Discord Client Secret！",
			})
			return
		}
	case "oidc.enabled":
		if option.Value == "true" && system_setting.GetOIDCSettings().ClientId == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 OIDC 登录，请先填入 OIDC Client Id 以及 OIDC Client Secret！",
			})
			return
		}
	case "theme.frontend":
		if option.Value != "default" && option.Value != "classic" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "invalid frontend theme, available values: default, classic",
			})
			return
		}
	case "theme.model_square":
		if option.Value != "catalog" && option.Value != "classic" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "invalid model square theme, available values: catalog, classic",
			})
			return
		}
	case "ReferralFirstTopUpCashbackRate":
		rate, parseErr := strconv.ParseFloat(option.Value.(string), 64)
		if parseErr != nil || math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > 100 {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "首充返现比例必须在 0 到 100 之间"})
			return
		}
	case "LinuxDOOAuthEnabled":
		if option.Value == "true" && common.LinuxDOClientId == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 LinuxDO OAuth，请先填入 LinuxDO Client Id 以及 LinuxDO Client Secret！",
			})
			return
		}
	case "EmailDomainRestrictionEnabled":
		if option.Value == "true" && len(common.EmailDomainWhitelist) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用邮箱域名限制，请先填入限制的邮箱域名！",
			})
			return
		}
	case "WeChatAuthEnabled":
		if option.Value == "true" && common.WeChatServerAddress == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用微信登录，请先填入微信登录相关配置信息！",
			})
			return
		}
	case "WeChatOfficialEnabled":
		if option.Value == "true" && (strings.TrimSpace(common.WeChatOfficialAppID) == "" || strings.TrimSpace(common.WeChatOfficialAppSecret) == "" || strings.TrimSpace(common.WeChatOfficialToken) == "") {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "无法启用官方微信公众号登录，请先填入 AppID、AppSecret 以及 Token！"})
			return
		}
	case "TurnstileCheckEnabled":
		if option.Value == "true" && common.TurnstileSiteKey == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 Turnstile 校验，请先填入 Turnstile 校验相关配置信息！",
			})

			return
		}
	case "TelegramOAuthEnabled":
		if option.Value == "true" && common.TelegramBotToken == "" {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "无法启用 Telegram OAuth，请先填入 Telegram Bot Token！",
			})
			return
		}
	case "GroupRatio":
		err = ratio_setting.CheckGroupRatio(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "group_ratio_setting.group_model_ratio":
		err = ratio_setting.CheckGroupModelRatio(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "group_ratio_setting.group_model_user_ratio":
		err = ratio_setting.CheckGroupModelUserRatio(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "group_ratio_setting.group_model_ratio_expiry":
		err = ratio_setting.CheckGroupModelRatioExpiry(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "MemberTierRules":
		err = setting.CheckMemberTierRulesJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "gemini.safety_settings":
		err = model_setting.ValidateGeminiSafetySettings(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "claude.default_max_tokens":
		err = model_setting.ValidateClaudeDefaultMaxTokens(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case operation_setting.ToolPriceOptionKey:
		err = operation_setting.ValidateToolPricesJSON(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "ImageRatio":
		err = ratio_setting.UpdateImageRatioByJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "图片倍率设置失败: " + err.Error(),
			})
			return
		}
	case "AudioRatio":
		err = ratio_setting.UpdateAudioRatioByJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "音频倍率设置失败: " + err.Error(),
			})
			return
		}
	case "AudioCompletionRatio":
		err = ratio_setting.UpdateAudioCompletionRatioByJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "音频补全倍率设置失败: " + err.Error(),
			})
			return
		}
	case "CreateCacheRatio":
		err = ratio_setting.UpdateCreateCacheRatioByJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "缓存创建倍率设置失败: " + err.Error(),
			})
			return
		}
	case "ModelRequestRateLimitGroup":
		err = setting.CheckModelRequestRateLimitGroup(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "ModelRequestRateLimitRPM", "ModelRequestRateLimitTPM", "ModelRequestRateLimitRPD":
		value, parseErr := strconv.Atoi(option.Value.(string))
		if parseErr != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "rate limit must be a non-negative integer"})
			return
		}
		if err := setting.CheckModelRequestRateLimitValue(value); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "AutomaticDisableStatusCodes":
		_, err = operation_setting.ParseHTTPStatusCodeRanges(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "AutomaticRetryStatusCodes":
		_, err = operation_setting.ParseHTTPStatusCodeRanges(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "perf_metrics_setting.excluded_status_codes":
		_, err = operation_setting.ParseHTTPStatusCodeRanges(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "cors_setting.mode":
		if err = system_setting.ValidateCORSMode(option.Value.(string)); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "cors_setting.allowed_origins":
		if err = system_setting.ValidateCORSOrigins(option.Value.(string)); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "console_setting.api_info":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "ApiInfo")
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "console_setting.announcements":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "Announcements")
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "console_setting.model_square_carousel":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "ModelSquareCarousel")
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "payment_setting.recharge_carousel":
		var carousel []map[string]interface{}
		if strings.TrimSpace(option.Value.(string)) != "" {
			if err = common.UnmarshalJsonStr(option.Value.(string), &carousel); err != nil {
				c.JSON(http.StatusOK, gin.H{"success": false, "message": "充值推广轮播配置必须是有效的 JSON 数组"})
				return
			}
		}
	case "console_setting.faq":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "FAQ")
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "console_setting.uptime_kuma_groups":
		err = console_setting.ValidateConsoleSettings(option.Value.(string), "UptimeKumaGroups")
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case "billing_setting.sora_per_request_pricing":
		err = billing_setting.ValidateSoraPerRequestPricingJSONString(option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	case billing_setting.PluginBillingExprOption:
		err = model.ValidateModelPricingOption(option.Key, option.Value.(string))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}
	}
	if option.Key == common.SMSOption {
		err = model.SaveSMSSettings(option.Value.(string), option.SMSSecretID, option.SMSSecretKey)
	} else {
		err = model.UpdateOption(option.Key, option.Value.(string))
	}
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if shouldRefreshPricingForOption(option.Key) {
		model.RefreshPricing()
	}
	if option.Key == service.RealNamePersonalAppCodeOption || option.Key == service.RealNameEnterpriseAppCodeOption {
		configuredKey := service.RealNamePersonalConfiguredOption
		if option.Key == service.RealNameEnterpriseAppCodeOption {
			configuredKey = service.RealNameEnterpriseConfiguredOption
		}
		if err := model.UpdateOption(configuredKey, strconv.FormatBool(strings.TrimSpace(option.Value.(string)) != "")); err != nil {
			common.SysLog("failed to update real-name credential status: " + err.Error())
		}
	}
	// Only record the updated option name; values may contain secrets.
	if auditSafe && len(auditBefore) <= 8192 && len(option.Value.(string)) <= 8192 {
		c.Set("audit_changes", map[string]model.AuditChange{option.Key: {Before: auditBefore, After: option.Value}})
	} else {
		c.Set("audit_changes", map[string]model.AuditChange{option.Key: {Before: "[REDACTED]", After: "[REDACTED]"}})
	}
	recordManageAudit(c, "option.update", map[string]interface{}{
		"key": option.Key,
	})
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}
