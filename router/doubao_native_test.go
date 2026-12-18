package router

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSeedanceChannelParameters(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}, &model.Task{}, &model.Log{}, &model.AuditLog{}))
	service.InitHttpClient()
	const name = "doubao-seedance-2.5"
	const version = "doubao-seedance-2-5-260628"
	const path = "/api/v3/contents/generations/tasks"
	cfg := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := cfg.PluginBillingExpr
	t.Cleanup(func() { cfg.PluginBillingExpr = saved })
	cfg.PluginBillingExpr = map[string]string{billing_setting.PluginBillingExprKey("doubao", name): `tier("base", 1)`}
	user := model.User{Username: "fixture", Quota: 50000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "mockseed", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/ent"+path {
			t.Errorf("unexpected submission %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := common.DecodeJson(r.Body, &body); err != nil {
			t.Error(err)
		}
		if body["model"] != version || body["moderation"] != "disabled" || body["generate_audio"] != false || body["duration"] != float64(5) {
			t.Errorf("unexpected upstream request %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"cgt-local-%v"}`, body["seed"])
	}))
	defer server.Close()
	base := server.URL + "/ent"
	override := `{"moderation":"disabled"}`
	ch := model.Channel{
		Name: "Seedance-Vidu", Type: constant.ChannelTypeDoubaoVideo, Models: name,
		Key: "local-only", Group: "default", BaseURL: &base,
		Status: common.ChannelStatusEnabled, ParamOverride: &override,
	}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, ch.AddAbilities(nil))
	engine := gin.New()
	SetApiRouter(engine)
	for i, extra := range []string{"", `,"moderation":"enabled"`} {
		payload := fmt.Sprintf(`{"model":"%s","seed":%d,"content":[{"type":"text","text":"sunrise"}],"duration":5,"generate_audio":false%s}`, name, i, extra)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(payload))
		req.Header.Set("Authorization", "Bearer sk-"+token.Key)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Contains(t, rec.Body.String(), "task_")
		require.NotContains(t, rec.Body.String(), "moderation")
	}
}

func TestDoubaoNativeTasksOutsideGlobalIPLimit(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Task{}, &model.AuditLog{}))
	user := model.User{Username: "poller", Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "pollfixture", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)
	task := model.Task{TaskID: "task_poll", Platform: "doubao", UserId: user.Id, Status: model.TaskStatusInProgress}
	task.Properties.OriginModelName = "doubao-seedance-2.5"
	require.NoError(t, model.DB.Create(&task).Error)

	// Exhaust the in-memory GA budget for every request, including the first.
	enabled, count := common.GlobalApiRateLimitEnable, common.GlobalApiRateLimitNum
	common.GlobalApiRateLimitEnable, common.GlobalApiRateLimitNum = true, 0
	t.Cleanup(func() {
		common.GlobalApiRateLimitEnable, common.GlobalApiRateLimitNum = enabled, count
	})
	engine := gin.New()
	SetApiRouter(engine)
	call := func(method, path, key string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if key != "" {
			req.Header.Set("Authorization", "Bearer sk-"+key)
		}
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, req)
		require.Equal(t, status, response.Code, response.Body.String())
		return response
	}

	const path = "/api/v3/contents/generations/tasks"
	blocked := call(http.MethodGet, "/api/notice", "", http.StatusTooManyRequests)
	require.Equal(t, "GA", blocked.Header().Get("X-RateLimit-Scope"))
	call(http.MethodPost, path, "", http.StatusUnauthorized)
	call(http.MethodPost, path, token.Key, http.StatusUnsupportedMediaType)
	call(http.MethodGet, path+"/"+task.TaskID, "", http.StatusUnauthorized)
	call(http.MethodGet, path+"/missing", token.Key, http.StatusNotFound)
	for range 3 {
		response := call(http.MethodGet, path+"/"+task.TaskID, token.Key, http.StatusOK)
		var result map[string]any
		require.NoError(t, common.Unmarshal(response.Body.Bytes(), &result))
		require.Equal(t, task.TaskID, result["id"])
		require.Equal(t, "running", result["status"])
	}
}
