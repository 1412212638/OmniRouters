package plugins_test

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/QuantumNous/new-api/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestViduMVCompletionRepricesExistingSecondsExpression(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)
	const expr = `u("audio_seconds") * 0.25`
	for _, tc := range []struct {
		model        string
		options      map[string]any
		credits      int
		reserve      float64
		finalSeconds float64
		wantQuota    int
	}{
		{"agent-mv-1.0", map[string]any{"quality": "high"}, 1920, 180, 240, 60000000},
		{"agent-mv-1.0", map[string]any{"lip_sync": true}, 240, 60, 20, 5000000},
		{"agent-mv-2.0", map[string]any{"mode": "perform"}, 1890, 60, 90, 22500000},
	} {
		request := tc.options
		request["model"] = tc.model
		request["audio_url"] = "https://cdn.example/song.mp3"
		request["images"] = []any{"https://cdn.example/reference.jpg"}
		request["audio_seconds"] = 10
		ctx := map[string]any{"upstreamModel": tc.model, "requestBody": request}
		reserve, err := plugin.Engine.Call(t.Context(), "extractUsage", ctx)
		require.NoError(t, err)
		facts := viduTestObject(t, reserve)
		require.Equal(t, tc.reserve, facts["audio_seconds"])
		ctx["billingUsageFacts"] = facts
		actual, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, nil, map[string]any{"credits": tc.credits})
		require.NoError(t, err)
		snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), ExprVersion: 1, TaskUsageBilling: true, QuotaPerUnit: 1000000, GroupRatio: 1, UsageFacts: facts}
		charge, settled, err := service.EvaluateTaskCompletionUsage(snap, viduTestObject(t, actual))
		require.NoError(t, err)
		require.Equal(t, tc.finalSeconds, settled["audio_seconds"])
		require.Equal(t, tc.wantQuota, charge.ActualQuotaAfterGroup)
		for _, invalid := range []any{nil, "", false, -1, 0.5, 999999} {
			actual, err = plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, nil, map[string]any{"credits": invalid})
			require.NoError(t, err)
			require.Nil(t, actual)
		}
	}
}

func TestViduNarrativeOneShotModels(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)
	assert.Contains(t, plugin.Meta.Models, "agent-video-replicate-1.0")
	assert.Contains(t, plugin.Meta.Models, "agent-general-film-1.0")
	for _, model := range []string{"agent-video-replicate-1.0", "agent-general-film-1.0"} {
		schema, _ := plugin.Meta.UsageForModel(model)
		assert.Contains(t, schema, "billable_seconds")
	}

	for _, model := range []string{"agent-explain-comic-1.0", "agent-short-play-1.0"} {
		assert.Contains(t, plugin.Meta.Models, model)
		schema, _ := plugin.Meta.UsageForModel(model)
		require.Contains(t, schema, "script_characters")
		require.Contains(t, schema, "credits")
		require.Contains(t, schema, "billable_seconds")
		assert.Equal(t, "second", schema["billable_seconds"].Unit)
		assert.Empty(t, schema["script_characters"].Unit)
	}

	cases := []struct {
		name       string
		model      string
		request    map[string]any
		path       string
		wantAction string
		wantAuth   string
	}{
		{
			name:  "explain comic",
			model: "agent-explain-comic-1.0",
			request: map[string]any{
				"script_name":    "青云问道",
				"script_content": "  （旁白）：故事开始。  ",
				"assets":         []any{map[string]any{"id": "01", "type": "character", "name": "林枫", "image_uri": "https://assets.example/lin.jpg"}},
				"resolution":     "1080p", "aspect_ratio": "9:16", "quality": "high", "language": "zh", "tts_speed": 1.3,
			},
			path:       "/ent/v1/explain-comic/tasks",
			wantAction: "explain_comic",
			wantAuth:   "Token test-key",
		},
		{
			name:  "short play",
			model: "agent-short-play-1.0",
			request: map[string]any{
				"script_name":    "短剧样例",
				"script_content": "人物：林尘。故事开始。",
				"assets":         []any{},
				"duration":       float64(0), "placement": "panorama", "resolution": "720p", "aspect_ratio": "9:16", "quality": "standard",
			},
			path:       "/ent/v1/short-play/tasks",
			wantAction: "short_play",
			wantAuth:   "Bearer test-key",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := map[string]any{
				"model": tc.model, "upstreamModel": tc.model, "baseUrl": "https://api.vidu.cn", "apiKey": "test-key",
				"requestBody": tc.request,
			}
			value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
			require.NoError(t, err)
			request := viduTestObject(t, value)
			assert.Equal(t, "https://api.vidu.cn"+tc.path, request["url"])
			assert.Equal(t, tc.wantAction, request["action"])
			assert.Equal(t, tc.wantAuth, request["headers"].(map[string]any)["Authorization"])
			body := request["body"].(map[string]any)
			assert.Equal(t, tc.request["script_name"], body["script_name"])
			assert.Equal(t, tc.request["script_content"], body["script_content"])
			assert.Equal(t, tc.request["assets"], body["assets"])
			assert.NotContains(t, body, "model")

			factsValue, err := plugin.Engine.Call(t.Context(), "extractUsage", ctx)
			require.NoError(t, err)
			facts := viduTestObject(t, factsValue)
			assert.Equal(t, float64(len([]rune(tc.request["script_content"].(string)))), facts["script_characters"])
			assert.Equal(t, tc.request["resolution"], facts["resolution"])
			assert.Greater(t, facts["billable_seconds"], float64(0))

			taskID := "upstream-task"
			response := map[string]any{"body": map[string]any{"id": taskID}}
			parsedValue, err := plugin.Engine.Call(t.Context(), "parseSubmitResponse", ctx, response)
			require.NoError(t, err)
			assert.Equal(t, taskID, viduTestObject(t, parsedValue)["taskId"])

			ctx["taskId"] = taskID
			queryValue, err := plugin.Engine.Call(t.Context(), "buildQueryRequest", ctx)
			require.NoError(t, err)
			query := viduTestObject(t, queryValue)
			if tc.wantAction == "short_play" {
				assert.Equal(t, "https://api.vidu.cn/ent/v1/short-play/tasks/upstream-task", query["url"])
			} else {
				assert.Equal(t, "https://api.vidu.cn/ent/v2/tasks/upstream-task/creations", query["url"])
			}
			assert.Equal(t, tc.wantAuth, query["headers"].(map[string]any)["Authorization"])
		})
	}
}

