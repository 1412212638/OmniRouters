package controller

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/console_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type PublicBillingInfo struct {
	CurrencyDisplayType       string  `json:"currency_display_type"`
	CurrencySymbol            string  `json:"currency_symbol"`
	MinimumTopup              float64 `json:"minimum_topup"`
	MinimumTopupEnabled       bool    `json:"minimum_topup_enabled"`
	RegistrationCreditEnabled bool    `json:"registration_credit_enabled"`
}

func GetPublicBillingInfo() PublicBillingInfo {
	quotaDisplayType := operation_setting.GetQuotaDisplayType()
	info := PublicBillingInfo{
		CurrencyDisplayType:       quotaDisplayType,
		CurrencySymbol:            operation_setting.GetCurrencySymbol(),
		RegistrationCreditEnabled: common.QuotaForNewUser > 0,
	}

	switch {
	case isEpayTopUpEnabled():
		info.MinimumTopup = float64(operation_setting.MinTopUp)
	case isStripeTopUpEnabled():
		info.MinimumTopup = float64(setting.StripeMinTopUp)
	case isWaffoTopUpEnabled():
		info.MinimumTopup = float64(setting.WaffoMinTopUp)
	case isWaffoPancakeTopUpEnabled():
		info.MinimumTopup = float64(setting.WaffoPancakeMinTopUp)
	}
	if info.MinimumTopup < 0 {
		info.MinimumTopup = 0
	}
	info.MinimumTopupEnabled = info.MinimumTopup > 0
	return info
}

func TestStatus(c *gin.Context) {
	err := model.PingDB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"success": false,
			"message": "数据库连接失败",
		})
		return
	}
	// 获取HTTP统计信息
	httpStats := middleware.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Server is running",
		"http_stats": httpStats,
	})
	return
}

