package middleware

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/QuantumNous/new-api/setting/ratio_setting"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const authIdentityContextKey = "auth_identity"

// GetAuthIdentity returns a dashboard session identity. PAT-authenticated
// requests intentionally have no SessionID and cannot manage browser sessions.
func GetAuthIdentity(c *gin.Context) (service.AuthIdentity, bool) {
	value, ok := c.Get(authIdentityContextKey)
	if !ok {
		return service.AuthIdentity{}, false
	}
	identity, ok := value.(service.AuthIdentity)
	return identity, ok
}

func validUserInfo(username string, role int) bool {
	// check username is empty
	if strings.TrimSpace(username) == "" {
		return false
	}
	if !common.IsValidateRole(role) {
		return false
	}
	return true
}

func authHelper(c *gin.Context, minRole int) {
	session := sessions.Default(c)
	username := session.Get("username")
	role := session.Get("role")
	id := session.Get("id")
	status := session.Get("status")
	userGroup := session.Get("group")
	useAccessToken := false
	scopedTokenID := 0
	// A presented scoped credential must keep its constraints even if the
	// client also carries an old dashboard cookie.
	rawPanelToken := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(rawPanelToken) > 7 && strings.EqualFold(rawPanelToken[:7], "Bearer ") {
		rawPanelToken = strings.TrimSpace(rawPanelToken[7:])
	}
	if strings.HasPrefix(rawPanelToken, model.AccessTokenPrefix) {
		token, err := model.FindUserAccessTokenByHash(model.AccessTokenFingerprint(rawPanelToken))
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"success": false, "message": "Authentication unavailable"})
			return
		}
		if token == nil || token.Expired(common.GetTimestamp()) {
			c.AbortWithStatusJSON(401, gin.H{"success": false, "message": "Access token is invalid or expired"})
			return
		}
		user, err := model.GetUserById(token.UserId, false)
		if err != nil || user.Status != common.UserStatusEnabled {
			c.AbortWithStatusJSON(401, gin.H{"success": false, "message": "Account unavailable"})
			return
		}
		c.Set("audit_token_ref", token.TokenHash)
		c.Set("use_access_token", true)
		c.Set("id", user.Id)
		c.Set("username", user.Username)
		scope := service.PanelRouteScope(c.Request.Method, c.FullPath())
		if scope == "" || !slices.Contains(token.GetScopes(), scope) || strings.TrimSpace(c.GetHeader("New-Api-Organization")) != "" {
			c.AbortWithStatusJSON(403, gin.H{"success": false, "message": "Access token does not grant this operation"})
			return
		}
		username, role, id, status, userGroup = user.Username, user.Role, user.Id, user.Status, user.Group
		useAccessToken = true
		scopedTokenID = token.Id
	}
	if username == nil {
		// Check access token
		accessToken := c.Request.Header.Get("Authorization")
		if accessToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": common.TranslateMessage(c, i18n.MsgAuthNotLoggedIn),
			})
			c.Abort()
			return
		}
		rawBearer := strings.TrimSpace(accessToken)
		if strings.HasPrefix(rawBearer, "Bearer ") || strings.HasPrefix(rawBearer, "bearer ") {
			rawBearer = strings.TrimSpace(rawBearer[7:])
		}
		if identity, internal, tokenErr := service.ParseDashboardAccessToken(rawBearer); internal {
			if tokenErr != nil {
				writeDashboardAuthFailure(c, tokenErr)
				return
			}
			var user *model.User
			var loginSession *model.UserSession
			authErr := model.DB.Transaction(func(tx *gorm.DB) error {
				var err error
				user, loginSession, err = model.ResolveAuthSessionWithTx(tx, identity)
				return err
			})
			if authErr != nil {
				writeDashboardAuthFailure(c, authErr)
				return
			}
			if !validUserInfo(user.Username, user.Role) {
				writeDashboardAuthFailure(c, service.ErrAuthTokenInvalid)
				return
			}
			username, role, id, status = user.Username, user.Role, user.Id, user.Status
			userGroup = user.Group
			c.Set("auth_identity", identity)
			if loginSession.ImpersonatorID > 0 {
				c.Set("audit_impersonator_id", loginSession.ImpersonatorID)
			}
			useAccessToken = true
		} else {
			user, authErr := model.ValidateAccessToken(accessToken)
			if authErr != nil {
				if errors.Is(authErr, model.ErrDatabase) {
					common.SysLog("ValidateAccessToken database error: " + authErr.Error())
					c.JSON(http.StatusInternalServerError, gin.H{
						"success": false,
						"message": common.TranslateMessage(c, i18n.MsgDatabaseError),
					})
				} else {
					c.JSON(http.StatusOK, gin.H{
						"success": false,
						"message": common.TranslateMessage(c, i18n.MsgAuthAccessTokenInvalid),
					})
				}
				c.Abort()
				return
			}
			if user != nil && user.Username != "" {
				if !validUserInfo(user.Username, user.Role) {
					c.JSON(http.StatusOK, gin.H{
						"success": false,
						"message": common.TranslateMessage(c, i18n.MsgAuthUserInfoInvalid),
					})
					c.Abort()
					return
				}
				// Token is valid
				username = user.Username
				role = user.Role
				id = user.Id
				status = user.Status
				useAccessToken = true
			} else {
				c.JSON(http.StatusOK, gin.H{
					"success": false,
					"message": common.TranslateMessage(c, i18n.MsgAuthAccessTokenInvalid),
				})
				c.Abort()
				return
			}
		}
	}
	// get header New-Api-User
	apiUserIdStr := c.Request.Header.Get("New-Api-User")
	if apiUserIdStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthUserIdNotProvided),
		})
		c.Abort()
		return
	}
	apiUserId, err := strconv.Atoi(apiUserIdStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthUserIdFormatError),
		})
		c.Abort()
		return

	}
	if id != apiUserId {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthUserIdMismatch),
		})
		c.Abort()
		return
	}
	if status.(int) == common.UserStatusDisabled {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthUserBanned),
		})
		c.Abort()
		return
	}
	if role.(int) < minRole {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthInsufficientPrivilege),
		})
		c.Abort()
		return
	}
	if !validUserInfo(username.(string), role.(int)) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthUserInfoInvalid),
		})
		c.Abort()
		return
	}
	// 防止不同newapi版本冲突，导致数据不通用
	c.Header("Auth-Version", "864b7076dbcd0a3c01b5520316720ebf")
	c.Set("username", username)
	c.Set("role", role)
	c.Set("id", id)
	c.Set("group", userGroup)
	c.Set("user_group", userGroup)
	c.Set("use_access_token", useAccessToken)
	if err := setupDashboardOrganizationContext(c); err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": err.Error(),
		})
		c.Abort()
		return
	}

	// 管理/root 写操作审计兜底：内聚在鉴权链路里，保证任何经过 AdminAuth/RootAuth
	// 的写接口都会自动留痕（无需在路由上单独挂审计中间件，避免漏挂）。
	// handler 内手动埋点者会设置 ContextKeyAuditLogged，finishAdminAudit 据此跳过。
	if scopedTokenID > 0 {
		if err := model.TouchUserAccessToken(scopedTokenID, c.ClientIP(), common.GetTimestamp()); err != nil {
			common.SysError("panel token activity update failed")
		}
	}
	var auditWriter *auditResponseWriter
	if minRole >= common.RoleAdminUser {
		auditWriter = beginAdminAudit(c)
	}

	c.Next()

	finishAdminAudit(c, auditWriter)
}

