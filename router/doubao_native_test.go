package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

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
