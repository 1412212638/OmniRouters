package router

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestViduQ4NativeLifecycle(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}, &model.Task{}, &model.Log{}))
	originalAdaptor := service.GetTaskAdaptorFunc
	service.GetTaskAdaptorFunc = func(platform constant.TaskPlatform) service.TaskPollingAdaptor {
		return relay.GetTaskAdaptor(platform)
	}
	t.Cleanup(func() { service.GetTaskAdaptorFunc = originalAdaptor })
	service.InitHttpClient()
	user := model.User{Username: "q4owner", Quota: 50000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "q4testkey", Name: "test", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)
	other := model.User{Username: "q4other", AffCode: "q4test", Quota: 50000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&other).Error)
	otherToken := model.Token{Key: "q4othertestkey", Name: "other", UserId: other.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&otherToken).Error)

	var submissions, queries atomic.Int32
	cases := []struct{ path, extra string }{
		{"text2video", ""},
		{"img2video", `,"images":["https://media.example/first.jpg"],"is_rec":false`},
		{"start-end2video", `,"images":["https://media.example/first.jpg","https://media.example/end.jpg"]`},
		{"reference2video", `,"images":["https://media.example/reference.jpg"]`},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Token upstream-test" {
			t.Error("wrong channel authorization")
		}
		if r.Method == "POST" {
			n := submissions.Add(1)
			if int(n) > len(cases) || r.URL.Path != "/ent/v2/"+cases[n-1].path {
				t.Errorf("unexpected submission %s", r.URL.Path)
			}
			var req map[string]any
			if common.DecodeJson(r.Body, &req) != nil || req["audio"] != false || req["seed"] != float64(0) || req["action"] != nil || req["model"] != "viduq4-preview" {
				t.Errorf("invalid Q4 request %v", req)
			}
			fmt.Fprintf(w, `{"task_id":"private_%d","state":"created","credits":80,"secret":"internal"}`, n)
			return
		}
		switch r.URL.Path {
		case "/ent/v2/tasks/private_1/creations":
			switch queries.Add(1) {
			case 1:
				fmt.Fprint(w, `{"state":"queueing","payload":"order"}`)
				return
			case 2:
				fmt.Fprint(w, `{"state":"processing","payload":"order"}`)
				return
			}
			fmt.Fprint(w, `{"id":"private_1","state":"success","credits":50,"payload":"order","secret":"internal","creations":[{"id":"clip","url":"https://media.example/a.mp4","cover_url":"https://media.example/a.jpg","secret":"internal"}]}`)
		case "/ent/v2/tasks/private_2/creations":
			fmt.Fprint(w, `{"state":"failed","err_code":"invalid_image"}`)
		case "/ent/v2/tasks/private_3/creations":
			fmt.Fprint(w, `{"state":"success","credits":0,"creations":[{"url":"https://media.example/b.mp4"}]}`)
		case "/ent/v2/tasks/private_4/creations":
			fmt.Fprint(w, `{"state":"success","creations":[{"url":"https://media.example/c.mp4"}]}`)
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	ch := model.Channel{Name: "vidu", Type: constant.ChannelTypeTaskPlugin, Key: "upstream-test", Models: "viduq4-preview", Group: "default", BaseURL: &server.URL, Status: common.ChannelStatusEnabled, Setting: common.GetPointer(`{"task_plugin_key":"vidu"}`)}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, ch.AddAbilities(nil))
	engine := gin.New()
	SetTaskPluginProtocolRouter(engine)
	call := func(method, path, body, auth string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/ent/v2/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", auth)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, w.Body.String())
		require.NotContains(t, w.Body.String(), "private_")
		require.NotContains(t, w.Body.String(), "internal")
		var data map[string]any
		require.NoError(t, common.Unmarshal(w.Body.Bytes(), &data))
		return data
	}
	auth := "Token sk-" + token.Key
	const base = `{"model":"viduq4-preview","prompt":"dawn","seed":0,"audio":false,"payload":"order"`
	call("POST", "text2video", base+"}", "", 401)
	call("POST", "text2video", `{"model":"viduq2"}`, auth, 400)
	call("POST", "reference2video", base+"}", auth, 400)
	call("POST", "img2video", base+`,"action":"text_to_video"}`, auth, 400)
	call("POST", "text2video", base+`,"duration":17}`, auth, 400)
	agent := model.Task{TaskID: "task_other_model", UserId: user.Id, Platform: "vidu", Status: model.TaskStatusSuccess}
	agent.Properties.OriginModelName = "agent-mv-1.0"
	require.NoError(t, model.DB.Create(&agent).Error)
	call("GET", "tasks/"+agent.TaskID+"/creations", "", auth, 404)
	require.Zero(t, submissions.Load())
	load := func(id string) *model.Task {
		t.Helper()
		task, exists, err := model.GetByTaskId(user.Id, id)
		require.NoError(t, err)
		require.True(t, exists)
		return task
	}
	for i, tc := range cases {
		data := call("POST", tc.path, base+tc.extra+"}", auth, 200)
		id, _ := data["task_id"].(string)
		require.True(t, strings.HasPrefix(id, "task_"))
		require.Equal(t, "created", data["state"])
		require.EqualValues(t, 80, data["credits"])
		require.Equal(t, "order", data["payload"])
		query := "tasks/" + id + "/creations"
		require.Equal(t, "created", call("GET", query, "", auth, 200)["state"])
		poll := func() map[string]any {
			t.Helper()
			task := load(id)
			upstream := task.GetUpstreamTaskID()
			require.NoError(t, service.UpdateVideoTasks(t.Context(), task.Platform, map[int][]string{ch.Id: {upstream}}, map[string]*model.Task{upstream: task}))
			return call("GET", query, "", "Bearer "+token.Key, 200)
		}
		require.Equal(t, common.QuotaRound(80*0.05*common.QuotaPerUnit), load(id).Quota)
		if i == 0 {
			call("GET", query, "", "Token "+otherToken.Key, 404)
			require.Equal(t, "queueing", poll()["state"])
			require.Equal(t, "processing", poll()["state"])
		}
		result := poll()
		require.Equal(t, id, result["id"])
		switch i {
		case 0:
			require.Equal(t, "success", result["state"])
			require.Equal(t, "order", result["payload"])
			require.EqualValues(t, 50, result["credits"])
			require.Contains(t, result["creations"], map[string]any{"id": "clip", "url": "https://media.example/a.mp4", "cover_url": "https://media.example/a.jpg"})
			require.Equal(t, common.QuotaRound(50*0.05*common.QuotaPerUnit), load(id).Quota)
		case 1:
			require.Equal(t, "failed", result["state"])
			require.Equal(t, "invalid_image", result["err_code"])
			require.Zero(t, load(id).Quota)
		case 2:
			require.EqualValues(t, 0, result["credits"])
			require.Zero(t, load(id).Quota)
		case 3:
			require.NotContains(t, result, "credits")
			require.Equal(t, common.QuotaRound(80*0.05*common.QuotaPerUnit), load(id).Quota)
		}
	}
	require.EqualValues(t, len(cases), submissions.Load())
	remaining, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, user.Quota-common.QuotaRound((50+80)*0.05*common.QuotaPerUnit), remaining)
}