// setupDashboardOrganizationContext binds the optional workspace header to the
// authenticated dashboard user. API-token requests derive this context from
// the token itself in SetupContextForToken; dashboard requests must prove
// active membership before any workspace-scoped controller runs.
func setupDashboardOrganizationContext(c *gin.Context) error {
	// Account/profile/authentication and administrator configuration endpoints
	// always remain personal/global. Only these dashboard data APIs consume the
	// workspace selection; organization-management routes validate their path ID.
	path := strings.TrimSuffix(c.Request.URL.Path, "/")
	workspaceScoped := strings.HasPrefix(path, "/api/token") ||
		path == "/api/pricing" || path == "/api/user/models" || path == "/api/user/self/groups" ||
		path == "/api/log/self" || path == "/api/log/self/stat" ||
		path == "/api/data/self" || path == "/api/data/flow/self" ||
		strings.HasPrefix(path, "/api/task/") || path == "/api/mj/self" ||
		path == "/api/user/pay" || path == "/api/user/stripe/pay" ||
		path == "/api/user/creem/pay" || path == "/api/user/waffo/pay" ||
		path == "/api/user/waffo-pancake/pay" || path == "/api/user/amount" ||
		path == "/api/user/stripe/amount" || path == "/api/user/waffo/amount" ||
		path == "/api/user/waffo-pancake/amount" || path == "/api/user/topup/self"
	if !workspaceScoped {
		return nil
	}
	header := strings.TrimSpace(c.GetHeader("New-Api-Organization"))
	if header == "" {
		common.SetContextKey(c, constant.ContextKeyOrganizationId, 0)
		common.SetContextKey(c, constant.ContextKeyOrganizationUsagePeriod, "")
		return nil
	}
	organizationID, err := strconv.Atoi(header)
	if err != nil || organizationID <= 0 {
		return errors.New("invalid organization workspace")
	}
	if !common.OrganizationEnabled {
		return errors.New("organization feature is disabled")
	}
	userID := c.GetInt("id")
	membership, err := model.GetOrganizationMember(organizationID, userID)
	if err != nil || membership.Status != model.OrganizationMemberActive {
		return errors.New("organization membership is unavailable")
	}
	organization, err := model.GetActiveOrganizationById(organizationID)
	if err != nil {
		return errors.New("organization is unavailable")
	}
	common.SetContextKey(c, constant.ContextKeyOrganizationRouting, organization)
	common.SetContextKey(c, constant.ContextKeyOrganizationId, organizationID)
	common.SetContextKey(c, constant.ContextKeyOrganizationUsagePeriod, model.CurrentOrganizationUsagePeriod())
	return nil
}

