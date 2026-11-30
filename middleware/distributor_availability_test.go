package middleware

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func availabilityTestDB(t *testing.T, dialect string) *gorm.DB {
	t.Helper()
	dsn := "local"
	if dialect != "sqlite" {
		dsn = os.Getenv("TEST_" + strings.ToUpper(dialect) + "_DSN")
		if dsn == "" {
			t.Skip("database test DSN not configured")
		}
	}
	previousDB, previousMain, previousLog := model.DB, common.MainDatabaseType(), common.LogDatabaseType()
	previousPath, previousMaster := common.SQLitePath, common.IsMasterNode
	previousCache, previousRedis := common.MemoryCacheEnabled, common.RedisEnabled
	t.Setenv("SQL_DSN", dsn)
	common.SQLitePath, common.IsMasterNode = filepath.Join(t.TempDir(), "routing.db"), false
	common.RedisEnabled = false
	t.Cleanup(func() {
		model.DB = previousDB
		common.SetDatabaseTypes(previousMain, previousLog)
		common.SQLitePath, common.IsMasterNode = previousPath, previousMaster
		common.MemoryCacheEnabled, common.RedisEnabled = previousCache, previousRedis
		if previousDB != nil {
			model.InitChannelCache()
		}
	})
	require.NoError(t, model.InitDB())
	db := model.DB
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, sqlDB.Close()) })
	// Restrict all DDL and fixture data to tables unique to this run.
	db.Config.NamingStrategy = schema.NamingStrategy{TablePrefix: "routing_" + common.GetUUID()[:12] + "_"}
	t.Cleanup(func() { assert.NoError(t, db.Migrator().DropTable(&model.Ability{}, &model.Channel{})) })
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.Ability{}))
	t.Cleanup(func() {
		for _, table := range []any{&model.Ability{}, &model.Channel{}} {
			assert.NoError(t, db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error)
		}
		common.MemoryCacheEnabled = true
		model.InitChannelCache()
	})
	return db
}

