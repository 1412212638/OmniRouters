package plugins_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
	taskplugin "github.com/QuantumNous/new-api/relay/channel/task/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSeedAudioNativeGeneration(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	const alias = "doubao-seed-audio-1.5"
	const version = "doubao-seed-audio-1-5-261128"
	for _, model := range []string{alias, version} {
		schema, _ := plugin.Meta.UsageForModel(model)
		require.Equal(t, "second", schema["audio_seconds"].Unit)
		for _, protocol := range plugin.Meta.Protocols {
			require.NotContains(t, protocol.Models, model)
		}
	}
	text := map[string]any{"type": "text", "text": "Ocean waves"}
	media := func(kind, role, url string) any {
		return map[string]any{"type": kind, "role": role, kind: map[string]any{"url": url}}
	}
	reference := media("audio_url", "reference_audio", "speaker://test")
	video := media("video_url", "dubbing_video", "https://example.com/video.mp4")
	split := media("audio_url", "separate_audio", "https://example.com/track.wav")
	for _, tc := range []struct {
		action   string
		content  []any
		reserve  int
		upstream string
	}{
		{"text_to_audio", []any{text}, 360, alias}, {"reference_to_audio", []any{text, reference}, 360, version},
		{"separate_audio", []any{text, split}, 2160, alias}, {"dub_video", []any{video}, 360, "ep-custom"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			input := map[string]any{"model": alias, "content": tc.content, "watermark": false, "audio_config": map[string]any{"speech_rate": 0}}
			if tc.action == "dub_video" {
				input["dubbing_config"] = map[string]any{"target_language": "en"}
			}
			call := func(hook string, args ...any) map[string]any {
				t.Helper()
				v, err := plugin.Engine.Call(t.Context(), hook, args...)
				require.NoError(t, err)
				return seedanceObject(t, v)
			}
			v, err := plugin.Engine.CallPath(t.Context(), "native", []string{"createAudio"}, map[string]any{"body": map[string]any{"kind": "json", "value": input}})
			require.NoError(t, err)
			intent := seedanceObject(t, v)
			require.Equal(t, tc.action, intent["action"])
			ctx := map[string]any{"model": alias, "upstreamModel": tc.upstream, "baseUrl": "https://ark.example", "publicTaskId": "public-audio", "apiKey": "test-key", "action": tc.action, "requestBody": intent["requestBody"]}
			req := call("buildSubmitRequest", ctx)
			require.Equal(t, "https://ark.example/api/v3/contents/generations", req["url"])
			wire := req["body"].(map[string]any)
			want := seedanceObject(t, input)
			want["model"] = version
			if tc.upstream == "ep-custom" {
				want["model"] = tc.upstream
			}
			require.Equal(t, want, wire)
			ctx["upstream"] = map[string]any{"kind": "new_api"}
			require.Equal(t, "https://ark.example/doubao/api/v3/contents/generations", call("buildSubmitRequest", ctx)["url"])
			reserved := call("extractUsage", ctx)
			require.Equal(t, float64(tc.reserve), reserved["audio_seconds"])
			require.Equal(t, tc.action, reserved["audio_task"])
			tracks := []any{map[string]any{"url": "https://assets.example/audio1"}}
			if tc.action == "separate_audio" {
				tracks = append(tracks, map[string]any{"url": "https://assets.example/audio2"})
			}
			result := map[string]any{"id": "request-1", "content": map[string]any{"audios": tracks, "subtitles": []any{map[string]any{"format": "srt", "url": "https://assets.example/sub"}}}, "usage": map[string]any{"duration_ms": 12501, "final_duration_ms": 8000}}
			parsed := call("parseSubmitResponse", ctx, map[string]any{"body": result})
			require.Equal(t, "SUCCESS", parsed["immediate"].(map[string]any)["status"])
			shown, err := plugin.Engine.CallPath(t.Context(), "native", []string{"generationResult"}, nil, map[string]any{"data": parsed["taskData"]})
			require.NoError(t, err)
			require.Equal(t, seedanceObject(t, result), seedanceObject(t, shown))
			actual := call("extractUsageOnComplete", ctx, nil, result)
			require.Equal(t, 12.501, actual["audio_seconds"])
			require.Equal(t, actual, call("extractUsageOnSubmit", ctx, result))
			const expr = `u("audio_seconds") * 0.01`
			snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), ExprVersion: 1, TaskUsageBilling: true, QuotaPerUnit: 1000000, GroupRatio: 1, UsageFacts: reserved}
			charge, facts, err := service.EvaluateTaskCompletionUsage(snap, actual)
			require.NoError(t, err)
			require.Equal(t, 125010, charge.ActualQuotaAfterGroup)
			require.Equal(t, tc.action, facts["audio_task"])
			for _, ms := range []any{nil, -1, 0, 1.5, tc.reserve*1000 + 1, "12501"} {
				result["usage"] = map[string]any{"duration_ms": ms, "final_duration_ms": 12501}
				_, err := plugin.Engine.Call(t.Context(), "parseSubmitResponse", ctx, map[string]any{"body": result})
				require.Error(t, err)
			}
		})
	}
	for _, content := range [][]any{{}, {text, text}, {text, video}, {split, reference, text}, {split}, {text, reference, media("image_url", "reference_image", "https://example.com/image.png")}} {
		_, err := plugin.Engine.CallPath(t.Context(), "native", []string{"createAudio"}, map[string]any{"body": map[string]any{"kind": "json", "value": map[string]any{"model": alias, "content": content}}})
		require.Error(t, err)
	}
}