func writeDashboardAuthFailure(c *gin.Context, err error) {
	if errors.Is(err, model.ErrDatabase) || errors.Is(err, gorm.ErrInvalidDB) {
		common.SysLog("dashboard session validation database error: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": common.TranslateMessage(c, i18n.MsgDatabaseError)})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": common.TranslateMessage(c, i18n.MsgAuthAccessTokenInvalid)})
	}
	c.Abort()
}

// GetSessionAuthIdentity returns only identities backed by a live dashboard
// session. PAT-authenticated requests intentionally fail this check.
func GetSessionAuthIdentity(c *gin.Context) (service.AuthIdentity, bool) {
	identity, ok := GetAuthIdentity(c)
	if !ok {
		identity = service.AuthIdentity{
			UserID:          c.GetInt("id"),
			SessionID:       c.GetString("session_id"),
			UserAuthVersion: c.GetInt64("auth_version"),
			SessionVersion:  c.GetInt64("session_version"),
		}
	}
	if identity.UserID <= 0 || identity.SessionID == "" || identity.UserAuthVersion <= 0 || identity.SessionVersion <= 0 {
		return service.AuthIdentity{}, false
	}
	return identity, true
}

func TryUserAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		// Public dashboard endpoints still need the current user's identity for
		// personalized data. Reuse full authentication (including session/version
		// checks) when a login token is supplied; invalid tokens must not silently
		// fall back to anonymous pricing or bypass the client's refresh flow.
		if strings.TrimSpace(c.GetHeader("Authorization")) != "" || (c.Request.URL.Path == "/api/pricing" && strings.TrimSpace(c.GetHeader("New-Api-Organization")) != "") {
			UserAuth()(c)
			return
		}
		session := sessions.Default(c)
		id := session.Get("id")
		if id != nil {
			c.Set("id", id)
		}
		c.Next()
	}
}

func UserAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHelper(c, common.RoleCommonUser)
	}
}

func AdminAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHelper(c, common.RoleAdminUser)
	}
}

func RootAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHelper(c, common.RoleRootUser)
	}
}

func RequirePermission(permission authz.Permission) func(c *gin.Context) {
	return func(c *gin.Context) {
		role := c.GetInt("role")
		userID := c.GetInt("id")
		if authz.Can(userID, role, permission) {
			c.Next()
			return
		}
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": common.TranslateMessage(c, i18n.MsgAuthInsufficientPrivilege),
		})
		c.Abort()
	}
}

func WssAuth(c *gin.Context) {

}

// TokenOrUserAuth allows either session-based user auth or API token auth.
// Used for endpoints that need to be accessible from both the dashboard and API clients.
func TokenOrUserAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		// Try session auth first (dashboard users)
		session := sessions.Default(c)
		if id := session.Get("id"); id != nil {
			if status, ok := session.Get("status").(int); ok && status == common.UserStatusEnabled {
				c.Set("id", id)
				c.Next()
				return
			}
		}
		// Fall back to token auth (API clients)
		TokenAuth()(c)
	}
}

