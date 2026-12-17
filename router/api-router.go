package router

import (
	"net/http"

	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/service/authz"

	// Import oauth package to register providers via init()
	_ "github.com/QuantumNous/new-api/oauth"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

func SetApiRouter(router *gin.Engine) {
	apiRouter := router.Group("/api")
	apiRouter.Use(middleware.RouteTag("api"))
	apiRouter.Use(gzip.Gzip(gzip.DefaultCompression))
	apiRouter.Use(middleware.AuditRequests())
	apiRouter.Use(middleware.BodyStorageCleanup()) // 清理请求体存储

	// Register relay tasks before the shared IP limiter so batch polling
	// cannot exhaust the console's request budget.
	tasks := apiRouter.Group("/v3/contents/generations/tasks", middleware.CORS())
	tasks.POST("", doubaoNativeSubmitHandlers(http.MethodPost, "/doubao/api/v3/contents/generations/tasks")...)
	tasks.GET("/:task_id", doubaoNativeQueryHandlers(http.MethodGet, "/doubao/api/v3/contents/generations/tasks/:task_id")...)

	apiRouter.Use(middleware.GlobalAPIRateLimit())
	// Referrer-Policy can give the public unsubscribe form an opaque origin.
	// The POST is authorized by its signed link and does not use a session.
	apiRouter.POST("/marketing_email/unsubscribe", controller.ApplyMarketingEmailUnsubscribe)
	apiRouter.Use(middleware.CORS())
	apiRouter.POST("/v3/contents/generations", doubaoNativeSubmitHandlers(http.MethodPost, doubaoAudioPath)...)
	apiRouter.POST("/v3/task-notifications/:task_id", controller.DoubaoTaskNotification)
	registerAlibabaNativeAPIRoutes(apiRouter)
	anonymousRequestBodyLimit := middleware.AnonymousRequestBodyLimit()
	{
		apiRouter.GET("/setup", controller.GetSetup)
		apiRouter.POST("/setup", anonymousRequestBodyLimit, controller.PostSetup)
		// Status doubles as the public frontend bootstrap endpoint. The handler
		// returns a public whitelist for non-admin requests and full settings only
		// for an authenticated administrator.
		apiRouter.GET("/status", middleware.TryUserAuth(), controller.GetStatus)
		apiRouter.GET("/uptime/status", controller.GetUptimeKumaStatus)
		apiRouter.GET("/models", middleware.UserAuth(), controller.DashboardListModels)
		apiRouter.GET("/status/test", middleware.AdminAuth(), controller.TestStatus)
		apiRouter.GET("/notice", controller.GetNotice)
		apiRouter.GET("/user-agreement", controller.GetUserAgreement)
		apiRouter.GET("/privacy-policy", controller.GetPrivacyPolicy)
		apiRouter.GET("/about", controller.GetAbout)
		apiRouter.GET("/marketing_email/unsubscribe", controller.ShowMarketingEmailUnsubscribe)
		apiRouter.GET("/marketing_email/ses_callback", controller.MarketingSESEvent)
		apiRouter.POST("/marketing_email/ses_callback", controller.MarketingSESEvent)
		//apiRouter.GET("/midjourney", controller.GetMidjourney)
		apiRouter.GET("/home_page_content", controller.GetHomePageContent)
		apiRouter.GET("/pricing", middleware.HeaderNavModuleAuth("pricing"), controller.GetPricing)
		perfMetricsRoute := apiRouter.Group("/perf-metrics")
		perfMetricsRoute.Use(middleware.HeaderNavModulePublicOrUserAuth("pricing"))
		{
			perfMetricsRoute.GET("/summary", controller.GetPerfMetricsSummary)
			perfMetricsRoute.GET("", controller.GetPerfMetrics)
		}
		apiRouter.GET("/rankings", middleware.HeaderNavModuleAuth("rankings"), controller.GetRankings)
		apiRouter.GET("/verification", middleware.EmailVerificationRateLimit(), middleware.TurnstileCheck(), controller.SendEmailVerification)
		apiRouter.GET("/reset_password", middleware.CriticalRateLimit(), middleware.TurnstileCheck(), controller.SendPasswordResetEmail)
		apiRouter.POST("/user/reset", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, controller.ResetPassword)
		// OAuth routes - specific routes must come before :provider wildcard
		apiRouter.GET("/oauth/state", middleware.ScopedCriticalRateLimit("login"), controller.GenerateOAuthCode)
		apiRouter.POST("/oauth/email/bind", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, middleware.UserAuth(), controller.EmailBind)
		// Non-standard OAuth (WeChat, Telegram) - keep original routes
		apiRouter.GET("/oauth/wechat", middleware.ScopedCriticalRateLimit("login"), controller.WeChatAuth)
		apiRouter.POST("/oauth/wechat/bind", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, controller.WeChatBind)
		apiRouter.GET("/oauth/wechat/official/callback", controller.WeChatOfficialCallback)
		apiRouter.POST("/oauth/wechat/official/callback", anonymousRequestBodyLimit, controller.WeChatOfficialCallback)
		apiRouter.GET("/oauth/wechat/official/qr", middleware.ScopedCriticalRateLimit("login"), controller.WeChatOfficialQR)
		apiRouter.GET("/oauth/wechat/official/poll", middleware.WeChatOfficialPollRateLimit(), controller.WeChatOfficialPoll)
		apiRouter.GET("/oauth/wechat/official/login", middleware.ScopedCriticalRateLimit("login"), controller.WeChatOfficialLogin)
		apiRouter.POST("/oauth/wechat/official/menu/sync", middleware.AdminAuth(), middleware.CriticalRateLimit(), controller.SyncWeChatOfficialMenu)
		apiRouter.GET("/oauth/telegram/login", middleware.ScopedCriticalRateLimit("login"), controller.TelegramLogin)
		apiRouter.GET("/oauth/telegram/bind", middleware.CriticalRateLimit(), controller.TelegramBind)
		apiRouter.GET("/oauth/telegram/start", middleware.ScopedCriticalRateLimit("login"), controller.StartTelegramOAuth)
		apiRouter.GET("/oauth/telegram", middleware.ScopedCriticalRateLimit("login"), controller.HandleTelegramOAuth)
		// Standard OAuth providers (GitHub, Discord, OIDC, LinuxDO) - unified route
		apiRouter.GET("/oauth/:provider", middleware.ScopedCriticalRateLimit("login"), controller.HandleOAuth)
		apiRouter.GET("/ratio_config", middleware.CriticalRateLimit(), controller.GetRatioConfig)

		apiRouter.POST("/stripe/webhook", anonymousRequestBodyLimit, controller.StripeWebhook)
		apiRouter.POST("/creem/webhook", anonymousRequestBodyLimit, controller.CreemWebhook)
		apiRouter.POST("/waffo/webhook", anonymousRequestBodyLimit, controller.WaffoWebhook)
		// :env separates test vs prod URLs so the operator can register each
		// in Pancake's matching webhook slot; handler enforces env match.
		apiRouter.POST("/waffo-pancake/webhook/:env", anonymousRequestBodyLimit, controller.WaffoPancakeWebhook)

		// Universal secure verification routes
		apiRouter.POST("/verify", middleware.UserAuth(), middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("security-verification"), middleware.DisableCache(), controller.UniversalVerify)

		userRoute := apiRouter.Group("/user")
		{
			userRoute.POST("/sms/:purpose/code", middleware.ScopedCriticalRateLimit("sms-send"), anonymousRequestBodyLimit, middleware.TurnstileCheck(), controller.PhoneAccountAction(false, true))
			userRoute.POST("/sms/:purpose", middleware.ScopedCriticalRateLimit("sms-verify"), anonymousRequestBodyLimit, middleware.DisableCache(), controller.PhoneAccountAction(false, false))
			userRoute.POST("/register", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, middleware.TurnstileCheck(), controller.Register)
			userRoute.POST("/auth/refresh", middleware.SessionCookieOriginGuard(), middleware.SessionRefreshRateLimit(), middleware.DisableCache(), controller.RefreshAuth)
			userRoute.POST("/auth/logout", middleware.SessionCookieOriginGuard(), middleware.ScopedCriticalRateLimit("logout"), middleware.DisableCache(), controller.AuthLogout)
			userRoute.POST("/login", middleware.ScopedCriticalRateLimit("login"), middleware.DisableCache(), anonymousRequestBodyLimit, middleware.TurnstileCheck(), controller.Login)
			userRoute.POST("/login/2fa", middleware.ScopedCriticalRateLimit("login"), middleware.DisableCache(), anonymousRequestBodyLimit, controller.Verify2FALogin)
			userRoute.POST("/passkey/login/begin", middleware.ScopedCriticalRateLimit("login"), middleware.DisableCache(), anonymousRequestBodyLimit, controller.PasskeyLoginBegin)
			userRoute.POST("/passkey/login/finish", middleware.ScopedCriticalRateLimit("login"), middleware.DisableCache(), anonymousRequestBodyLimit, controller.PasskeyLoginFinish)
			//userRoute.POST("/tokenlog", middleware.CriticalRateLimit(), controller.TokenLog)
			userRoute.GET("/logout", controller.Logout)
			userRoute.POST("/epay/notify", anonymousRequestBodyLimit, controller.EpayNotify)
			userRoute.GET("/epay/notify", controller.EpayNotify)
			userRoute.GET("/groups", controller.GetUserGroups)

			selfRoute := userRoute.Group("/")
			selfRoute.Use(middleware.UserAuth())
			{
				selfRoute.GET("/sessions", middleware.DisableCache(), controller.GetLoginSessions)
				selfRoute.DELETE("/sessions/:sid", middleware.DisableCache(), controller.DeleteLoginSession)
				selfRoute.POST("/sessions/revoke-others", middleware.DisableCache(), controller.RevokeOtherLoginSessions)
				panelTokens := selfRoute.Group("/access_tokens", middleware.DisableCache())
				panelTokens.GET("", controller.ListPanelTokens)
				panelTokens.POST("", middleware.UserCriticalRateLimit("access-token"), controller.SavePanelToken)
				panelTokens.PATCH("/:id", middleware.UserCriticalRateLimit("access-token"), controller.SavePanelToken)
				panelTokens.DELETE("/:id", middleware.UserCriticalRateLimit("access-token"), controller.DeletePanelToken)
				selfRoute.GET("/self/groups", controller.GetUserGroups)
				selfRoute.GET("/self", controller.GetSelf)
				selfRoute.GET("/self/wallet/funding", controller.GetSelfWalletFunding)
				invoiceSelf := selfRoute.Group("/self/account-invoices", middleware.DisableCache(), controller.AccountInvoiceUserEnabled)
				{
					invoiceSelf.GET("", controller.ListOwnAccountInvoices)
					invoiceSelf.GET("/summary", controller.GetAccountInvoiceSummary)
					invoiceSelf.GET("/funding", controller.ListAccountInvoiceFunding(false))
					invoiceSelf.GET("/funding/export", controller.ExportAccountInvoiceFunding(false))
					invoiceSelf.GET("/funding/:topup_id", controller.GetAccountInvoiceFundingDetail(false))
					invoiceSelf.GET("/:id", controller.GetOwnAccountInvoice)
					invoiceSelf.POST("", controller.ApplyForAccountInvoice)
					invoiceSelf.POST("/:id/actions", controller.UpdateOwnAccountInvoice)
					invoiceSelf.GET("/:id/document", controller.DownloadOwnAccountInvoice)
				}
				selfRoute.POST("/phone/:purpose/code", middleware.UserCriticalRateLimit("phone-send"), anonymousRequestBodyLimit, controller.PhoneAccountAction(true, true))
				selfRoute.POST("/phone/:purpose", middleware.UserCriticalRateLimit("phone-verify"), anonymousRequestBodyLimit, controller.PhoneAccountAction(true, false))
				selfRoute.GET("/identity-verification", controller.GetIdentityVerification)
				selfRoute.POST("/identity-verification/individual", middleware.CriticalRateLimit(), controller.SavePersonalVerification)
				selfRoute.POST("/identity-verification/enterprise", middleware.CriticalRateLimit(), controller.SaveEnterpriseVerification)
				selfRoute.GET("/oauth/wechat/official/bind/qr", middleware.CriticalRateLimit(), controller.WeChatOfficialBindQR)
				selfRoute.GET("/oauth/wechat/official/bind/poll", middleware.WeChatOfficialPollRateLimit(), controller.WeChatOfficialBindPoll)
				selfRoute.POST("/oauth/wechat/official/bind", middleware.CriticalRateLimit(), anonymousRequestBodyLimit, controller.WeChatOfficialBind)
				selfRoute.GET("/models", middleware.RealNameBusinessGate(), controller.GetUserModels)
				selfRoute.GET("/image-model-capabilities", middleware.RealNameBusinessGate(), controller.GetImageModelCapabilities)
				selfRoute.PUT("/self", middleware.CriticalRateLimit(), controller.UpdateSelf)
				selfRoute.DELETE("/self", controller.DeleteSelf)
				selfRoute.GET("/token", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.GenerateAccessToken)
				selfRoute.DELETE("/token", middleware.CriticalRateLimit(), middleware.UserCriticalRateLimit("access-token"), controller.RevokeAccessToken)
				selfRoute.GET("/passkey", controller.PasskeyStatus)
				selfRoute.POST("/passkey/register/begin", controller.PasskeyRegisterBegin)
				selfRoute.POST("/passkey/register/finish", controller.PasskeyRegisterFinish)
				selfRoute.POST("/passkey/verify/begin", controller.PasskeyVerifyBegin)
				selfRoute.POST("/passkey/verify/finish", controller.PasskeyVerifyFinish)
				selfRoute.DELETE("/passkey", controller.PasskeyDelete)
				selfRoute.GET("/aff", middleware.RealNameBusinessGate(), controller.GetAffCode)
				selfRoute.GET("/friends/summary", middleware.RealNameBusinessGate(), controller.GetFriendsSummary)
				selfRoute.GET("/friends", middleware.RealNameBusinessGate(), controller.GetFriends)
				selfRoute.GET("/friends/rewards", middleware.RealNameBusinessGate(), controller.GetFriendsRewards)
				selfRoute.POST("/friends/cashback/transfer", middleware.UserCriticalRateLimit("friends-cashback-transfer"), middleware.RealNameBusinessGate(), controller.TransferReferralCashback)
				selfRoute.GET("/topup/info", middleware.RealNameBusinessGate(), controller.GetTopUpInfo)
				selfRoute.GET("/invoice-profile", middleware.RealNameBusinessGate(), controller.GetInvoiceProfile)
				selfRoute.PUT("/invoice-profile", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.UpdateInvoiceProfile)
				selfRoute.DELETE("/invoice-profile", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.DeleteInvoiceProfile)
				selfRoute.GET("/topup/self", middleware.RealNameBusinessGate(), controller.GetUserTopUps)
				selfRoute.GET("/topup/:id/invoice", middleware.UserCriticalRateLimit("topup-invoice"), middleware.RealNameBusinessGate(), controller.GetTopUpInvoice)
				selfRoute.POST("/topup", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.TopUp)
				selfRoute.POST("/pay", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.RequestEpay)
				selfRoute.POST("/amount", middleware.RealNameBusinessGate(), controller.RequestAmount)
				selfRoute.POST("/stripe/pay", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.RequestStripePay)
				selfRoute.POST("/stripe/amount", middleware.RealNameBusinessGate(), controller.RequestStripeAmount)
				selfRoute.POST("/creem/pay", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.RequestCreemPay)
				selfRoute.POST("/waffo/amount", middleware.RealNameBusinessGate(), controller.RequestWaffoAmount)
				selfRoute.POST("/waffo/pay", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.RequestWaffoPay)
				selfRoute.POST("/waffo-pancake/amount", middleware.RealNameBusinessGate(), controller.RequestWaffoPancakeAmount)
				selfRoute.POST("/waffo-pancake/pay", middleware.CriticalRateLimit(), middleware.RealNameBusinessGate(), controller.RequestWaffoPancakePay)
				selfRoute.POST("/aff_transfer", middleware.UserCriticalRateLimit("aff-transfer"), controller.TransferAffQuota)
				selfRoute.PUT("/setting", controller.UpdateUserSetting)

				// 2FA routes
				selfRoute.GET("/2fa/status", controller.Get2FAStatus)
				selfRoute.POST("/2fa/setup", controller.Setup2FA)
				selfRoute.POST("/2fa/enable", controller.Enable2FA)
				selfRoute.POST("/2fa/disable", controller.Disable2FA)
				selfRoute.POST("/2fa/backup_codes", controller.RegenerateBackupCodes)

				// Check-in routes
				selfRoute.GET("/checkin", controller.GetCheckinStatus)
				selfRoute.POST("/checkin", middleware.TurnstileCheck(), middleware.RealNameBusinessGate(), controller.DoCheckin)

				// Custom OAuth bindings
				selfRoute.GET("/oauth/bindings", controller.GetUserOAuthBindings)
				selfRoute.DELETE("/oauth/bindings/:provider_id", controller.UnbindCustomOAuth)
			}

			adminRoute := userRoute.Group("/")
			adminRoute.Use(middleware.AdminAuth())
			{
				adminRoute.GET("/", controller.GetAllUsers)
				adminRoute.GET("/topup", controller.GetAllTopUps)
				adminRoute.POST("/topup/complete", controller.AdminCompleteTopUp)
				adminRoute.GET("/search", controller.SearchUsers)
				adminRoute.GET("/:id/oauth/bindings", controller.GetUserOAuthBindingsByAdmin)
				adminRoute.DELETE("/:id/oauth/bindings/:provider_id", controller.UnbindCustomOAuthByAdmin)
				adminRoute.DELETE("/:id/bindings/:binding_type", controller.AdminClearUserBinding)
				adminRoute.GET("/:id", controller.GetUser)
				adminRoute.GET("/:id/wallet/funding", controller.GetUserWalletFunding)
				adminRoute.GET("/:id/tokens", controller.GetAdminUserTokens)
				adminRoute.GET("/:id/tokens/editor-config", controller.GetAdminUserTokenEditorConfig)
				adminRoute.POST("/:id/tokens", middleware.DisableCache(), middleware.CriticalRateLimit(), controller.CreateAdminUserToken)
				adminRoute.PUT("/:id/tokens/:token_id", middleware.CriticalRateLimit(), controller.UpdateAdminUserToken)
				adminRoute.POST("/:id/impersonate", middleware.SessionCookieOriginGuard(), middleware.DisableCache(), middleware.ScopedCriticalRateLimit("user-impersonation"), controller.ImpersonateUser)
				adminRoute.GET("/:id/identity-verification", controller.GetIdentityVerificationByAdmin)
				adminRoute.POST("/:id/identity-verification/view", controller.ViewIdentityVerificationByAdmin)
				adminRoute.POST("/:id/identity-verification/reset", controller.ResetIdentityVerificationByAdmin)
				adminRoute.POST("/", controller.CreateUser)
				adminRoute.POST("/manage", controller.ManageUser)
				adminRoute.PUT("/", controller.UpdateUser)
				adminRoute.DELETE("/:id", controller.DeleteUser)
				adminRoute.DELETE("/:id/reset_passkey", controller.AdminResetPasskey)

				// Admin 2FA routes
				adminRoute.GET("/2fa/stats", controller.Admin2FAStats)
				adminRoute.DELETE("/:id/2fa", controller.AdminDisable2FA)
			}
		}

		platformOrganizations := apiRouter.Group("/admin/organizations", middleware.RootAuth())
		platformOrganizations.GET("", controller.ListPlatformOrganizations)
		platformOrganizations.GET("/user-keys", controller.ListPlatformOrganizationKeys)
		platformOrganizations.GET("/:organization_id", controller.GetPlatformOrganization)
		platformOrganizations.GET("/:organization_id/:section", controller.GetPlatformOrganizationSection)
		platformOrganizations.PATCH("/:organization_id/routing", middleware.CriticalRateLimit(), controller.SetPlatformOrganizationRouting)
		platformOrganizations.PATCH("/:organization_id/status", middleware.CriticalRateLimit(), controller.SetPlatformOrganizationStatus)

		// Organization workspace and shared-wallet APIs.
		organizationRoute := apiRouter.Group("/organizations")
		organizationRoute.Use(middleware.OrganizationEnabled(), middleware.UserAuth(), middleware.RealNameBusinessGate())
		{
			organizationRoute.GET("/", controller.GetOrganizations)
			organizationRoute.POST("/", controller.CreateOrganization)
			organizationRoute.GET("", controller.GetOrganizations)
			organizationRoute.POST("", controller.CreateOrganization)
			organizationRoute.GET("/invitations", controller.ListOrganizationInvitations)
			organizationRoute.POST("/invitations/:invitation_id/accept", controller.AcceptOrganizationInvitation)
			organizationRoute.GET("/:organization_id", controller.GetOrganization)
			organizationRoute.PATCH("/:organization_id", controller.UpdateOrganization)
			organizationRoute.POST("/:organization_id/owner", middleware.CriticalRateLimit(), controller.TransferOrganizationOwnership)
			organizationRoute.GET("/:organization_id/members", controller.GetOrganizationMembers)
			organizationRoute.PATCH("/:organization_id/members/:user_id", controller.UpdateOrganizationMember)
			organizationRoute.DELETE("/:organization_id/members/:user_id", controller.RemoveOrganizationMember)
			organizationRoute.POST("/:organization_id/leave", controller.LeaveOrganization)
			organizationRoute.GET("/:organization_id/invitations", controller.GetOrganizationInvitations)
			organizationRoute.POST("/:organization_id/invitations", controller.CreateOrganizationInvitation)
			organizationRoute.DELETE("/:organization_id/invitations/:invitation_id", controller.RevokeOrganizationInvitation)
			organizationRoute.GET("/:organization_id/tokens", controller.GetOrganizationTokens)
			organizationRoute.POST("/:organization_id/tokens", controller.CreateOrganizationToken)
			organizationRoute.PATCH("/:organization_id/tokens/:token_id", controller.UpdateOrganizationToken)
			organizationRoute.DELETE("/:organization_id/tokens/:token_id", controller.DeleteOrganizationToken)
			organizationRoute.POST("/:organization_id/tokens/:token_id/key", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.GetOrganizationTokenKey)
			organizationRoute.GET("/:organization_id/pricing", controller.GetOrganizationPricing)
			organizationRoute.GET("/:organization_id/usage", controller.GetOrganizationUsage)
			organizationRoute.GET("/:organization_id/activity", controller.GetOrganizationActivity)
			organizationRoute.GET("/:organization_id/logs", controller.GetOrganizationLogs)
			organizationRoute.POST("/:organization_id/wallet/transfer", middleware.CriticalRateLimit(), controller.TransferOrganizationWallet)
			organizationRoute.GET("/:organization_id/wallet/transactions", controller.GetOrganizationWalletTransactions)
		}

		// Subscription billing (plans, purchase, admin management)
		subscriptionRoute := apiRouter.Group("/subscription")
		subscriptionRoute.Use(middleware.UserAuth(), middleware.RealNameBusinessGate())
		{
			subscriptionRoute.GET("/plans", controller.GetSubscriptionPlans)
			subscriptionRoute.GET("/self", controller.GetSubscriptionSelf)
			subscriptionRoute.POST("/self/:id/token", middleware.CriticalRateLimit(), controller.CreateSubscriptionToken)
			subscriptionRoute.POST("/balance/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestBalancePay)
			subscriptionRoute.POST("/epay/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestEpay)
			subscriptionRoute.POST("/stripe/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestStripePay)
			subscriptionRoute.POST("/creem/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestCreemPay)
			subscriptionRoute.POST("/waffo-pancake/pay", middleware.CriticalRateLimit(), controller.SubscriptionRequestWaffoPancakePay)
		}
		subscriptionAdminRoute := apiRouter.Group("/subscription/admin")
		subscriptionAdminRoute.Use(middleware.AdminAuth())
		{
			subscriptionAdminRoute.GET("/plans", controller.AdminListSubscriptionPlans)
			subscriptionAdminRoute.POST("/plans", controller.AdminCreateSubscriptionPlan)
			subscriptionAdminRoute.PUT("/plans/:id", controller.AdminUpdateSubscriptionPlan)
			subscriptionAdminRoute.PATCH("/plans/:id", controller.AdminUpdateSubscriptionPlanStatus)
			subscriptionAdminRoute.POST("/bind", controller.AdminBindSubscription)
			subscriptionAdminRoute.POST("/plans/:id/subscriptions/reset", controller.AdminResetPlanSubscriptions)

			// User subscription management (admin)
			subscriptionAdminRoute.GET("/users/:id/subscriptions", controller.AdminListUserSubscriptions)
			subscriptionAdminRoute.POST("/users/:id/subscriptions", controller.AdminCreateUserSubscription)
			subscriptionAdminRoute.POST("/users/:id/subscriptions/reset", controller.AdminResetUserSubscriptionsByPlan)
			subscriptionAdminRoute.POST("/user_subscriptions/:id/invalidate", controller.AdminInvalidateUserSubscription)
			subscriptionAdminRoute.DELETE("/user_subscriptions/:id", controller.AdminDeleteUserSubscription)
		}

		memberTierRoute := apiRouter.Group("/member_tiers")
		memberTierRoute.Use(middleware.UserAuth(), middleware.RealNameBusinessGate())
		{
			memberTierRoute.GET("/self", controller.GetMemberTierSelf)
		}
		memberTierAdminRoute := apiRouter.Group("/member_tiers/admin")
		memberTierAdminRoute.Use(middleware.RootAuth())
		{
			memberTierAdminRoute.POST("/recalculate", controller.AdminRecalculateMemberTiers)
		}

		// Subscription payment callbacks (no auth)
		apiRouter.POST("/subscription/epay/notify", anonymousRequestBodyLimit, controller.SubscriptionEpayNotify)
		apiRouter.GET("/subscription/epay/notify", controller.SubscriptionEpayNotify)
		apiRouter.GET("/subscription/epay/return", controller.SubscriptionEpayReturn)
		apiRouter.POST("/subscription/epay/return", anonymousRequestBodyLimit, controller.SubscriptionEpayReturn)

		ticketAdminRoute := apiRouter.Group("/tickets/admin")
		ticketAdminRoute.Use(middleware.AdminAuth())
		{
			ticketAdminRoute.GET("", controller.AdminListTickets)
			ticketAdminRoute.GET("/", controller.AdminListTickets)
			ticketAdminRoute.GET("/:id", controller.AdminGetTicket)
			ticketAdminRoute.POST("/:id/read", controller.AdminMarkTicketRead)
			ticketAdminRoute.POST("/:id/messages", controller.AdminAddTicketMessage)
			ticketAdminRoute.PATCH("/:id/status", controller.AdminUpdateTicketStatus)
			ticketAdminRoute.PATCH("/:id/assign", controller.AdminAssignTicket)
			ticketAdminRoute.POST("/:id/close", controller.AdminCloseTicket)
		}
		ticketRoute := apiRouter.Group("/tickets")
		ticketRoute.Use(middleware.UserAuth())
		{
			ticketRoute.GET("", controller.ListTickets)
			ticketRoute.GET("/", controller.ListTickets)
			ticketRoute.POST("", middleware.TicketCreateRateLimit(), controller.CreateTicket)
			ticketRoute.POST("/", middleware.TicketCreateRateLimit(), controller.CreateTicket)
			ticketRoute.GET("/:id", controller.GetTicket)
			ticketRoute.POST("/:id/read", controller.MarkTicketRead)
			ticketRoute.POST("/:id/messages", controller.AddTicketMessage)
			ticketRoute.POST("/:id/close", controller.CloseTicket)
			ticketRoute.POST("/:id/reopen", controller.ReopenTicket)
		}

		emailSettingsRoute := apiRouter.Group("/email_settings")
		emailSettingsRoute.Use(middleware.AdminAuth())
		{
			emailSettingsRoute.GET("/options", controller.GetEmailSettingsOptions)
			emailSettingsRoute.PUT("/option", controller.UpdateEmailSettingOption)
			emailSettingsRoute.POST("/marketing_email/send", middleware.CriticalRateLimit(), controller.SendMarketingEmail)
			emailSettingsRoute.GET("/marketing_email/audience", controller.GetMarketingEmailAudience)
			emailSettingsRoute.GET("/marketing_email/tasks/:task_id", controller.GetMarketingEmailSendTask)
			emailSettingsRoute.GET("/marketing_email/delivery", controller.GetMarketingSMTPSettings)
			emailSettingsRoute.PUT("/marketing_email/delivery", controller.UpdateMarketingSMTPSettings)
			emailSettingsRoute.POST("/marketing_email/delivery/test", middleware.CriticalRateLimit(), controller.TestMarketingSMTPSettings)
		}

		taskPluginRoute := apiRouter.Group("/plugin/task")
		taskPluginRoute.Use(middleware.AdminAuth())
		{
			taskPluginRoute.GET("", controller.ListTaskPlugins)
			taskPluginRoute.POST("", controller.UploadTaskPlugin)
			taskPluginRoute.PUT("", controller.UploadTaskPlugin)
			taskPluginRoute.GET("/runtime/status", controller.GetTaskPluginRuntime)
			taskPluginRoute.GET("/marketplace/sources", controller.GetTaskPluginMarketplaceSources)
			taskPluginRoute.PUT("/marketplace/sources", controller.UpdateTaskPluginMarketplaceSources)
			taskPluginRoute.GET("/:key", controller.GetTaskPlugin)
			taskPluginRoute.GET("/:key/icon", controller.GetTaskPluginIcon)
			taskPluginRoute.GET("/:key/versions", controller.GetTaskPluginVersions)
			taskPluginRoute.POST("/:key/activate", controller.ActivateTaskPlugin)
			taskPluginRoute.POST("/:key/status", controller.SetTaskPluginStatus)
			taskPluginRoute.POST("/:key/dryrun", controller.DryRunTaskPlugin)
			taskPluginRoute.DELETE("/:key/versions/:version", controller.DeleteTaskPluginVersion)
		}
		apiRouter.GET("/task_plugin_options", middleware.AdminAuth(), middleware.RequirePermission(authz.TaskPluginBind), controller.GetTaskPluginOptions)

		optionRoute := apiRouter.Group("/option")
		optionRoute.Use(middleware.RootAuth())
		{
			optionRoute.GET("/", controller.GetOptions)
			optionRoute.PUT("/", controller.UpdateOption)
			optionRoute.GET("/model_pricing", controller.GetModelPricingConfig)
			optionRoute.GET("/model_pricing/task_warnings", controller.GetTaskPricingWarnings)
			optionRoute.PATCH("/model_pricing", controller.UpdateModelPricingConfig)
			optionRoute.POST("/model_pricing/convert", controller.PreviewModelPricingConversion)
			optionRoute.POST("/model_pricing/preview", controller.PreviewModelPricing)
			optionRoute.GET("/channel_affinity_cache", controller.GetChannelAffinityCacheStats)
			optionRoute.DELETE("/channel_affinity_cache", controller.ClearChannelAffinityCache)
			optionRoute.POST("/marketing_email/send", middleware.CriticalRateLimit(), controller.SendMarketingEmail)
			optionRoute.POST("/rest_model_ratio", controller.ResetModelRatio)
			optionRoute.POST("/migrate_console_setting", controller.MigrateConsoleSetting) // 用于迁移检测的旧键，下个版本会删除
			optionRoute.POST("/waffo-pancake/catalog", controller.ListWaffoPancakeCatalog)
			optionRoute.POST("/waffo-pancake/pair", controller.CreateWaffoPancakePair)
			optionRoute.POST("/waffo-pancake/save", controller.SaveWaffoPancake)
			optionRoute.POST("/waffo-pancake/subscription-product", controller.CreateWaffoPancakeSubscriptionProduct)
			optionRoute.POST("/waffo-pancake/subscription-product-options", controller.ListWaffoPancakeSubscriptionProductOptions)
		}

		// Custom OAuth provider management (root only)
		customOAuthRoute := apiRouter.Group("/custom-oauth-provider")
		customOAuthRoute.Use(middleware.RootAuth())
		{
			customOAuthRoute.POST("/discovery", controller.FetchCustomOAuthDiscovery)
			customOAuthRoute.GET("/", controller.GetCustomOAuthProviders)
			customOAuthRoute.GET("/:id", controller.GetCustomOAuthProvider)
			customOAuthRoute.POST("/", controller.CreateCustomOAuthProvider)
			customOAuthRoute.PUT("/:id", controller.UpdateCustomOAuthProvider)
			customOAuthRoute.DELETE("/:id", controller.DeleteCustomOAuthProvider)
		}
		performanceRoute := apiRouter.Group("/performance")
		performanceRoute.Use(middleware.RootAuth())
		{
			performanceRoute.GET("/stats", controller.GetPerformanceStats)
			performanceRoute.DELETE("/disk_cache", controller.ClearDiskCache)
			performanceRoute.POST("/reset_stats", controller.ResetPerformanceStats)
			performanceRoute.POST("/gc", controller.ForceGC)
			performanceRoute.GET("/logs", controller.GetLogFiles)
			performanceRoute.DELETE("/logs", controller.CleanupLogFiles)
		}
		ratioSyncRoute := apiRouter.Group("/ratio_sync")
		ratioSyncRoute.Use(middleware.RootAuth())
		{
			ratioSyncRoute.GET("/channels", controller.GetSyncableChannels)
			ratioSyncRoute.POST("/fetch", controller.FetchUpstreamRatios)
		}
		registerChannelRoutes(apiRouter)
		registerAuthzRoutes(apiRouter)
		tokenRoute := apiRouter.Group("/token")
		tokenRoute.Use(middleware.UserAuth())
		{
			tokenRoute.GET("/", controller.GetAllTokens)
			tokenRoute.GET("/search", middleware.SearchRateLimit(), controller.SearchTokens)
			tokenRoute.GET("/auto-groups", controller.GetTokenAutoGroups)
			tokenRoute.GET("/:id", controller.GetToken)
			tokenRoute.POST("/:id/key", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.GetTokenKey)
			tokenRoute.POST("/", controller.AddToken)
			tokenRoute.PUT("/", controller.UpdateToken)
			tokenRoute.DELETE("/:id", controller.DeleteToken)
			tokenRoute.POST("/batch", controller.DeleteTokenBatch)
			tokenRoute.POST("/batch/keys", middleware.CriticalRateLimit(), middleware.DisableCache(), controller.GetTokenKeysBatch)
		}

		usageRoute := apiRouter.Group("/usage")
		usageRoute.Use(middleware.CORS(), middleware.CriticalRateLimit())
		{
			tokenUsageRoute := usageRoute.Group("/token")
			tokenUsageRoute.Use(middleware.TokenAuthReadOnly())
			{
				tokenUsageRoute.GET("/", controller.GetTokenUsage)
			}
		}

		redemptionRoute := apiRouter.Group("/redemption")
		redemptionRoute.Use(middleware.AdminAuth())
		{
			redemptionRoute.GET("/", controller.GetAllRedemptions)
			redemptionRoute.GET("/search", controller.SearchRedemptions)
			redemptionRoute.GET("/:id", controller.GetRedemption)
			redemptionRoute.POST("/", controller.AddRedemption)
			redemptionRoute.POST("/batch", controller.DeleteRedemptionBatch)
			redemptionRoute.PUT("/", controller.UpdateRedemption)
			redemptionRoute.DELETE("/invalid", controller.DeleteInvalidRedemption)
			redemptionRoute.DELETE("/:id", controller.DeleteRedemption)
		}
		logRoute := apiRouter.Group("/log")
		logRoute.GET("/", middleware.AdminAuth(), controller.GetAllLogs)
		apiRouter.GET("/audit", middleware.AdminAuth(), controller.GetSecurityAuditLogs)
		apiRouter.GET("/audit/self", middleware.UserAuth(), middleware.DisableCache(), controller.GetSecurityAuditLogs)
		// Legacy synchronous direct-delete route used only by the classic frontend.
		// TODO: remove once the classic frontend is removed; the default frontend uses /system-task/log-cleanup.
		logRoute.DELETE("/", middleware.RootAuth(), controller.DeleteHistoryLogs)
		logRoute.GET("/stat", middleware.AdminAuth(), controller.GetLogsStat)
		logRoute.GET("/self/stat", middleware.UserAuth(), middleware.RealNameBusinessGate(), controller.GetLogsSelfStat)
		logRoute.GET("/channel_affinity_usage_cache", middleware.AdminAuth(), controller.GetChannelAffinityUsageCacheStats)
		logRoute.GET("/search", middleware.AdminAuth(), controller.SearchAllLogs)
		logRoute.GET("/self", middleware.UserAuth(), controller.GetUserLogs)
		logRoute.GET("/self/search", middleware.UserAuth(), middleware.RealNameBusinessGate(), middleware.SearchRateLimit(), controller.SearchUserLogs)
		billingExportRoute := apiRouter.Group("/billing-exports")
		billingExportRoute.Use(middleware.DisableCache(), middleware.UserAuth())
		{
			billingExportRoute.GET("/", controller.ListBillingExports)
			billingExportRoute.POST("/", controller.CreateBillingExport)
			billingExportRoute.GET("/overview", controller.GetBillingExportOverview)
			billingExportRoute.GET("/usage-logs", controller.GetBillingExportUsageLogs)
			billingExportRoute.POST("/:task_id/regenerate", controller.RegenerateBillingExport)
			billingExportRoute.GET("/:task_id/:level", controller.DownloadBillingExport)
		}

		invoiceAdmin := apiRouter.Group("/account-invoices/admin", middleware.DisableCache(), middleware.AdminAuth(), controller.AccountInvoiceAdminEnabled)
		{
			invoiceAdmin.GET("", controller.ListAdminAccountInvoices)
			invoiceAdmin.GET("/funding", controller.ListAccountInvoiceFunding(true))
			invoiceAdmin.GET("/funding/export", controller.ExportAccountInvoiceFunding(true))
			invoiceAdmin.GET("/funding/:topup_id", controller.GetAccountInvoiceFundingDetail(true))
			invoiceAdmin.GET("/:id", controller.GetAdminAccountInvoice)
			invoiceAdmin.GET("/:id/document", controller.DownloadAdminAccountInvoice)
			invoiceAdmin.POST("/:id/actions", controller.UpdateAdminAccountInvoice)
			invoiceAdmin.POST("/:id/email/retry", controller.RetryAdminAccountInvoiceEmail)
			invoiceAdmin.POST("/payments/verify", controller.VerifyAdminAccountInvoicePayment)
			invoiceAdmin.POST("/payments/refund", controller.RefundAdminAccountInvoicePayment)
			invoiceAdmin.POST("/historical", controller.RegisterAdminHistoricalAccountInvoice)
			invoiceAdmin.POST("/:id/red-letter", controller.RecordAdminAccountInvoiceRedLetter)
		}

		systemTaskRoute := apiRouter.Group("/system-task")
		systemTaskRoute.Use(middleware.RootAuth())
		{
			systemTaskRoute.POST("/log-cleanup", controller.CreateLogCleanupSystemTask)
			systemTaskRoute.POST("/audit-cleanup", controller.CreateAuditCleanupSystemTask)
			systemTaskRoute.GET("/list", controller.ListSystemTasks)
			systemTaskRoute.GET("/current", controller.GetCurrentSystemTask)
			systemTaskRoute.GET("/:task_id", controller.GetSystemTask)
		}
		systemInfoRoute := apiRouter.Group("/system-info")
		systemInfoRoute.Use(middleware.RootAuth())
		{
			systemInfoRoute.GET("/instances", controller.ListSystemInstances)
			systemInfoRoute.DELETE("/stale-instances", controller.DeleteStaleSystemInstances)
			systemInfoRoute.DELETE("/instances/:node_name", controller.DeleteStaleSystemInstance)
		}

		dataRoute := apiRouter.Group("/data")
		dataRoute.GET("/", middleware.AdminAuth(), controller.GetAllQuotaDates)
		dataRoute.GET("/users", middleware.AdminAuth(), controller.GetQuotaDatesByUser)
		dataRoute.GET("/self", middleware.UserAuth(), middleware.RealNameBusinessGate(), controller.GetUserQuotaDates)
		dataRoute.GET("/flow", middleware.AdminAuth(), controller.GetAllFlowQuotaDates)
		dataRoute.GET("/flow/self", middleware.UserAuth(), middleware.RealNameBusinessGate(), controller.GetUserFlowQuotaDates)

		logRoute.Use(middleware.CORS(), middleware.CriticalRateLimit())
		{
			logRoute.GET("/token", middleware.TokenAuthReadOnly(), controller.GetLogByKey)
		}
		groupRoute := apiRouter.Group("/group")
		groupRoute.Use(middleware.AdminAuth())
		{
			groupRoute.GET("/", controller.GetGroups)
		}

		prefillGroupRoute := apiRouter.Group("/prefill_group")
		prefillGroupRoute.Use(middleware.AdminAuth())
		{
			prefillGroupRoute.GET("/", controller.GetPrefillGroups)
			prefillGroupRoute.POST("/", controller.CreatePrefillGroup)
			prefillGroupRoute.PUT("/", controller.UpdatePrefillGroup)
			prefillGroupRoute.DELETE("/:id", controller.DeletePrefillGroup)
		}

		mjRoute := apiRouter.Group("/mj")
		mjRoute.GET("/self", middleware.UserAuth(), middleware.RealNameBusinessGate(), controller.GetUserMidjourney)
		mjRoute.GET("/", middleware.AdminAuth(), controller.GetAllMidjourney)

		taskRoute := apiRouter.Group("/task")
		{
			taskRoute.GET("/self", middleware.UserAuth(), middleware.RealNameBusinessGate(), controller.GetUserTask)
			taskRoute.GET("/:task_id/artifacts", middleware.UserAuth(), controller.GetDashboardTaskArtifacts)
			taskRoute.GET("/", middleware.AdminAuth(), controller.GetAllTask)
		}

		vendorRoute := apiRouter.Group("/vendors")
		vendorRoute.Use(middleware.AdminAuth())
		{
			vendorRoute.GET("/", controller.GetAllVendors)
			vendorRoute.GET("/search", controller.SearchVendors)
			vendorRoute.GET("/:id", controller.GetVendorMeta)
			vendorRoute.POST("/", controller.CreateVendorMeta)
			vendorRoute.PUT("/", controller.UpdateVendorMeta)
			vendorRoute.DELETE("/:id", controller.DeleteVendorMeta)
		}

		modelsRoute := apiRouter.Group("/models")
		modelsRoute.Use(middleware.AdminAuth())
		{
			modelsRoute.GET("/sync_upstream/preview", controller.SyncUpstreamPreview)
			modelsRoute.POST("/sync_upstream", controller.SyncUpstreamModels)
			modelsRoute.GET("/missing", controller.GetMissingModels)
			modelsRoute.GET("/", controller.GetAllModelsMeta)
			modelsRoute.GET("/search", controller.SearchModelsMeta)
			modelsRoute.GET("/:id", controller.GetModelMeta)
			modelsRoute.POST("/", controller.CreateModelMeta)
			modelsRoute.PUT("/", controller.UpdateModelMeta)
			modelsRoute.DELETE("/:id", controller.DeleteModelMeta)
		}

		// Deployments (model deployment management)
		deploymentsRoute := apiRouter.Group("/deployments")
		deploymentsRoute.Use(middleware.AdminAuth())
		{
			deploymentsRoute.GET("/settings", controller.GetModelDeploymentSettings)
			deploymentsRoute.POST("/settings/test-connection", controller.TestIoNetConnection)
			deploymentsRoute.GET("/", controller.GetAllDeployments)
			deploymentsRoute.GET("/search", controller.SearchDeployments)
			deploymentsRoute.POST("/test-connection", controller.TestIoNetConnection)
			deploymentsRoute.GET("/hardware-types", controller.GetHardwareTypes)
			deploymentsRoute.GET("/locations", controller.GetLocations)
			deploymentsRoute.GET("/available-replicas", controller.GetAvailableReplicas)
			deploymentsRoute.POST("/price-estimation", controller.GetPriceEstimation)
			deploymentsRoute.GET("/check-name", controller.CheckClusterNameAvailability)
			deploymentsRoute.POST("/", controller.CreateDeployment)

			deploymentsRoute.GET("/:id", controller.GetDeployment)
			deploymentsRoute.GET("/:id/logs", controller.GetDeploymentLogs)
			deploymentsRoute.GET("/:id/containers", controller.ListDeploymentContainers)
			deploymentsRoute.GET("/:id/containers/:container_id", controller.GetContainerDetails)
			deploymentsRoute.PUT("/:id", controller.UpdateDeployment)
			deploymentsRoute.PUT("/:id/name", controller.UpdateDeploymentName)
			deploymentsRoute.POST("/:id/extend", controller.ExtendDeployment)
			deploymentsRoute.DELETE("/:id", controller.DeleteDeployment)
		}
	}
}