func GetStatus(c *gin.Context) {

	cs := console_setting.GetConsoleSetting()
	passkeySetting := system_setting.PasskeySettingsSnapshot()
	twoFAEnrollmentEnabled := system_setting.TwoFAEnrollmentEnabled()
	invoicingMode := operation_setting.AccountInvoicingMode()
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()

	legalSetting := system_setting.GetLegalSettings()
	publicBilling := GetPublicBillingInfo()

	data := gin.H{
		"version":                         common.Version,
		"start_time":                      common.StartTime,
		"email_verification":              common.EmailVerificationEnabled,
		"github_oauth":                    common.GitHubOAuthEnabled,
		"github_client_id":                common.GitHubClientId,
		"discord_oauth":                   system_setting.GetDiscordSettings().Enabled,
		"discord_client_id":               system_setting.GetDiscordSettings().ClientId,
		"linuxdo_oauth":                   common.LinuxDOOAuthEnabled,
		"linuxdo_client_id":               common.LinuxDOClientId,
		"linuxdo_minimum_trust_level":     common.LinuxDOMinimumTrustLevel,
		"telegram_oauth":                  common.TelegramOAuthEnabled,
		"telegram_bot_name":               common.TelegramBotName,
		"theme":                           system_setting.GetThemeSettings().Frontend,
		"model_square_theme":              system_setting.GetThemeSettings().ModelSquare,
		"model_square_show_usage_metrics": common.OptionMap["console_setting.model_square_show_usage_metrics"] == "true" || common.OptionMap["console_setting.model_square_show_usage_metrics"] == "1",
		"system_name":                     common.SystemName,
		"logo":                            common.Logo,
		"auth_hero_media_url":             common.OptionMap["AuthHeroMediaURL"],
		"footer_html":                     common.Footer,
		"wechat_qrcode":                   common.WeChatAccountQRCodeImageURL,
		"wechat_login":                    common.WeChatAuthEnabled,
		"wechat_official_login":           common.WeChatOfficialEnabled,
		"wechat_official_name":            common.WeChatOfficialName,
		"server_address":                  system_setting.ServerAddress,
		"turnstile_check":                 common.TurnstileCheckEnabled,
		"turnstile_site_key":              common.TurnstileSiteKey,
		"docs_link":                       operation_setting.GetGeneralSetting().DocsLink,
		"quota_per_unit":                  common.QuotaPerUnit,
		// 兼容旧前端：保留 display_in_currency，同时提供新的 quota_display_type
		"display_in_currency":           operation_setting.IsCurrencyDisplay(),
		"quota_display_type":            operation_setting.GetQuotaDisplayType(),
		"custom_currency_symbol":        operation_setting.GetGeneralSetting().CustomCurrencySymbol,
		"custom_currency_exchange_rate": operation_setting.GetGeneralSetting().CustomCurrencyExchangeRate,
		"enable_batch_update":           common.BatchUpdateEnabled,
		"enable_drawing":                common.DrawingEnabled,
		"enable_task":                   common.TaskEnabled,
		"enable_data_export":            common.DataExportEnabled,
		"data_export_default_time":      common.DataExportDefaultTime,
		"default_collapse_sidebar":      common.DefaultCollapseSidebar,
		"mj_notify_enabled":             setting.MjNotifyEnabled,
		"chats":                         setting.Chats,
		"demo_site_enabled":             operation_setting.DemoSiteEnabled,
		"self_use_mode_enabled":         operation_setting.SelfUseModeEnabled,
		"register_enabled":              common.RegisterEnabled,
		"password_login_enabled":        common.PasswordLoginEnabled,
		"password_register_enabled":     common.PasswordRegisterEnabled,
		"sms_auth_enabled":              common.SMSSettingsReady(common.OptionMap[common.SMSOption]),
		"default_use_auto_group":        setting.DefaultUseAutoGroup,
		"organization_enabled":          common.OrganizationEnabled,

		"usd_exchange_rate":               operation_setting.USDExchangeRate,
		"price":                           operation_setting.Price,
		"stripe_unit_price":               setting.StripeUnitPrice,
		"public_billing":                  publicBilling,
		"invoice_profile_enabled":         common.OptionMap["payment_setting.invoice_profile_enabled"] == "true" || common.OptionMap["payment_setting.invoice_profile_enabled"] == "1",
		"account_invoicing_enabled":       invoicingMode == "enabled",
		"account_invoicing_admin_enabled": invoicingMode == "prepare" || invoicingMode == "enabled",

		// 面板启用开关
		"api_info_enabled":      cs.ApiInfoEnabled,
		"uptime_kuma_enabled":   cs.UptimeKumaEnabled,
		"announcements_enabled": cs.AnnouncementsEnabled,
		"faq_enabled":           cs.FAQEnabled,

		// 模块管理配置
		"HeaderNavModules":    common.OptionMap["HeaderNavModules"],
		"SidebarModulesAdmin": common.OptionMap["SidebarModulesAdmin"],

		"oidc_enabled":                system_setting.GetOIDCSettings().Enabled,
		"oidc_client_id":              system_setting.GetOIDCSettings().ClientId,
		"oidc_authorization_endpoint": system_setting.GetOIDCSettings().AuthorizationEndpoint,
		"oidc_display_name":           system_setting.GetOIDCSettings().GetEffectiveDisplayName(),
		"passkey_login":               passkeySetting.Enabled,
		"two_fa_enrollment_enabled":   twoFAEnrollmentEnabled,
		"passkey_display_name":        passkeySetting.RPDisplayName,
		"passkey_rp_id":               passkeySetting.EffectiveRPID(),
		"passkey_rp_ids":              passkeySetting.RelyingPartyIDs(),
		"passkey_origins":             passkeySetting.Origins,
		"passkey_allow_insecure":      passkeySetting.AllowInsecureOrigin,
		"passkey_user_verification":   passkeySetting.UserVerification,
		"passkey_attachment":          passkeySetting.AttachmentPreference,
		"setup":                       constant.Setup,
		"user_agreement_enabled":      legalSetting.UserAgreement != "",
		"privacy_policy_enabled":      legalSetting.PrivacyPolicy != "",
		"checkin_enabled":             operation_setting.GetCheckinSetting().Enabled,
	}

	// 根据启用状态注入可选内容
	if cs.ApiInfoEnabled {
		data["api_info"] = console_setting.GetApiInfo()
	}
	if cs.AnnouncementsEnabled {
		data["announcements"] = console_setting.GetAnnouncements()
	}
	if cs.ModelSquareCarousel != "" {
		var carousel []map[string]interface{}
		if err := common.UnmarshalJsonStr(cs.ModelSquareCarousel, &carousel); err == nil {
			data["model_square_carousel"] = carousel
		}
	}
	if cs.FAQEnabled {
		data["faq"] = console_setting.GetFAQ()
	}

	// Add enabled custom OAuth providers
	customProviders := oauth.GetEnabledCustomProviders()
	if len(customProviders) > 0 {
		type CustomOAuthInfo struct {
			Id                    int    `json:"id"`
			Name                  string `json:"name"`
			Slug                  string `json:"slug"`
			Icon                  string `json:"icon"`
			ClientId              string `json:"client_id"`
			AuthorizationEndpoint string `json:"authorization_endpoint"`
			Scopes                string `json:"scopes"`
		}
		providersInfo := make([]CustomOAuthInfo, 0, len(customProviders))
		for _, p := range customProviders {
			config := p.GetConfig()
			providersInfo = append(providersInfo, CustomOAuthInfo{
				Id:                    config.Id,
				Name:                  config.Name,
				Slug:                  config.Slug,
				Icon:                  config.Icon,
				ClientId:              config.ClientId,
				AuthorizationEndpoint: config.AuthorizationEndpoint,
				Scopes:                config.Scopes,
			})
		}
		data["custom_oauth_providers"] = providersInfo
	}

	if !hasPrivilegedStatusAccess(c) {
		visible := publicStatusData(data)
		if hasChatPresetAccess(c) {
			visible["chats"] = data["chats"]
			visible["server_address"] = data["server_address"]
		}
		data = visible
	}
	c.Header("Cache-Control", "private, no-store")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    data,
	})
	return
}

