package router

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestNativeResponsesLifecycle(t *testing.T) {
	setupRelayRouterTestDB(t)
	oldPricing := ratio_setting.ModelRatio2JSONString()
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{"gpt-4o":1}`))
	t.Cleanup(func() { require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(oldPricing)) })
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}, &model.Task{}, &model.ResponseOrigin{}, &model.Log{}))
	user := model.User{Username: "responsesowner", Quota: 10000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "responseownerkey", Name: "owner", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)
	other := model.Token{Key: "responseotherkey", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&other).Error)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		require.Equal(t, "Bearer private-upstream", r.Header.Get("Authorization"))
		require.Empty(t, r.URL.Query().Get("private_parameter"))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-New-Api-Version", "rc.47-private.1")
		w.Header().Set(common.RequestIdKey, "provider-id")
		w.Header().Set(common.UpstreamRequestIdKey, "nested-provider-id")
		switch r.URL.Path {
		case "/v1/responses":
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(string(body), `"background":true`) {
				fmt.Fprint(w, `{"id":"resp_bg","status":"queued"}`)
				return
			}
			if strings.Contains(string(body), `"previous_response_id":"resp_demo"`) {
				fmt.Fprint(w, `{"id":"resp_next","status":"completed","usage":{"input_tokens":2,"output_tokens":1,"total_tokens":3}}`)
				return
			}
			fmt.Fprint(w, `{"id":"resp_demo","object":"response","model":"gpt-4o","status":"completed","output":[],"usage":{"input_tokens":2,"output_tokens":1,"total_tokens":3}}`)
		case "/v1/responses/input_tokens":
			body, _ := io.ReadAll(r.Body)
			require.Contains(t, string(body), `"model":"gpt-4o"`)
			fmt.Fprint(w, `{"object":"response.input_tokens","input_tokens":5}`)
		case "/v1/responses/resp_demo":
			if r.URL.Query().Get("stream") == "true" {
				require.Equal(t, "4", r.URL.Query().Get("starting_after"))
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, "event: response.completed\ndata: {\"sequence_number\":5}\n\n")
				return
			}
			fmt.Fprint(w, `{"id":"resp_demo"}`)
		case "/v1/responses/resp_demo/input_items":
			fmt.Fprint(w, `{"data":[{"type":"function_call"}]}`)
		case "/v1/responses/resp_demo/cancel":
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"message":"already completed","type":"invalid_request_error"}}`)
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	channel := model.Channel{Name: "stored", Type: constant.ChannelTypeOpenAI, Models: "gpt-4o", Group: "default", Key: "private-upstream", BaseURL: &server.URL, Status: common.ChannelStatusEnabled, OtherSettings: `{"responses_operations":["retrieve","delete","input_items","input_tokens","resume","cancel","background"]}`}
	require.NoError(t, model.DB.Create(&channel).Error)
	require.NoError(t, channel.AddAbilities(nil))
	ordinary := model.Channel{Name: "generation-only", Type: constant.ChannelTypeOpenAI, Models: "gpt-4o", Group: "default", BaseURL: &server.URL, Key: "must-not-be-used", Priority: common.GetPointer(int64(10)), Status: common.ChannelStatusEnabled}
	require.NoError(t, model.DB.Create(&ordinary).Error)
	require.NoError(t, ordinary.AddAbilities(nil))
	engine := gin.New()
	var localID, upstreamID string
	engine.Use(middleware.RequestId(), middleware.Version(), func(c *gin.Context) {
		localID = c.GetString(common.RequestIdKey)
		c.Next()
		upstreamID = c.GetString(common.UpstreamRequestIdKey)
	})
	SetRelayRouter(engine)
	SetTaskPluginProtocolRouter(engine)
	call := func(method, path, body, key string, status int, part string) {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, r)
		require.Equal(t, status, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), part)
		headers := w.Result().Header
		require.NotEmpty(t, localID)
		require.Equal(t, []string{localID}, headers.Values(common.RequestIdKey))
		require.Equal(t, []string{common.Version}, headers.Values("X-New-Api-Version"))
		require.Empty(t, headers.Values(common.UpstreamRequestIdKey))
	}
	call("POST", "/v1/responses", `{"model":"gpt-4o","input":"hello","store":true}`, token.Key, 200, "resp_demo")
	require.Equal(t, "provider-id", upstreamID)
	origin, err := model.FindResponseOrigin("resp_demo", user.Id, 0, token.Id)
	require.NoError(t, err)
	require.Equal(t, channel.Id, origin.ChannelID)
	call("POST", "/v1/responses", `{"model":"gpt-4o","input":"next","previous_response_id":"resp_demo"}`, token.Key, 200, "resp_next")
	call("POST", "/v1/responses", `{"model":"gpt-4o","input":"background","background":true}`, token.Key, 200, "resp_bg")
	pending, err := model.FindResponseOrigin("resp_bg", user.Id, 0, token.Id)
	require.NoError(t, err)
	require.Equal(t, "pending", pending.BillingState)
	require.NotEmpty(t, pending.BillingSnapshot)
	call("DELETE", "/v1/responses/resp_bg", "", token.Key, 409, "response_in_progress")
	before, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	call("GET", "/v1/responses/resp_demo?private_parameter=excluded", "", token.Key, 200, "resp_demo")
	call("GET", "/v1/responses/resp_demo?stream=true&starting_after=4", "", token.Key, 200, "sequence_number")
	call("GET", "/v1/responses/resp_demo/input_items", "", token.Key, 200, "function_call")
	call("POST", "/v1/responses/resp_demo/cancel", "", token.Key, 400, "already completed")
	call("POST", "/v1/responses/input_tokens", `{"model":"gpt-4o","input":"hello"}`, token.Key, 200, "input_tokens")
	n := calls.Load()
	call("GET", "/v1/responses/resp_demo", "", other.Key, 404, "not_found")
	require.Equal(t, n, calls.Load())
	_, err = model.FindResponseOrigin("resp_demo", user.Id+1, 0, token.Id)
	require.Error(t, err)
	_, err = model.FindResponseOrigin("resp_demo", user.Id, 2, token.Id)
	require.Error(t, err)
	call("DELETE", "/v1/responses/resp_demo", "", token.Key, 200, "resp_demo")
	after, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, model.DB.Model(&channel).Update("key", "rotated-upstream").Error)
	n = calls.Load()
	call("GET", "/v1/responses/resp_demo", "", token.Key, 503, "origin_unavailable")
	require.Equal(t, n, calls.Load())
}