// TokenAuthReadOnly 宽松版本的令牌认证中间件，用于只读查询接口。
// 只验证令牌 key 是否存在，不检查过期时间和额度；已禁用令牌会被拒绝。
// 仍然检查令牌 IP 白名单和用户是否被封禁。
func TokenAuthReadOnly() func(c *gin.Context) {
	return func(c *gin.Context) {
		key := c.Request.Header.Get("Authorization")
		if key == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": common.TranslateMessage(c, i18n.MsgTokenNotProvided),
			})
			c.Abort()
			return
		}
		if strings.HasPrefix(key, "Bearer ") || strings.HasPrefix(key, "bearer ") {
			key = strings.TrimSpace(key[7:])
		}
		key = strings.TrimPrefix(key, "sk-")
		parts := strings.Split(key, "-")
		key = parts[0]

		token, err := model.GetTokenByKey(key, false)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"message": common.TranslateMessage(c, i18n.MsgTokenInvalid),
				})
			} else {
				common.SysLog("TokenAuthReadOnly GetTokenByKey database error: " + err.Error())
				c.JSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"message": common.TranslateMessage(c, i18n.MsgDatabaseError),
				})
			}
			c.Abort()
			return
		}

		// TokenAuthReadOnly must keep allowing other token states to query read-only
		// data, such as token usage logs; only explicitly disabled tokens are denied.
		if token.Status == common.TokenStatusDisabled {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": common.TranslateMessage(c, i18n.MsgTokenStatusUnavailable),
			})
			c.Abort()
			return
		}
		if allowIps := token.GetIpLimits(); len(allowIps) > 0 {
			ip := net.ParseIP(c.ClientIP())
			if ip == nil || !common.IsIpInCIDRList(ip, allowIps) {
				c.JSON(http.StatusForbidden, gin.H{
					"success": false,
					"message": common.TranslateMessage(c, i18n.MsgAuthTokenIPNotAllowed),
				})
				c.Abort()
				return
			}
		}

		userCache, err := model.GetUserCache(token.UserId)
		if err != nil {
			common.SysLog(fmt.Sprintf("TokenAuthReadOnly GetUserCache error for user %d: %v", token.UserId, err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": common.TranslateMessage(c, i18n.MsgDatabaseError),
			})
			c.Abort()
			return
		}
		if userCache.Status != common.UserStatusEnabled {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": common.TranslateMessage(c, i18n.MsgAuthUserBanned),
			})
			c.Abort()
			return
		}
		if required, checkErr := service.RealNameRequiredForUser(token.UserId); checkErr != nil {
			common.SysLog(fmt.Sprintf("real-name read-only gate check failed for user %d: %v", token.UserId, checkErr))
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": common.TranslateMessage(c, i18n.MsgDatabaseError)})
			c.Abort()
			return
		} else if required {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "请先完成实名认证后再使用平台服务"})
			c.Abort()
			return
		}

		if err := SetupContextForToken(c, token); err != nil {
			abortWithOpenAiMessage(c, http.StatusForbidden, err.Error(), types.ErrorCodeAccessDenied)
			return
		}
		c.Next()
	}
}