func TestDistributeModelAvailability(t *testing.T) {
	require.NoError(t, i18n.Init())
	originalAuto, originalUsable, originalRatios := setting.AutoGroups2JsonString(), setting.UserUsableGroups2JSONString(), ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() {
		assert.NoError(t, setting.UpdateAutoGroupsByJsonString(originalAuto))
		assert.NoError(t, setting.UpdateUserUsableGroupsByJSONString(originalUsable))
		assert.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(originalRatios))
	})
	require.NoError(t, setting.UpdateAutoGroupsByJsonString(`["default","vip","private"]`))
	require.NoError(t, setting.UpdateUserUsableGroupsByJSONString(`{"default":"Default","vip":"VIP"}`))
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(`{"default":1,"vip":1,"private":1}`))

	source, err := builtinplugins.Source("hailuo")
	require.NoError(t, err)
	registry := jsplugin.NewRegistry()
	_, err = registry.RegisterFactory(source, jsplugin.Options{Key: "hailuo"})
	require.NoError(t, err)
	previousRegistry := jsplugin.DefaultRegistry
	jsplugin.DefaultRegistry = registry
	t.Cleanup(func() { jsplugin.DefaultRegistry = previousRegistry })

	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			db := availabilityTestDB(t, dialect)
			online := &model.Channel{Group: "default", Models: "online", Type: constant.ChannelTypeOpenAI}
			private := &model.Channel{Group: "private", Models: "private-only", Type: constant.ChannelTypeOpenAI}
			base := &model.Channel{Group: "vip", Models: "deepseek-flash", Type: constant.ChannelTypeOpenAI}
			wildcard := &model.Channel{Group: "vip", Models: "gemini-2.5-flash-thinking-*", Type: constant.ChannelTypeOpenAI}
			exact := &model.Channel{Group: "vip", Models: "gemini-2.5-flash-thinking-1024", Type: constant.ChannelTypeOpenAI}
			hailuo := &model.Channel{Group: "vip", Models: "MiniMax-Hailuo-2.3", Type: constant.ChannelTypeMiniMax}
			tools := &model.Channel{Group: "default", Models: constant.DeepSeekSearchModel + "," + constant.DeepSeekFetchModel, Type: constant.ChannelTypeDeepSeek}
			for _, channel := range []*model.Channel{online, private, base, wildcard, exact, hailuo, tools,
				{Group: "default", Models: "auto-paused", Type: constant.ChannelTypeOpenAI, Status: common.ChannelStatusAutoDisabled},
				{Group: "vip", Models: "paused", Type: constant.ChannelTypeOpenAI, Status: common.ChannelStatusManuallyDisabled},
				{Group: "vip", Models: "custom-route", Type: constant.ChannelTypeAdvancedCustom},
			} {
				channel.Key = "test"
				require.NoError(t, db.Create(channel).Error)
				require.NoError(t, channel.AddAbilities(db))
			}
			for _, cache := range []bool{false, true} {
				common.MemoryCacheEnabled = cache
				model.InitChannelCache()
				for _, tc := range []struct {
					name, group, model, path             string
					tokenGroups, planGroups, extraGroups []string
					status                               int
					channel                              *model.Channel
					lookupFailure                        bool
					subscriptionMode                     string
					planModels                           []string
					pin                                  *model.Channel
				}{
					{name: "unknown", group: "default", model: "unknown", status: 404},
					{name: "configured in another group", group: "default", model: "private-only", path: "/v1/messages", status: 404},
					{name: "auto cannot inspect private group", group: "auto", model: "private-only", status: 404},
					{name: "auto can use extra permission", group: "auto", model: "private-only", extraGroups: []string{"private"}, status: 204, channel: private},
					{name: "token excludes configured group", group: "auto", model: "paused", tokenGroups: []string{"default"}, status: 404},
					{name: "subscription excludes configured group", group: "auto", model: "paused", planGroups: []string{"default"}, subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"paused"}, status: 404},
					{name: "subscription excludes online model", group: "default", model: "online", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, status: 403},
					{name: "subscription excludes disabled model", group: "default", model: "auto-paused", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, status: 403},
					{name: "subscription excludes missing model", group: "default", model: "unknown", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, status: 403},
					{name: "pinned channel respects subscription model list", group: "default", model: "online", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, pin: online, status: 403},
					{name: "subscription allows exact reasoning modifier", group: "vip", model: "deepseek-flash@effort:max", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"deepseek-flash@effort:max"}, status: 204, channel: base},
					{name: "subscription base excludes reasoning modifier", group: "vip", model: "deepseek-flash@effort:max", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"deepseek-flash"}, status: 403},
					{name: "quota subscription skips token plan model list", group: "default", model: "online", subscriptionMode: model.SubscriptionBillingModeQuota, planModels: []string{"other"}, status: 204, channel: online},
					{name: "subscription standalone search", group: "default", path: "/v1/tools/search", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, status: 204, channel: tools},
					{name: "subscription standalone fetch", group: "default", path: "/v1/tools/fetch", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"other"}, status: 204, channel: tools},
					{name: "automatically disabled", group: "default", model: "auto-paused", status: 503},
					{name: "manually disabled later group", group: "auto", model: "paused@effort:max", path: "/v1/messages", status: 503},
					{name: "path filter", group: "auto", model: "custom-route", status: 503},
					{name: "reasoning modifier base model", group: "auto", model: "deepseek-flash@effort:max", status: 204, channel: base},
					{name: "thinking budget wildcard", group: "vip", model: "gemini-2.5-flash-thinking-512", status: 204, channel: wildcard},
					{name: "exact model before wildcard", group: "vip", model: "gemini-2.5-flash-thinking-1024", status: 204, channel: exact},
					{name: "lookup error", group: "auto", model: "unknown", status: 503, lookupFailure: true},
					{name: "healthy group following lookup error", group: "auto", tokenGroups: []string{"vip", "default"}, model: "online", status: 204, lookupFailure: true, channel: online},
					{name: "canonical plugin model in later group", group: "auto", model: "minimax-hailuo-2.3", path: "/v1/responses", status: 204, channel: hailuo},
					{name: "subscription allows canonical plugin model", group: "auto", model: "minimax-hailuo-2.3", path: "/v1/responses", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"MiniMax-Hailuo-2.3"}, status: 204, channel: hailuo},
					{name: "subscription must include resolved plugin spelling", group: "auto", model: "minimax-hailuo-2.3", path: "/v1/responses", subscriptionMode: model.SubscriptionBillingModeToken, planModels: []string{"minimax-hailuo-2.3"}, status: 403},
					{name: "canonical plugin recovers after original lookup error", group: "auto", model: "minimax-hailuo-2.3", path: "/v1/responses", status: 204, lookupFailure: true, channel: hailuo},
					{name: "missing canonical plugin preserves original lookup error", group: "auto", model: "t2v-01", path: "/v1/responses", status: 503, lookupFailure: true},
					{name: "unconfigured plugin model", group: "auto", model: "T2V-01", path: "/v1/responses", status: 404},
					{name: "plugin preserves lookup failure", group: "auto", model: "T2V-01", path: "/v1/responses", status: 503, lookupFailure: true},
				} {
					t.Run(fmt.Sprintf("cache=%t/%s", cache, tc.name), func(t *testing.T) {
						queries := db.Callback().Query()
						abilityTable := db.NamingStrategy.TableName("Ability")
						availabilityQueries := 0
						failNext := tc.lookupFailure
						const callback = "test:observe_ability_lookup"
						require.NoError(t, queries.Before("gorm:query").Register(callback, func(tx *gorm.DB) {
							if tx.Statement.Table != abilityTable {
								return
							}
							if slices.Equal(tx.Statement.Selects, []string{"channel_id"}) {
								availabilityQueries++
							}
							if failNext {
								failNext = false
								tx.AddError(errors.New("channel lookup failed"))
							}
						}))
						t.Cleanup(func() { assert.NoError(t, queries.Remove(callback)) })
						path := common.GetStringIfEmpty(tc.path, "/v1/chat/completions")
						router := gin.New()
						router.Use(func(c *gin.Context) {
							common.SetContextKey(c, constant.ContextKeyUsingGroup, tc.group)
							common.SetContextKey(c, constant.ContextKeyUserGroup, "default")
							if tc.pin != nil {
								service.GetChannelConstraints(c).AddPin(dto.ChannelPin{ChannelId: tc.pin.Id, Source: dto.PinSourceToken})
							}
							if tc.subscriptionMode != "" {
								common.SetContextKey(c, constant.ContextKeyTokenKeyType, model.TokenKeyTypeSubscription)
								common.SetContextKey(c, constant.ContextKeySubscriptionBillingMode, tc.subscriptionMode)
								common.SetContextKey(c, constant.ContextKeySubscriptionAllowedModels, tc.planModels)
							}
							if tc.tokenGroups != nil {
								common.SetContextKey(c, constant.ContextKeyTokenAutoGroups, tc.tokenGroups)
							}
							if tc.planGroups != nil {
								common.SetContextKey(c, constant.ContextKeySubscriptionAllowedGroups, tc.planGroups)
							}
							if tc.extraGroups != nil {
								common.SetContextKey(c, constant.ContextKeyUserExtraGroups, tc.extraGroups)
							}
						})
						if path == "/v1/responses" {
							router.Use(RouteTaskPluginEndpoint(), PrepareTaskPluginEndpoint())
						}
						router.POST(path, Distribute(), func(c *gin.Context) {
							require.NotNil(t, tc.channel)
							assert.Equal(t, tc.channel.Id, common.GetContextKeyInt(c, constant.ContextKeyChannelId))
							if tc.group == "auto" {
								assert.Equal(t, tc.channel.Group, common.GetContextKeyString(c, constant.ContextKeyAutoGroup))
							}
							if tc.channel == hailuo {
								assert.Equal(t, "hailuo", c.GetString("expected_task_plugin_key"))
								assert.Equal(t, hailuo.Models, common.GetContextKeyString(c, constant.ContextKeyOriginalModel))
							}
							c.Status(http.StatusNoContent)
						})
						body, err := common.Marshal(map[string]string{"model": tc.model, "input": "test"})
						require.NoError(t, err)
						req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
						req.Header.Set("Content-Type", "application/json")
						req.Header.Set("Accept-Language", "en")
						w := httptest.NewRecorder()
						router.ServeHTTP(w, req)
						require.Equal(t, tc.status, w.Code, w.Body.String())
						// Cache hits, subscription denials and real selection errors must
						// not query disabled abilities. A final miss needs exactly one probe.
						wantAvailabilityQueries := 0
						if tc.status == http.StatusNotFound || (tc.status == http.StatusServiceUnavailable && (!tc.lookupFailure || cache)) {
							wantAvailabilityQueries = 1
						}
						assert.Equal(t, wantAvailabilityQueries, availabilityQueries, "model existence probes")
						assert.Equal(t, tc.lookupFailure && cache && tc.channel != nil, failNext)
						if tc.status == http.StatusForbidden {
							assert.Contains(t, w.Body.String(), `"code":"access_denied"`)
							assert.Contains(t, w.Body.String(), "is not included in this subscription")
							return
						}
						if tc.status == http.StatusNoContent {
							return
						}
						assert.Contains(t, w.Body.String(), `"code":"model_not_found"`)
						switch {
						case tc.lookupFailure:
							assert.Contains(t, w.Body.String(), "channel lookup failed")
							assert.NotContains(t, w.Body.String(), "auto(auto)")
							if !cache {
								assert.Contains(t, w.Body.String(), "auto(default)")
							}
						case tc.status == http.StatusNotFound:
							assert.Contains(t, w.Body.String(), "Model "+tc.model+" is not configured for any group available to this request")
							assert.NotContains(t, w.Body.String(), "hailuo")
						default:
							assert.Contains(t, w.Body.String(), "No available channel for model "+tc.model)
						}
					})
				}
			}
		})
	}
}