func TestViduNarrativeTaskCompletion(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)

	t.Run("short play final video and completion credits", func(t *testing.T) {
		ctx := map[string]any{
			"model": "agent-short-play-1.0", "upstreamModel": "agent-short-play-1.0",
			"billingUsageFacts": map[string]any{"resolution": "1080p", "billable_seconds": float64(60)},
		}
		body := map[string]any{
			"task":         map[string]any{"meta": map[string]any{"state": "success"}},
			"derived_data": map[string]any{"signed_final_video_url": "https://assets.example/final.mp4", "deducted_credits": float64(25)},
		}
		parsedValue, err := plugin.Engine.Call(t.Context(), "parseTaskResult", ctx, body)
		require.NoError(t, err)
		parsed := viduTestObject(t, parsedValue)
		assert.Equal(t, "SUCCESS", parsed["status"])
		assert.Equal(t, "https://assets.example/final.mp4", parsed["url"])

		artifactsValue, err := plugin.Engine.Call(t.Context(), "listArtifacts", map[string]any{"status": "SUCCESS", "data": body})
		require.NoError(t, err)
		assert.Equal(t, []any{map[string]any{"key": "video", "type": "video"}}, artifactsValue)

		usageValue, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, parsed, body)
		require.NoError(t, err)
		usage := viduTestObject(t, usageValue)
		assert.Equal(t, float64(25), usage["credits"])
		assert.Equal(t, true, usage["credits_actual"])
		assert.InDelta(t, 25.0/58.0, usage["billable_seconds"], 1e-9)
	})

	t.Run("converts model and resolution credits to seconds", func(t *testing.T) {
		cases := []struct {
			model      string
			resolution string
			credits    float64
			want       float64
		}{
			{"agent-explain-comic-1.0", "720p", 20, 1},
			{"agent-explain-comic-1.0", "1080p", 25, 1},
			{"agent-short-play-1.0", "720p", 28, 1},
			{"agent-short-play-1.0", "1080p", 58, 1},
		}
		for _, tc := range cases {
			ctx := map[string]any{
				"upstreamModel":     tc.model,
				"billingUsageFacts": map[string]any{"resolution": tc.resolution},
			}
			value, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, map[string]any{}, map[string]any{"credits": tc.credits})
			require.NoError(t, err)
			assert.InDelta(t, tc.want, viduTestObject(t, value)["billable_seconds"], 1e-9)
		}
	})

	t.Run("validates one-shot request limits", func(t *testing.T) {
		request := map[string]any{"script_name": "短剧", "script_content": "剧情", "assets": []any{}, "duration": float64(31)}
		_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": "agent-short-play-1.0", "upstreamModel": "agent-short-play-1.0", "requestBody": request,
		})
		require.ErrorContains(t, err, "duration")

		request["duration"] = float64(0)
		assets := make([]any, 15)
		for i := range assets {
			assets[i] = map[string]any{"id": "01", "type": "character", "name": "人物"}
		}
		request["assets"] = assets
		_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": "agent-explain-comic-1.0", "upstreamModel": "agent-explain-comic-1.0", "requestBody": request,
		})
		require.ErrorContains(t, err, "14")
	})

	t.Run("resolution selects the quality and billing tier", func(t *testing.T) {
		request := map[string]any{
			"script_name": "短剧", "script_content": "剧情", "assets": []any{},
			"duration": float64(5), "resolution": "1080p", "quality": "standard",
		}
		_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": "agent-short-play-1.0", "upstreamModel": "agent-short-play-1.0", "requestBody": request,
		})
		require.ErrorContains(t, err, "quality must match resolution")

		request["quality"] = "high"
		value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": "agent-short-play-1.0", "upstreamModel": "agent-short-play-1.0", "requestBody": request,
		})
		require.NoError(t, err)
		built := viduTestObject(t, value)
		assert.Equal(t, "high", built["body"].(map[string]any)["quality"])
		facts := viduTestObject(t, built["usageFacts"])
		assert.Equal(t, float64(5), facts["billable_seconds"])
		assert.Equal(t, float64(290), facts["credits"])
	})
}