// Exercise the host-held action, canonical model and schema, including the
// no-retry boundary after the upstream has performed a billable generation.
func TestSeedAudioHostSettlement(t *testing.T) {
	adaptor := taskplugin.New(newDoubaoProfilePlugin(t))
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seed-audio-1.5", ChannelMeta: &relaycommon.ChannelMeta{ChannelType: 45, ChannelBaseUrl: "https://ark.example", ApiKey: "test"}, TaskRelayInfo: &relaycommon.TaskRelayInfo{PublicTaskID: "task_public"}}
	adaptor.Init(info)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v3/contents/generations", nil)
	c.Set("task_request", map[string]any{"model": info.OriginModelName, "content": []any{map[string]any{"type": "text", "text": "ocean sounds"}}})
	require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
	require.Equal(t, "text_to_audio", info.Action)
	reserved, err := adaptor.ExtractUsageFactsValidated(c, info)
	require.NoError(t, err)
	require.Equal(t, float64(360), reserved["audio_seconds"])
	response := func(body string) *http.Response {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
	}
	result, taskErr := adaptor.ParseResponse(c, response(`{"usage":{"duration_ms":11250,"final_duration_ms":10000},"content":{"audios":[{"url":"https://assets.example/audio.wav"}]}}`), info)
	require.Nil(t, taskErr)
	require.Equal(t, 11.25, result.Immediate.UsageFacts["audio_seconds"])
	require.Equal(t, 11.25, adaptor.AdjustBillingOnSubmit(info, result.TaskData)["audio_seconds"])
	_, taskErr = adaptor.ParseResponse(c, response(`{"content":{"audios":[{"url":"https://assets.example/audio.wav"}]}}`), info)
	require.NotNil(t, taskErr)
	require.True(t, taskErr.NoRetry)
}

func TestSeedAudioOfficialMinuteTiers(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	const expr = `u("audio_seconds") / 60.0 * (u("audio_task") == "dub_video" ? 4.0 : u("audio_task") == "separate_audio" ? 0.35 : u("has_reference_video") == true ? 6.0 : 1.0) / 7.2`
	text := map[string]any{"type": "text", "text": "ambient sound"}
	media := func(kind, role string) any {
		return map[string]any{"type": kind, "role": role, kind: map[string]any{"url": "https://example.com/file"}}
	}
	ref := media("video_url", "reference_video")
	for _, tc := range []struct {
		name    string
		content []any
		task    string
		video   bool
		cents   int
	}{
		{"text", []any{text}, "text_to_audio", false, 100},
		{"audio reference", []any{text, media("audio_url", "reference_audio")}, "reference_to_audio", false, 100},
		{"image reference", []any{text, media("image_url", "reference_image")}, "reference_to_audio", false, 100},
		{"video reference", []any{text, ref}, "reference_to_audio", true, 600},
		{"video and audio references", []any{text, media("audio_url", "reference_audio"), ref}, "reference_to_audio", true, 600},
		{"dub", []any{media("video_url", "dubbing_video")}, "dub_video", false, 400},
		{"separate", []any{text, media("audio_url", "separate_audio")}, "separate_audio", false, 35},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"content": tc.content, "has_reference_video": !tc.video}
			if tc.task == "dub_video" {
				body["dubbing_config"] = map[string]any{"target_language": "zh"}
			}
			ctx := map[string]any{"model": "doubao-seed-audio-1.5", "action": tc.task, "requestBody": body}
			v, err := plugin.Engine.Call(t.Context(), "extractUsage", ctx)
			require.NoError(t, err)
			reserved := seedanceObject(t, v)
			require.Equal(t, tc.video, reserved["has_reference_video"])
			require.Equal(t, tc.task, reserved["audio_task"])
			v, err = plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, nil, map[string]any{"usage": map[string]any{"duration_ms": 60000, "final_duration_ms": 30000}})
			require.NoError(t, err)
			snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), ExprVersion: 1, TaskUsageBilling: true, UsageFacts: reserved, GroupRatio: 1, QuotaPerUnit: 720}
			charge, _, err := service.EvaluateTaskCompletionUsage(snap, seedanceObject(t, v))
			require.NoError(t, err)
			require.Equal(t, tc.cents, charge.ActualQuotaAfterGroup)
		})
	}
}