// TryUserAuth sets the role after full dashboard authentication. On the
// cookie-only path it copies just the ID, so also check the signed session.
func hasChatPresetAccess(c *gin.Context) bool {
	if c.GetInt("id") <= 0 {
		return false
	}
	if role := c.GetInt("role"); role != 0 {
		status, ok := c.Get("status")
		return role >= common.RoleCommonUser && (!ok || status == common.UserStatusEnabled)
	}
	if _, ok := c.Get(sessions.DefaultKey); !ok {
		return false
	}
	session := sessions.Default(c)
	role, _ := session.Get("role").(int)
	return role >= common.RoleCommonUser && session.Get("status") == common.UserStatusEnabled
}

func hasPrivilegedStatusAccess(c *gin.Context) bool {
	if role := c.GetInt("role"); role >= common.RoleAdminUser {
		status, statusOK := c.Get("status")
		return statusOK && status == common.UserStatusEnabled
	}
	if _, ok := c.Get(sessions.DefaultKey); !ok {
		return false
	}
	session := sessions.Default(c)
	role, roleOK := session.Get("role").(int)
	status, statusOK := session.Get("status").(int)
	return roleOK && statusOK && role >= common.RoleAdminUser && status == common.UserStatusEnabled
}

// publicStatusData contains only values needed to render public pages and
// authentication screens. Administrative module settings, deployment details,
// passkey trust policy, and internal pricing controls stay admin-protected.
func publicStatusData(data gin.H) gin.H {
	publicKeys := map[string]struct{}{
		"email_verification":              {},
		"github_oauth":                    {},
		"github_client_id":                {},
		"discord_oauth":                   {},
		"discord_client_id":               {},
		"linuxdo_oauth":                   {},
		"linuxdo_client_id":               {},
		"linuxdo_minimum_trust_level":     {},
		"telegram_oauth":                  {},
		"telegram_bot_name":               {},
		"theme":                           {},
		"model_square_theme":              {},
		"model_square_show_usage_metrics": {},
		"system_name":                     {},
		"logo":                            {},
		"auth_hero_media_url":             {},
		"footer_html":                     {},
		"wechat_qrcode":                   {},
		"wechat_login":                    {},
		"wechat_official_login":           {},
		"wechat_official_name":            {},
		"turnstile_check":                 {},
		"turnstile_site_key":              {},
		"docs_link":                       {},
		"quota_per_unit":                  {},
		"display_in_currency":             {},
		"quota_display_type":              {},
		"custom_currency_symbol":          {},
		"custom_currency_exchange_rate":   {},
		"usd_exchange_rate":               {},
		"price":                           {},
		"public_billing":                  {},
		"invoice_profile_enabled":         {},
		"account_invoicing_enabled":       {},
		"account_invoicing_admin_enabled": {},
		"demo_site_enabled":               {},
		"self_use_mode_enabled":           {},
		"register_enabled":                {},
		"password_login_enabled":          {},
		"password_register_enabled":       {},
		"sms_auth_enabled":                {},
		"default_use_auto_group":          {},
		"organization_enabled":            {},
		"api_info_enabled":                {},
		"uptime_kuma_enabled":             {},
		"announcements_enabled":           {},
		"faq_enabled":                     {},
		"HeaderNavModules":                {},
		"SidebarModulesAdmin":             {},
		"oidc_enabled":                    {},
		"oidc_client_id":                  {},
		"oidc_authorization_endpoint":     {},
		"oidc_display_name":               {},
		"passkey_login":                   {},
		"passkey_display_name":            {},
		"passkey_rp_id":                   {},
		"setup":                           {},
		"user_agreement_enabled":          {},
		"privacy_policy_enabled":          {},
		"checkin_enabled":                 {},
		"custom_oauth_providers":          {},
		"api_info":                        {},
		"announcements":                   {},
		"model_square_carousel":           {},
		"faq":                             {},
	}

	public := make(gin.H, len(publicKeys))
	for key := range publicKeys {
		if value, ok := data[key]; ok {
			public[key] = value
		}
	}
	return public
}