func TokenAuth() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 先检测是否为ws
		if c.Request.Header.Get("Sec-WebSocket-Protocol") != "" {
			// Sec-WebSocket-Protocol: realtime, openai-insecure-api-key.sk-xxx, openai-beta.realtime-v1
			// read sk from Sec-WebSocket-Protocol
			key := c.Request.Header.Get("Sec-WebSocket-Protocol")
			parts := strings.Split(key, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "openai-insecure-api-key") {
					key = strings.TrimPrefix(part, "openai-insecure-api-key.")
					break
				}
			}
			c.Request.Header.Set("Authorization", "Bearer "+key)
		}
		// 检查path包含/v1/messages 或 /v1/models
		if strings.Contains(c.Request.URL.Path, "/v1/messages") || strings.Contains(c.Request.URL.Path, "/v1/models") {
			anthropicKey := c.Request.Header.Get("x-api-key")
			if anthropicKey != "" {
				c.Request.Header.Set("Authorization", "Bearer "+anthropicKey)
			}
		}
		// gemini api 从query中获取key
		if c.Request.URL.Path == "/v1/models" ||
			strings.HasPrefix(c.Request.URL.Path, "/v1beta/models") ||
			strings.HasPrefix(c.Request.URL.Path, "/v1beta/openai/models") ||
			strings.HasPrefix(c.Request.URL.Path, "/v1/models/") {
			skKey := c.Query("key")
			if skKey != "" {
				c.Request.Header.Set("Authorization", "Bearer "+skKey)
			}
			// 从x-goog-api-key header中获取key
			xGoogKey := c.Request.Header.Get("x-goog-api-key")
			if xGoogKey != "" {
				c.Request.Header.Set("Authorization", "Bearer "+xGoogKey)
			}
		}
		key := c.Request.Header.Get("Authorization")
		parts := make([]string, 0)
		if strings.HasPrefix(key, "Bearer ") || strings.HasPrefix(key, "bearer ") {
			key = strings.TrimSpace(key[7:])
		}
		if key == "" || key == "midjourney-proxy" {
			key = c.Request.Header.Get("mj-api-secret")
			if strings.HasPrefix(key, "Bearer ") || strings.HasPrefix(key, "bearer ") {
				key = strings.TrimSpace(key[7:])
			}
			key = strings.TrimPrefix(key, "sk-")
			parts = strings.Split(key, "-")
			key = parts[0]
		} else {
			key = strings.TrimPrefix(key, "sk-")
			parts = strings.Split(key, "-")
			key = parts[0]
		}
		token, err := model.ValidateUserToken(key)
		if token != nil {
			id := c.GetInt("id")
			if id == 0 {
				c.Set("id", token.UserId)
			}
		}
		if err != nil {
			if errors.Is(err, model.ErrDatabase) {
				common.SysLog("TokenAuth ValidateUserToken database error: " + err.Error())
				abortWithOpenAiMessage(c, http.StatusInternalServerError,
					common.TranslateMessage(c, i18n.MsgDatabaseError))
			} else {
				abortWithOpenAiMessage(c, http.StatusUnauthorized,
					common.TranslateMessage(c, i18n.MsgTokenInvalid))
			}
			return
		}

		allowIps := token.GetIpLimits()
		if len(allowIps) > 0 {
			clientIp := c.ClientIP()
			logger.LogDebug(c, "Token has IP restrictions, checking client IP %s", clientIp)
			ip := net.ParseIP(clientIp)
			if ip == nil {
				abortWithOpenAiMessage(c, http.StatusForbidden, "无法解析客户端 IP 地址")
				return
			}
			if common.IsIpInCIDRList(ip, allowIps) == false {
				abortWithOpenAiMessage(c, http.StatusForbidden, "您的 IP 不在令牌允许访问的列表中", types.ErrorCodeAccessDenied)
				return
			}
			logger.LogDebug(c, "Client IP %s passed the token IP restrictions check", clientIp)
		}

		userCache, err := model.GetUserCache(token.UserId)
		if err != nil {
			common.SysLog(fmt.Sprintf("TokenAuth GetUserCache error for user %d: %v", token.UserId, err))
			abortWithOpenAiMessage(c, http.StatusInternalServerError,
				common.TranslateMessage(c, i18n.MsgDatabaseError))
			return
		}
		userEnabled := userCache.Status == common.UserStatusEnabled
		if !userEnabled {
			abortWithOpenAiMessage(c, http.StatusForbidden, common.TranslateMessage(c, i18n.MsgAuthUserBanned))
			return
		}
		if required, checkErr := service.RealNameRequiredForUser(token.UserId); checkErr != nil {
			common.SysLog(fmt.Sprintf("real-name gate check failed for user %d: %v", token.UserId, checkErr))
			abortWithOpenAiMessage(c, http.StatusInternalServerError, common.TranslateMessage(c, i18n.MsgDatabaseError))
			return
		} else if required {
			abortWithOpenAiMessage(c, http.StatusForbidden, "请先完成实名认证后再使用平台服务")
			return
		}

		userCache.WriteContext(c)
		if err := SetupContextForToken(c, token, parts...); err != nil {
			if !c.IsAborted() {
				abortWithOpenAiMessage(c, http.StatusForbidden, err.Error(), types.ErrorCodeAccessDenied)
			}
			return
		}

		userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
		tokenGroup := token.Group
		if tokenGroup != "" {
			if tokenGroup != "auto" {
				// check common.UserUsableGroups[userGroup]
				if _, ok := service.GetUserUsableGroupsForContext(c)[tokenGroup]; !ok {
					abortWithOpenAiMessage(c, http.StatusForbidden, fmt.Sprintf("无权访问 %s 分组", tokenGroup))
					return
				}
				// check group in common.GroupRatio
				if !ratio_setting.ContainsGroupRatio(tokenGroup) {
					abortWithOpenAiMessage(c, http.StatusForbidden, fmt.Sprintf("分组 %s 已被弃用", tokenGroup))
					return
				}
			}
			userGroup = tokenGroup
		}
		common.SetContextKey(c, constant.ContextKeyUsingGroup, userGroup)

		c.Next()
	}
}