func TestViduOneClickVideoModels(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)

	t.Run("trending replicate accepts URL input and settles upstream credits", func(t *testing.T) {
		model := "agent-video-replicate-1.0"
		request := map[string]any{
			"video_url":  "https://cdn.example/input.mp4",
			"resolution": "720p", "quality": "standard", "images": []any{"https://cdn.example/ref.jpg"},
			"prompt": "保持人物主体，复刻镜头节奏",
		}
		ctx := map[string]any{
			"model": model, "upstreamModel": model, "baseUrl": "https://api.vidu.cn", "apiKey": "test-key",
			"requestBody": request,
		}
		value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
		require.NoError(t, err)
		built := viduTestObject(t, value)
		assert.Equal(t, "https://api.vidu.cn/ent/v2/trending-replicate", built["url"])
		body := viduTestObject(t, built["body"])
		assert.Equal(t, request["video_url"], body["video_url"])
		assert.Equal(t, request["images"], body["images"])
		assert.NotContains(t, body, "video_seconds")
		facts := viduTestObject(t, built["usageFacts"])
		assert.Equal(t, float64(60), facts["billable_seconds"])
		assert.Equal(t, float64(960), facts["credits"])
		assert.Equal(t, false, facts["credits_actual"])
		assert.NotContains(t, facts, "video_seconds")

		request["video_seconds"] = float64(20)
		legacy, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
		require.NoError(t, err)
		assert.Equal(t, built, viduTestObject(t, legacy))

		_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": model, "upstreamModel": model, "requestBody": map[string]any{"video_url": "data:video/mp4;base64,AAAA"},
		})
		require.ErrorContains(t, err, "http or https URL")

		ctx["taskId"] = "task / 1"
		queryValue, err := plugin.Engine.Call(t.Context(), "buildQueryRequest", ctx)
		require.NoError(t, err)
		assert.Equal(t, "https://api.vidu.cn/ent/v2/tasks/task%20%2F%201/creations", viduTestObject(t, queryValue)["url"])

		for credits, seconds := range map[int]float64{320: 20, 1440: 90} {
			completed, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{
				"upstreamModel": model, "billingUsageFacts": facts,
			}, map[string]any{}, map[string]any{"credits": credits})
			require.NoError(t, err)
			completedFacts := viduTestObject(t, completed)
			assert.Equal(t, true, completedFacts["credits_actual"])
			assert.Equal(t, seconds, completedFacts["billable_seconds"])
		}

		parsed, err := plugin.Engine.Call(t.Context(), "parseTaskResult", map[string]any{"upstreamModel": model}, map[string]any{
			"state": "success", "credits": float64(160), "creations": []any{map[string]any{"url": "https://cdn.example/final.mp4"}},
		})
		require.NoError(t, err)
		assert.Equal(t, "SUCCESS", viduTestObject(t, parsed)["status"])
		assert.Equal(t, "https://cdn.example/final.mp4", viduTestObject(t, parsed)["url"])
	})

	t.Run("general film estimates video seconds and settles returned credits", func(t *testing.T) {
		model := "agent-general-film-1.0"
		request := map[string]any{
			"images":   []any{"https://cdn.example/one.jpg", "https://cdn.example/two.jpg"},
			"duration": float64(12), "aspect_ratio": "9:16", "prompt": "轻快的旅行短片",
		}
		ctx := map[string]any{
			"model": model, "upstreamModel": model, "baseUrl": "https://api.vidu.cn", "apiKey": "test-key",
			"requestBody": request,
		}
		value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
		require.NoError(t, err)
		built := viduTestObject(t, value)
		assert.Equal(t, "https://api.vidu.cn/ent/v2/one-click/general_one_click", built["url"])
		preconsumeFacts := viduTestObject(t, built["usageFacts"])
		assert.Equal(t, float64(12), preconsumeFacts["billable_seconds"])
		assert.Equal(t, float64(480), preconsumeFacts["credits"])
		assert.NotContains(t, preconsumeFacts, "compose_count")

		request["duration"] = float64(1)
		_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
		require.ErrorContains(t, err, "duration must be an integer from 10 to 180")
		request["duration"] = float64(12)

		queryValue, err := plugin.Engine.Call(t.Context(), "buildQueryRequest", map[string]any{
			"model": model, "upstreamModel": model, "baseUrl": "https://api.vidu.cn", "apiKey": "test-key", "taskId": "job-7",
		})
		require.NoError(t, err)
		assert.Equal(t, "https://api.vidu.cn/ent/v2/one-click/general_one_click/job-7", viduTestObject(t, queryValue)["url"])

		body := map[string]any{"credits": float64(290), "job_records": []any{map[string]any{"jobs": []any{
			map[string]any{"type": "generate_video", "state": "success", "mv_generate_video_input": map[string]any{"duration": float64(3)}},
			map[string]any{"type": "generate_video", "state": "success", "mv_generate_video_input": map[string]any{"duration": float64(3)}},
			map[string]any{"type": "generate_video", "state": "success", "mv_generate_video_input": map[string]any{"duration": float64(4)}},
			map[string]any{"type": "generate_video", "state": "failed", "mv_generate_video_input": map[string]any{"duration": float64(2)}},
			map[string]any{"type": "compose_video", "state": "success", "signed_url": "https://cdn.example/final.mp4"},
		}}}}
		completed, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{"upstreamModel": model}, map[string]any{}, body)
		require.NoError(t, err)
		facts := viduTestObject(t, completed)
		assert.Equal(t, float64(10), facts["video_seconds"])
		assert.Equal(t, float64(1), facts["compose_count"])
		assert.InDelta(t, 7.25, facts["billable_seconds"], 1e-9)
		assert.Equal(t, float64(290), facts["credits"])
		assert.Equal(t, true, facts["credits_actual"])

		completedWithoutCredits, err := plugin.Engine.Call(
			t.Context(), "extractUsageOnComplete", map[string]any{"upstreamModel": model},
			map[string]any{"status": "SUCCESS"}, map[string]any{"state": "success"},
		)
		require.NoError(t, err)
		assert.Equal(t, true, viduTestObject(t, completedWithoutCredits)["reconciliation_pending"])
		completedWithExcessiveCredits, err := plugin.Engine.Call(
			t.Context(), "extractUsageOnComplete", map[string]any{"upstreamModel": model},
			map[string]any{"status": "SUCCESS"}, map[string]any{"credits": float64(7201)},
		)
		require.NoError(t, err)
		assert.Equal(t, true, viduTestObject(t, completedWithExcessiveCredits)["reconciliation_pending"])

		completedWithZeroCredits, err := plugin.Engine.Call(
			t.Context(), "extractUsageOnComplete", map[string]any{"upstreamModel": model},
			map[string]any{}, map[string]any{"credits": float64(0)},
		)
		require.NoError(t, err)
		zeroFacts := viduTestObject(t, completedWithZeroCredits)
		assert.Equal(t, float64(0), zeroFacts["credits"])
		assert.Equal(t, true, zeroFacts["credits_actual"])

		parsed, err := plugin.Engine.Call(t.Context(), "parseTaskResult", map[string]any{"upstreamModel": model}, body)
		require.NoError(t, err)
		assert.Equal(t, "SUCCESS", viduTestObject(t, parsed)["status"])
		assert.Equal(t, "https://cdn.example/final.mp4", viduTestObject(t, parsed)["url"])
		artifacts, err := plugin.Engine.Call(t.Context(), "listArtifacts", map[string]any{"status": "SUCCESS", "data": body})
		require.NoError(t, err)
		assert.Equal(t, []any{map[string]any{"key": "video", "type": "video"}}, artifacts)
	})
}

func viduTestObject(t *testing.T, value any) map[string]any {
	t.Helper()
	encoded, err := common.Marshal(value)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, common.Unmarshal(encoded, &object))
	return object
}