func GetNotice(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	notice := common.OptionMap["Notice"]
	common.OptionMapRWMutex.RUnlock()
	serveRevalidatedJSON(c, notice)
}

func GetAbout(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	about := common.OptionMap["About"]
	common.OptionMapRWMutex.RUnlock()
	serveRevalidatedJSON(c, about)
}

func GetUserAgreement(c *gin.Context) {
	serveRevalidatedJSON(c, system_setting.GetLegalSettings().UserAgreement)
}

func GetPrivacyPolicy(c *gin.Context) {
	serveRevalidatedJSON(c, system_setting.GetLegalSettings().PrivacyPolicy)
}

func GetMidjourney(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["Midjourney"],
	})
	return
}

func GetHomePageContent(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	homePageContent := common.OptionMap["HomePageContent"]
	common.OptionMapRWMutex.RUnlock()
	serveRevalidatedJSON(c, homePageContent)
}

func SendEmailVerification(c *gin.Context) {
	email := model.NormalizeEmail(c.Query("email"))
	if err := common.Validate.Var(email, "required,email"); err != nil {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的邮箱地址",
		})
		return
	}
	localPart := parts[0]
	domainPart := parts[1]
	if common.EmailDomainRestrictionEnabled {
		allowed := false
		for _, domain := range common.EmailDomainWhitelist {
			if domainPart == domain {
				allowed = true
				break
			}
		}
		if !allowed {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "The administrator has enabled the email domain name whitelist, and your email address is not allowed due to special symbols or it's not in the whitelist.",
			})
			return
		}
	}
	if common.EmailAliasRestrictionEnabled {
		containsSpecialSymbols := strings.Contains(localPart, "+") || strings.Contains(localPart, ".")
		if containsSpecialSymbols {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "管理员已启用邮箱地址别名限制，您的邮箱地址由于包含特殊符号而被拒绝。",
			})
			return
		}
	}

	if model.IsEmailAlreadyTaken(email) {
		common.ApiErrorI18n(c, i18n.MsgUserEmailAlreadyTaken)
		return
	}
	code := common.GenerateVerificationCode(6)
	common.RegisterVerificationCodeWithKey(email, code, common.EmailVerificationPurpose)
	subject, content := common.BuildEmailVerificationMail(common.SystemName, code, common.VerificationValidMinutes)
	err := common.SendEmail(subject, email, content)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

func SendPasswordResetEmail(c *gin.Context) {
	email := model.NormalizeEmail(c.Query("email"))
	if err := common.Validate.Var(email, "required,email"); err != nil {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	user, err := model.GetUniqueUserByEmail(email)
	switch {
	case err == nil && model.NormalizeEmail(user.Email) == email:
		code := common.GenerateVerificationCode(0)
		common.RegisterVerificationCodeWithKey(email, code, common.PasswordResetPurpose)
		query := url.Values{"email": {email}, "token": {code}}
		link := strings.TrimRight(system_setting.ServerAddress, "/") + "/user/reset?" + query.Encode()
		subject, content := common.BuildPasswordResetMail(common.SystemName, link, common.VerificationValidMinutes)
		if err := common.SendEmail(subject, strings.TrimSpace(user.Email), content); err != nil {
			// A later request may have issued another code before delivery failed.
			common.ConsumeCodeWithKey(email, code, common.PasswordResetPurpose)
			logger.LogError(c.Request.Context(), fmt.Sprintf("failed to send password reset email to %s: %s", email, err.Error()))
		}
	case err != nil && !errors.Is(err, model.ErrEmailNotFound):
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("skip password reset email for %s: %s", email, err.Error()))
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

type PasswordResetRequest struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

func ResetPassword(c *gin.Context) {
	var req PasswordResetRequest
	err := common.DecodeJson(c.Request.Body, &req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req.Email = model.NormalizeEmail(req.Email)
	if req.Email == "" || req.Token == "" {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	if !common.ConsumeCodeWithKey(req.Email, req.Token, common.PasswordResetPurpose) {
		common.ApiErrorI18n(c, i18n.MsgUserPasswordResetLinkInvalid)
		return
	}
	password := common.GenerateVerificationCode(12)
	err = model.ResetUserPasswordByEmail(req.Email, password)
	if err != nil {
		if errors.Is(err, model.ErrEmailNotFound) || errors.Is(err, model.ErrEmailAmbiguous) {
			common.ApiErrorI18n(c, i18n.MsgUserPasswordResetLinkInvalid)
			return
		}
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    password,
	})
	return
}
