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
	"github.com/QuantumNous/new-api/model"
	_ "github.com/QuantumNous/new-api/plugins"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type magiCDN struct{ t *testing.T }

func (cdn magiCDN) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() != "https://media.example/new.mp4" || r.Header.Get("Authorization") != "" {
		cdn.t.Error("expected a refreshed video URL and no channel credentials")
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"video/mp4"}}, Body: io.NopCloser(strings.NewReader("signed-video"))}, nil
}

func TestMagiVideoLifecycle(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Channel{}, &model.Task{}, &model.MagiSubmission{}, &model.Log{}))
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	originalAdaptor := service.GetTaskAdaptorFunc
	originalRetries := common.RetryTimes
	originalAddress, originalSecret := system_setting.TaskPublicAddress, common.CryptoSecret
	system_setting.TaskPublicAddress, common.CryptoSecret = "https://gateway.example", "magi-local-test"
	t.Cleanup(func() {
		system_setting.TaskPublicAddress, common.CryptoSecret = originalAddress, originalSecret
		*settings = saved
		service.GetTaskAdaptorFunc = originalAdaptor
		common.RetryTimes = originalRetries
	})
	settings.PluginBillingExpr = map[string]string{"magi::magi-2": `tier("usage", u("seconds") * 0.1)`}
	service.GetTaskAdaptorFunc = func(platform constant.TaskPlatform) service.TaskPollingAdaptor { return relay.GetTaskAdaptor(platform) }
	common.RetryTimes = 3
	service.InitHttpClient()
	// The mock CDN transport needs no DNS lookup for the reserved .example host.
	fetchSettings := system_setting.GetFetchSetting()
	filter := fetchSettings.ApplyIPFilterForDomain
	fetchSettings.ApplyIPFilterForDomain = false
	t.Cleanup(func() { fetchSettings.ApplyIPFilterForDomain = filter })
	fetch := service.GetSSRFProtectedHTTPClient()
	originalTransport := fetch.Transport
	fetch.Transport = magiCDN{t}
	t.Cleanup(func() { fetch.Transport = originalTransport })
	user := model.User{Username: "magiowner", Quota: 10000000, Group: "default", Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&user).Error)
	token := model.Token{Key: "magitestkey", Name: "test", UserId: user.Id, ExpiredTime: -1, UnlimitedQuota: true, Status: common.TokenStatusEnabled}
	require.NoError(t, model.DB.Create(&token).Error)
	const native = "/v2/generations"
	const ark = "/compatible/ark/api/v3/contents/generations/tasks"
	const text = `{"model":"magi-2","parts":[{"type":"text","text":"coast"}],"duration":5,"aspectRatio":"16:9","generateAudio":false,"seed":0}`
	const frames = `{"model":"magi-2","content":[{"type":"text","text":"coast"},{"type":"image_url","role":"first_frame","image_url":{"url":"https://media.example/start.jpg"}},{"type":"image_url","role":"last_frame","image_url":{"url":"https://media.example/end.jpg"}}],"duration":4,"ratio":"9:16","generate_audio":false}`
	var creates, queries, refreshes, recoveredQueries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer upstream-test" {
			t.Error("wrong channel authorization")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/miga" + native, "/miga" + ark:
			count := creates.Add(1)
			if !strings.HasPrefix(r.Header.Get("Idempotency-Key"), "task_") {
				t.Error("missing DMC replay protection")
			}
			var req map[string]any
			if err := common.DecodeJson(r.Body, &req); err != nil {
				t.Error(err)
			}
			if count == 1 && (req["generateAudio"] != false || req["seed"] != float64(0)) {
				t.Errorf("lost explicit values: %v", req)
			}
			if count == 2 && req["generate_audio"] != false {
				t.Error("lost Ark audio preference")
			}
			fmt.Fprintf(w, `{"id":"up_%d"}`, count)
		case "/miga" + native + "/up_1":
			if queries.Add(1) == 1 {
				fmt.Fprint(w, `{"id":"up_1","status":"processing"}`)
				return
			}
			fmt.Fprint(w, `{"id":"up_1","status":"succeeded","output":{"videoUrl":"/v1/tasks/up_1/artifacts/video/content"}}`)
		case "/miga" + ark + "/up_2":
			fmt.Fprint(w, `{"id":"up_2","status":"succeeded","content":{"video_url":"/v1/tasks/up_2/artifacts/video/content"}}`)
		case "/v1/tasks/up_1/artifacts/video/content", "/v1/tasks/up_2/artifacts/video/content":
			w.Header().Set("Content-Type", "video/mp4")
			fmt.Fprint(w, "mock-video")
		case native:
			attempt := creates.Add(1)
			if r.Header.Get("Idempotency-Key") != "" {
				t.Error("unexpected header")
			}
			if attempt == 4 {
				w.WriteHeader(http.StatusAccepted)
				fmt.Fprint(w, `{"id":"9223372036854775806"}`)
				return
			}
			if attempt == 6 {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"details":{"generation_id":"123456789"}}`)
				return
			}
			w.WriteHeader(http.StatusBadGateway)
		case native + "/123456789":
			if recoveredQueries.Add(1) == 1 {
				fmt.Fprint(w, `{"id":"123456789","status":"succeeded","output":{"videoUrl":null}}`)
				return
			}
			fmt.Fprint(w, `{"id":"123456789","status":"succeeded","output":{"videoUrl":"https://media.example/new.mp4"}}`)
		case native + "/9223372036854775806":
			if refreshes.Add(1) == 1 {
				fmt.Fprint(w, `{"id":"9223372036854775806","status":"succeeded","output":{"videoUrl":"https://media.example/old.mp4","urlExpiresAt":"2020-01-01T00:00:00Z"}}`)
				return
			}
			fmt.Fprint(w, `{"id":"9223372036854775806","status":"succeeded","output":{"videoUrl":"https://media.example/new.mp4"}}`)
		case ark:
			creates.Add(1)
			fmt.Fprint(w, `{"id":"987654321"}`)
		case ark + "/987654321":
			fmt.Fprint(w, `{"id":"987654321","status":"expired","error":{"code":"Expired","message":"expired"}}`)
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	base := server.URL + "/miga"
	ch := model.Channel{Name: "magi", Type: constant.ChannelTypeTaskPlugin, Key: "upstream-test", Models: "magi-2", Group: "default", BaseURL: &base, Status: common.ChannelStatusEnabled, Setting: common.GetPointer(`{"task_plugin_key":"magi"}`)}
	require.NoError(t, model.DB.Create(&ch).Error)
	require.NoError(t, ch.AddAbilities(nil))
	engine := gin.New()
	SetTaskPluginProtocolRouter(engine)
	SetTaskRouter(engine)
	call := func(method, path, body, key string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token.Key)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, w.Body.String())
		return w.Body.String()
	}
	create := func(path, body, key string) string {
		t.Helper()
		response := call("POST", path, body, key, 200)
		var data map[string]string
		require.NoError(t, common.UnmarshalJsonStr(response, &data))
		require.Len(t, data, 1)
		require.True(t, strings.HasPrefix(data["id"], "task_"))
		return data["id"]
	}
	for _, value := range []string{"3", "31", "4.5", "0", "18446744073686646784", `"5"`} {
		body := strings.Replace(text, `"duration":5`, `"duration":`+value, 1)
		response := call("POST", "/miga"+native, body, "", 400)
		require.Contains(t, response, `"code":"invalid_parameter"`)
		require.Contains(t, response, `"details":{"duration":`)
	}
	for _, body := range []string{
		strings.Replace(frames, "coast", " ", 1),
		strings.Replace(frames, "https://", "http://", 1),
		strings.Replace(frames, "first_frame", "last_frame", 1),
		strings.Replace(frames, "last_frame", "reference_image", 1),
	} {
		response := call("POST", "/miga"+ark, body, "", 400)
		require.Contains(t, response, `"error":{"code":"InvalidParameter"`)
		require.Contains(t, response, `"request_id"`)
	}
	for media, limit := range map[string]int{"image": 10, "video": 5, "audio": 5} {
		ref := fmt.Sprintf(`{"type":"reference_%s","%s":{"url":"https://media.example/ref"}},`, media, media)
		body := strings.Replace(text, "[", "["+strings.Repeat(ref, limit+1), 1)
		call("POST", "/miga"+native, body, "", 400)
	}
	require.Zero(t, creates.Load())
	id := create("/miga"+native, text, "original")
	require.Equal(t, id, create("/miga"+native, text, "original"))
	call("POST", "/miga"+native, strings.Replace(text, "coast", "other", 1), "original", 400)
	require.EqualValues(t, 1, creates.Load())
	poll := func(id string) {
		t.Helper()
		task, exists, err := model.GetByTaskId(user.Id, id)
		require.NoError(t, err)
		require.True(t, exists)
		upstream := task.GetUpstreamTaskID()
		require.NoError(t, service.UpdateVideoTasks(t.Context(), task.Platform, map[int][]string{ch.Id: {upstream}}, map[string]*model.Task{upstream: task}))
	}
	poll(id)
	require.Contains(t, call("GET", "/miga"+native+"/"+id, "", "", 200), "processing")
	poll(id)
	path := "/v1/tasks/" + id + "/artifacts/video/content"
	result := call("GET", native+"/"+id, "", "", 200)
	require.Contains(t, result, path)
	require.NotContains(t, result, "up_1")
	require.Equal(t, "mock-video", call("GET", path, "", "", 200))
	artifacts := call("GET", "/v1/tasks/"+id+"/artifacts", "", "", 200)
	signed, err := service.BuildTaskArtifactContentURL(id, "video")
	require.NoError(t, err)
	require.Contains(t, artifacts, signed)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest("GET", signed, nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "mock-video", w.Body.String())
	call("GET", "/miga"+ark+"/"+id, "", "", 404)
	second := create("/miga"+ark, frames, "frames")
	poll(second)
	require.Contains(t, call("GET", "/miga"+ark+"/"+second, "", "", 200), `"video_url":"/v1/tasks/`+second)
	require.Equal(t, "mock-video", call("GET", "/v1/videos/"+second+"/content", "", "", 200))
	var updated model.User
	require.NoError(t, model.DB.First(&updated, user.Id).Error)
	require.Equal(t, user.Quota-common.QuotaRound(0.9*common.QuotaPerUnit), updated.Quota)
	require.NoError(t, model.DB.Model(&ch).Update("base_url", server.URL).Error)
	call("POST", native, text, "ambiguous", 502)
	call("POST", native, text, "ambiguous", 409)
	require.EqualValues(t, 3, creates.Load())
	refs := `{"model":"magi-2","parts":[{"type":"text","text":"morning"},{"type":"reference_image","image":{"url":"https://media.example/1.jpg"}},{"type":"reference_video","video":{"url":"https://media.example/2.mp4"}},{"type":"reference_audio","audio":{"url":"https://media.example/3.mp3"}}],"duration":4,"aspectRatio":"16:9"}`
	official := create("/miga"+native, refs, "refs")
	poll(official)
	require.NotContains(t, call("GET", native+"/"+official, "", "", 200), "media.example")
	require.Equal(t, "signed-video", call("GET", "/v1/videos/"+official+"/content", "", "", 200))
	require.EqualValues(t, 2, refreshes.Load())
	video := `{"model":"magi-2","prompt":"coast","input_reference":"https://media.example/start.jpg","seconds":"5","aspect_ratio":"9:16"}`
	var submitted struct {
		ID string `json:"id"`
	}
	response := call("POST", "/v1/videos", video, "video", 200)
	require.NoError(t, common.UnmarshalJsonStr(response, &submitted))
	require.NotEmpty(t, submitted.ID)
	require.Contains(t, call("POST", "/v1/videos", video, "video", 200), submitted.ID)
	poll(submitted.ID)
	require.Contains(t, call("GET", ark+"/"+submitted.ID, "", "", 200), `"status":"expired"`)
	require.Contains(t, call("GET", "/v1/videos/"+submitted.ID, "", "", 200), `"status":"failed"`)
	require.NoError(t, model.DB.First(&updated, user.Id).Error)
	require.Equal(t, user.Quota-common.QuotaRound(1.3*common.QuotaPerUnit), updated.Quota)
	recovered := create("/miga"+native, text, "recovered")
	require.EqualValues(t, 6, creates.Load())
	poll(recovered)
	require.NotContains(t, call("GET", native+"/"+recovered, "", "", 200), "/artifacts/video/content")
	poll(recovered)
	require.Contains(t, call("GET", native+"/"+recovered, "", "", 200), "/artifacts/video/content")
	require.NoError(t, model.DB.First(&updated, user.Id).Error)
	require.Equal(t, user.Quota-common.QuotaRound(1.8*common.QuotaPerUnit), updated.Quota)
}
