package router

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type seed3DArchiveTransport struct{ t *testing.T }

func (transport seed3DArchiveTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() != "https://assets.example/model.zip" || r.Header.Get("Authorization") != "" {
		transport.t.Error("unexpected model archive request")
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/zip"}}, Body: io.NopCloser(strings.NewReader("archive fixture"))}, nil
}

func TestSeed3DNativeLifecycle(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}, &model.Task{}, &model.Log{}))
	original := service.GetTaskAdaptorFunc
	service.GetTaskAdaptorFunc = func(platform constant.TaskPlatform) service.TaskPollingAdaptor { return relay.GetTaskAdaptor(platform) }
	t.Cleanup(func() { service.GetTaskAdaptorFunc = original })
	service.InitHttpClient()
	address, secret := system_setting.TaskPublicAddress, common.CryptoSecret
	system_setting.TaskPublicAddress, common.CryptoSecret = "https://gateway.example", "local-archive-fixture"
	fetch := service.GetSSRFProtectedHTTPClient()
	transport := fetch.Transport
	fetch.Transport = seed3DArchiveTransport{t}
	settings := system_setting.GetFetchSetting()
	filter := settings.ApplyIPFilterForDomain
	settings.ApplyIPFilterForDomain = false // The fixture transport handles the reserved .example address.
	t.Cleanup(func() {
		settings.ApplyIPFilterForDomain = filter
		fetch.Transport = transport
		system_setting.TaskPublicAddress, common.CryptoSecret = address, secret
	})
	const alias = "doubao-seed3d-3.0"
	const version = "doubao-seed3d-3-0-261128"
	const path = "/api/v3/contents/generations/tasks"
	cfg := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := cfg.PluginBillingExpr
	t.Cleanup(func() { cfg.PluginBillingExpr = saved })
	setPrice := func(name, expr string) {
		cfg.PluginBillingExpr = map[string]string{billing_setting.PluginBillingExprKey("doubao", name): expr}
	}
	const expr = `tier("base", u("geometry_tokens") * 10 / 1000000 + u("texture_tokens") * 20 / 1000000)`
	user := model.User{Username: "meshowner", Quota: 50000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "meshfixture", Name: "test", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer ark-fixture" {
			t.Error("unexpected authorization")
		}
		if r.Method == "POST" && r.URL.Path == path {
			var body map[string]any
			if common.DecodeJson(r.Body, &body) != nil || body["model"] != version {
				t.Errorf("unexpected body %v", body)
			}
			switch body["file_format"] {
			case "usdz":
				if body["geometry_quality"] != "high" || body["texture_resolution"] != "4k" {
					t.Error("missing textured model options")
				}
			case "usd":
				if body["preserve_uv"] != false || body["geometry_quality"] != nil || body["texture_resolution"] != "8k" {
					t.Error("unexpected mesh texturing options")
				}
			default:
				if body["texture"] != false || body["geometry_quality"] != "high" {
					t.Error("missing mesh-only options")
				}
			}
			fmt.Fprintf(w, `{"id":"ark-%s"}`, body["file_format"])
			return
		}
		id := strings.TrimPrefix(r.URL.Path, path+"/")
		switch id {
		case "ark-glb":
			fmt.Fprint(w, `{"status":"succeeded","content":{"file_url":"https://assets.example/model.zip"},"usage":{"completion_tokens":18000,"completion_tokens_details":{"geometry_tokens":18000,"texture_tokens":0}}}`)
		case "ark-obj":
			fmt.Fprint(w, `{"status":"failed","error":{"message":"invalid image"}}`)
		case "ark-fbx":
			fmt.Fprint(w, `{"status":"succeeded","content":{"file_url":"https://assets.example/model.zip"},"usage":{"completion_tokens_details":{"texture_tokens":0}}}`)
		case "ark-stl":
			fmt.Fprint(w, `{"status":"succeeded","content":{"file_url":"https://assets.example/model.zip"},"usage":{"completion_tokens_details":{"geometry_tokens":0,"texture_tokens":0}}}`)
		case "ark-usdz":
			fmt.Fprint(w, `{"status":"succeeded","content":{"file_url":"https://assets.example/model.zip"},"usage":{"completion_tokens":42000,"completion_tokens_details":{"geometry_tokens":18000,"texture_tokens":24000}}}`)
		case "ark-usd":
			fmt.Fprint(w, `{"status":"succeeded","content":{"file_url":"https://assets.example/model.zip"},"usage":{"completion_tokens":24000,"completion_tokens_details":{"geometry_tokens":0,"texture_tokens":24000}}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()
	ch := model.Channel{Name: "seed3d", Type: constant.ChannelTypeDoubaoVideo, Key: "ark-fixture", Models: alias + "," + version, Group: "default", BaseURL: &server.URL, Status: common.ChannelStatusEnabled}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, ch.AddAbilities(nil))
	engine := gin.New()
	SetApiRouter(engine)
	SetTaskRouter(engine)
	call := func(method, url, body string, code int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer sk-"+token.Key)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		require.Equal(t, code, w.Code, w.Body.String())
		var data map[string]any
		require.NoError(t, common.Unmarshal(w.Body.Bytes(), &data))
		return data
	}
	const request = `{"model":"%s","content":[{"type":"image_url","image_url":{"url":"https://media.example/front.png"}}],"texture":false,"geometry_quality":"high","file_format":"%s"}`
	load := func(id string) *model.Task {
		task, ok, err := model.GetByTaskId(user.Id, id)
		require.NoError(t, err)
		require.True(t, ok)
		return task
	}
	setPrice(version, expr)
	call("POST", path, strings.Replace(fmt.Sprintf(request, alias, "glb"), "high", "invalid", 1), 400)
	const textured = `{"model":"%s","content":[{"type":"image_url","image_url":{"url":"https://media.example/front.png"}}],"geometry_quality":"high","texture_resolution":"4k","file_format":"%s"}`
	const mesh = `{"model":"%s","content":[{"type":"file_url","role":"mesh_to_texture","file_url":{"url":"https://media.example/mesh.glb"}},{"type":"image_url","image_url":{"url":"https://media.example/front.png"}}],"preserve_uv":false,"texture_resolution":"8k","file_format":"%s"}`
	for _, tc := range []struct {
		name, format, status, body, priceModel string
		reservation, cost                      float64
	}{
		{alias, "glb", "succeeded", request, version, 0.34, 0.18},
		{version, "obj", "failed", request, version, 0.34, 0},
		{alias, "fbx", "succeeded", request, version, 0.34, 0.34},
		{alias, "stl", "succeeded", request, version, 0.34, 0},
		{alias, "usdz", "succeeded", textured, alias, 0.82, 0.66},
		{version, "usd", "succeeded", mesh, version, 0.72, 0.48},
	} {
		setPrice(tc.priceModel, expr)
		data := call("POST", path, fmt.Sprintf(tc.body, tc.name, tc.format), 200)
		id, _ := data["id"].(string)
		require.True(t, strings.HasPrefix(id, "task_"))
		task := load(id)
		require.Equal(t, "queued", call("GET", path+"/"+id, "", 200)["status"])
		require.Equal(t, common.QuotaRound(tc.reservation*common.QuotaPerUnit), task.Quota)
		setPrice(tc.priceModel, `tier("base", u("geometry_tokens") * 100 / 1000000)`)
		upstream := task.GetUpstreamTaskID()
		require.NoError(t, service.UpdateVideoTasks(t.Context(), task.Platform, map[int][]string{ch.Id: {upstream}}, map[string]*model.Task{upstream: task}))
		output := call("GET", path+"/"+id, "", 200)
		require.Equal(t, tc.status, output["status"])
		require.Equal(t, id, output["id"])
		require.Equal(t, tc.name, output["model"])
		stored := load(id)
		require.Equal(t, common.QuotaRound(tc.cost*common.QuotaPerUnit), stored.Quota)
		if tc.format == "fbx" {
			require.Contains(t, string(stored.PrivateData.PluginState), "reconciliation_pending")
		}
		if tc.status == "succeeded" {
			require.Equal(t, map[string]any{"file_url": "https://assets.example/model.zip"}, output["content"])
			files := call("GET", "/v1/tasks/"+id+"/artifacts", "", 200)["artifacts"].([]any)
			require.Len(t, files, 1)
			file := files[0].(map[string]any)
			require.Equal(t, "file", file["type"])
			require.Equal(t, "model", file["key"])
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, httptest.NewRequest("GET", file["content_url"].(string), nil))
			require.Equal(t, 200, w.Code)
			require.Equal(t, "archive fixture", w.Body.String())
			require.Contains(t, w.Header().Get("Content-Disposition"), "model.zip")
		}
	}
	balance, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, user.Quota-common.QuotaRound(1.66*common.QuotaPerUnit), balance)
}