func SetupContextForToken(c *gin.Context, token *model.Token, parts ...string) error {
	if token == nil {
		return fmt.Errorf("token is nil")
	}
	c.Set("id", token.UserId)
	c.Set("token_id", token.Id)
	c.Set("token_key", token.Key)
	c.Set("token_name", token.Name)
	c.Set("token_unlimited_quota", token.UnlimitedQuota)
	c.Set("token_key_type", token.KeyType)
	common.SetContextKey(c, constant.ContextKeyTokenKeyType, token.KeyType)
	common.SetContextKey(c, constant.ContextKeySubscriptionId, token.UserSubscriptionId)
	common.SetContextKey(c, constant.ContextKeySubscriptionBillingMode, token.SubscriptionBillingMode)
	common.SetContextKey(c, constant.ContextKeySubscriptionAllowedModels, []string(token.SubscriptionAllowedModels))
	common.SetContextKey(c, constant.ContextKeySubscriptionAllowedGroups, []string(token.SubscriptionAllowedGroups))
	common.SetContextKey(c, constant.ContextKeyOrganizationId, token.OrganizationId)
	if token.OrganizationId > 0 {
		if !common.OrganizationEnabled {
			return fmt.Errorf("organization workspaces are disabled")
		}
		if token.KeyType != "" && token.KeyType != model.TokenKeyTypeGeneral {
			return fmt.Errorf("organization key cannot use a personal subscription")
		}
		organization, err := model.GetActiveOrganizationById(token.OrganizationId)
		if err != nil {
			return fmt.Errorf("organization is unavailable: %w", err)
		}
		member, err := model.GetOrganizationMember(token.OrganizationId, token.UserId)
		if err != nil || member.Status != model.OrganizationMemberActive {
			return fmt.Errorf("organization membership is unavailable")
		}
		common.SetContextKey(c, constant.ContextKeyOrganizationUsagePeriod, model.CurrentOrganizationUsagePeriod())
		common.SetContextKey(c, constant.ContextKeyUserQuota, organization.Quota)
		common.SetContextKey(c, constant.ContextKeyUserGroup, organization.Group)
		if token.Group != "" && !organization.AllowsGroup(token.Group) {
			return fmt.Errorf("group %s is not available to the organization", token.Group)
		}
		common.SetContextKey(c, constant.ContextKeyOrganizationRouting, organization)
		common.SetContextKey(c, constant.ContextKeyUserExtraGroups, []string(organization.ExtraGroups))
	}
	if !token.UnlimitedQuota {
		c.Set("token_quota", token.RemainQuota)
	}
	if token.ModelLimitsEnabled {
		c.Set("token_model_limit_enabled", true)
		c.Set("token_model_limit", token.GetModelLimitsMap())
	} else {
		c.Set("token_model_limit_enabled", false)
	}
	common.SetContextKey(c, constant.ContextKeyTokenGroup, token.Group)
	common.SetContextKey(c, constant.ContextKeyTokenCrossGroupRetry, token.CrossGroupRetry)
	common.SetContextKey(c, constant.ContextKeyTokenAutoRouteStrategy, token.AutoRouteStrategy)
	if token.AutoGroups != "" {
		autoGroups, err := token.GetAutoGroups()
		if err != nil {
			common.SysError(fmt.Sprintf("failed to parse auto groups for token %d: %v", token.Id, err))
			autoGroups = []string{}
			common.SetContextKey(c, constant.ContextKeyTokenAutoGroups, autoGroups)
		} else if len(autoGroups) > 0 {
			common.SetContextKey(c, constant.ContextKeyTokenAutoGroups, autoGroups)
		}
	}
	if len(parts) > 1 {
		if model.IsAdmin(token.UserId) {
			c.Set("specific_channel_id", parts[1])
		} else {
			c.Header("specific_channel_version", "701e3ae1dc3f7975556d354e0675168d004891c8")
			abortWithOpenAiMessage(c, http.StatusForbidden, "普通用户不支持指定渠道")
			return fmt.Errorf("普通用户不支持指定渠道")
		}
	}
	return nil
}
