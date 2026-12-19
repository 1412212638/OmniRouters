package plugins_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newDoubaoProfilePlugin(t *testing.T) *jsplugin.LoadedPlugin {
	t.Helper()
	source, err := builtinplugins.Source("doubao")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "doubao"})
	require.NoError(t, err)
	return plugin
}

func TestDoubaoSeedreamProfiles(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	layered := []string{"images_above_1_5k", "images_up_to_1_5k", "input_images", "layer_decomposition"}
	oneTier := []string{"images_above_1_5k", "input_images"}
	for _, model := range []string{"doubao-seedream-5.0-pro", "doubao-seedream-5.0-flash"} {
		assert.Contains(t, plugin.Meta.Models, model)
		schema, examples := plugin.Meta.UsageForModel(model)
		assert.Equal(t, layered, slices.Sorted(maps.Keys(schema)), model)
		assert.NotEmpty(t, examples, model)
	}
	proSchema, _ := plugin.Meta.UsageForModel("doubao-seedream-5.0-pro")
	assert.Equal(t, 1, proSchema["input_images"].FreeQuantity)
	flashSchema, _ := plugin.Meta.UsageForModel("doubao-seedream-5.0-flash")
	assert.Zero(t, flashSchema["input_images"].FreeQuantity)
	for model, want := range map[string][]string{
		"doubao-seedream-5-0-pro-260628":   layered,
		"doubao-seedream-5-0-flash-260915": layered,
		"doubao-seedream-5-0-lite-260128":  oneTier,
		"doubao-seedream-5-0-260128":       oneTier,
		"doubao-seedream-4-5-251128":       oneTier,
		"doubao-seedream-4-0-250828":       []string{"images_above_1_5k", "images_up_to_1_5k", "input_images"},
	} {
		schema, examples := plugin.Meta.UsageForModel(model)
		assert.Equal(t, want, slices.Sorted(maps.Keys(schema)), model)
		assert.NotEmpty(t, examples, model)
	}
}

func TestDoubaoSeedreamFriendlyAliasesRedirectToDatedUpstreamModels(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	for _, test := range []struct {
		alias    string
		upstream string
	}{
		{alias: "doubao-seedream-5.0-pro", upstream: "doubao-seedream-5-0-pro-260628"},
		{alias: "doubao-seedream-5.0-flash", upstream: "doubao-seedream-5-0-flash-260915"},
		{alias: "doubao-seedream-5.5", upstream: "doubao-seedream-5-5-261028"},
		{alias: "doubao-seedream-5-5-261028", upstream: "doubao-seedream-5-5-261028"},
	} {
		t.Run(test.alias, func(t *testing.T) {
			value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
				"baseUrl":       "https://ark.example",
				"apiKey":        "fixture-key",
				"model":         test.alias,
				"upstreamModel": test.alias,
				"requestBody": map[string]any{
					"model":  test.alias,
					"prompt": "a cat",
					"size":   "2K",
				},
			})
			require.NoError(t, err)
			request, ok := value.(map[string]any)
			require.True(t, ok)
			body, ok := request["body"].(map[string]any)
			require.True(t, ok)
			assert.Equal(t, test.upstream, body["model"])
			assert.Equal(t, test.upstream, request["rewriteModel"])
		})
	}
}

func TestDoubaoSeedream55SharesProBilling(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	proSchema, _ := plugin.Meta.UsageForModel("doubao-seedream-5.0-pro")
	for _, model := range []string{"doubao-seedream-5.5", "doubao-seedream-5-5-261028"} {
		t.Run(model, func(t *testing.T) {
			require.Contains(t, plugin.Meta.Models, model)
			schema, examples := plugin.Meta.UsageForModel(model)
			require.Equal(t, proSchema, schema)
			require.NotEmpty(t, examples)
			ctx := map[string]any{
				"model": model, "upstreamModel": model, "action": "image_to_image",
				"usagePurpose": "facts",
				"requestBody": map[string]any{
					"model": model, "prompt": "a product photo", "size": "2K",
					"image": []any{"https://cdn.example/ref1.png", "https://cdn.example/ref2.png"},
				},
			}
			intent, err := plugin.Engine.CallPath(t.Context(), "protocols", []string{"openai_image", "decodeRequest"}, map[string]any{
				"model": model, "operation": "generate",
				"body": map[string]any{"kind": "json", "value": ctx["requestBody"]},
			})
			require.NoError(t, err)
			assert.Equal(t, "image_to_image", intent.(map[string]any)["action"])
			facts, err := plugin.Engine.Call(t.Context(), "extractUsage", ctx)
			require.NoError(t, err)
			assert.Equal(t, map[string]any{
				"images_up_to_1_5k": int64(0), "images_above_1_5k": int64(1),
				"input_images": int64(2), "layer_decomposition": false,
			}, facts)
			// Completion uses each output's pixel tier and the upstream counts;
			// the expression, not usage extraction, subtracts the free reference.
			completed, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", ctx, nil, map[string]any{
				"data": []any{
					map[string]any{"url": "https://cdn.example/base.png", "size": "2048x2048"},
					map[string]any{"url": "https://cdn.example/layer.png", "size": "1273x265"},
				},
				"usage": map[string]any{"input_images": 2, "generated_images": 8},
			})
			require.NoError(t, err)
			assert.Equal(t, map[string]any{
				"images_up_to_1_5k": int64(1), "images_above_1_5k": int64(7), "input_images": int64(2),
			}, completed)
			cost, _, err := billingexpr.RunExprWithRequest(
				`tier("base", u("images_up_to_1_5k") * 0.3 + u("images_above_1_5k") * 0.6 + max(u("input_images") - 1.0, 0.0) * 0.02)`,
				billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: completed.(map[string]any)},
			)
			require.NoError(t, err)
			assert.InDelta(t, 4.52, cost, 1e-10)
		})
	}
}

func TestDoubaoSeedreamOpenAIImageProtocolUsesPixelBillingFacts(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	requestBody := map[string]any{
		"model":           "doubao-seedream-5.0-pro",
		"prompt":          "a product photo",
		"size":            "2K",
		"n":               float64(1),
		"response_format": "url",
	}
	value, err := plugin.Engine.CallPath(t.Context(), "protocols", []string{"openai_image", "decodeRequest"}, map[string]any{
		"model":     "doubao-seedream-5.0-pro",
		"operation": "generate",
		"body":      map[string]any{"kind": "json", "value": requestBody},
	})
	require.NoError(t, err)
	intent, ok := value.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "text_to_image", intent["action"])
	decoded, ok := intent["requestBody"].(map[string]any)
	require.True(t, ok)

	usage, err := plugin.Engine.Call(t.Context(), "extractUsage", map[string]any{
		"model":         "doubao-seedream-5.0-pro",
		"upstreamModel": "doubao-seedream-5-0-pro-260628",
		"action":        intent["action"],
		"usagePurpose":  "facts",
		"requestBody":   decoded,
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"images_above_1_5k":   float64(1),
		"images_up_to_1_5k":   float64(0),
		"input_images":        float64(0),
		"layer_decomposition": false,
	}, usage)

	value, err = plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{
		"model":         "doubao-seedream-5.0-pro",
		"upstreamModel": "doubao-seedream-5-0-pro-260628",
		"action":        intent["action"],
	}, map[string]any{"data": []any{
		map[string]any{"url": "https://cdn.example/1.png", "size": "1024x1024"},
		map[string]any{"url": "https://cdn.example/2.png", "size": "2048x2048"},
	}})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"images_up_to_1_5k": float64(1),
		"images_above_1_5k": float64(1),
	}, value)
}

func TestDoubaoSeedanceAliasesExposeProfilesAndBillingRatios(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	profiles := map[string][]string{
		"doubao-seedance-2.0":              {"480p", "720p", "1080p", "4k"},
		"doubao-seedance-2.0-fast":         {"480p", "720p"},
		"doubao-seedance-2.0-mini":         {"480p", "720p"},
		"doubao-seedance-2.5":              {"480p", "720p", "1080p", "4k"},
		"doubao-seedance-2.6":              {"720p", "1080p", "4k"},
		"doubao-seedance-2-6-261215":       {"720p", "1080p", "4k"},
		"doubao-seedance-2.6-flash":        {"720p", "1080p"},
		"doubao-seedance-2-6-flash-261215": {"720p", "1080p"},
		"doubao-seedance-2-5-flash-261115": {"480p", "720p"},
		"doubao-seedance-2.5-flash":        {"480p", "720p"},
	}
	for model, resolutions := range profiles {
		assert.Contains(t, plugin.Meta.Models, model)
		schema, examples := plugin.Meta.UsageForModel(model)
		assert.Equal(t, resolutions, schema["resolution"].Enum, model)
		assert.Contains(t, schema, "tokens", model)
		assert.Contains(t, schema, "video_input", model)
		assert.NotEmpty(t, examples, model)
	}

	aliases := []struct {
		model      string
		resolution string
		wantRatio  float64
	}{
		{model: "doubao-seedance-2.0", resolution: "1080p", wantRatio: 31.0 / 46.0},
		{model: "doubao-seedance-2.0-fast", resolution: "720p", wantRatio: 22.0 / 37.0},
		{model: "doubao-seedance-2.0-mini", resolution: "720p", wantRatio: 14.0 / 23.0},
		{model: "doubao-seedance-2.5", resolution: "1080p", wantRatio: 7.0 / 10.7},
		{model: "doubao-seedance-2.6", resolution: "1080p", wantRatio: 46.0 / 70.0},
		{model: "doubao-seedance-2.6-flash", resolution: "720p", wantRatio: 17.0 / 28.0},
		{model: "doubao-seedance-2-6-flash-261215", resolution: "1080p", wantRatio: 15.0 / 28.0},
	}
	for _, alias := range aliases {
		t.Run(alias.model, func(t *testing.T) {
			content := []any{map[string]any{
				"type":      "video_url",
				"video_url": map[string]any{"url": "https://example.com/reference.mp4"},
			}}
			value, err := plugin.Engine.Call(t.Context(), "extractUsage", map[string]any{
				"model":         alias.model,
				"upstreamModel": alias.model,
				"usagePurpose":  "billing_ratios",
				"requestBody": map[string]any{
					"model":    alias.model,
					"seconds":  5,
					"metadata": map[string]any{"resolution": alias.resolution, "content": content},
				},
			})
			require.NoError(t, err)
			ratioFacts, ok := value.(map[string]any)
			require.True(t, ok)
			ratio, ok := ratioFacts["video_input_ratio"].(float64)
			require.True(t, ok)
			assert.InDelta(t, alias.wantRatio, ratio, 1e-12)

			facts, err := plugin.Engine.Call(t.Context(), "extractUsage", map[string]any{
				"model":         alias.model,
				"upstreamModel": alias.model,
				"usagePurpose":  "facts",
				"requestBody": map[string]any{
					"model":    alias.model,
					"seconds":  5,
					"metadata": map[string]any{"resolution": alias.resolution, "content": content},
				},
			})
			require.NoError(t, err)
			usage, ok := facts.(map[string]any)
			require.True(t, ok)
			assert.Equal(t, alias.resolution, usage["resolution"])
			assert.Equal(t, "video", usage["video_input"])
			tokens := seedanceObject(t, usage)["tokens"].(float64)
			assert.Greater(t, tokens, 0.0)
		})
	}

	for _, model := range []string{"doubao-seedance-2.0-fast", "doubao-seedance-2.0-mini"} {
		_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model":         model,
			"upstreamModel": model,
			"requestBody": map[string]any{
				"model":    model,
				"prompt":   "a short video",
				"metadata": map[string]any{"resolution": "1080p"},
			},
		})
		assert.ErrorContains(t, err, "resolution must be one of 480p, 720p")
	}

	_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.6",
		"upstreamModel": "doubao-seedance-2.6",
		"requestBody": map[string]any{
			"model": "doubao-seedance-2.6", "prompt": "a short video",
			"metadata": map[string]any{"resolution": "480p"},
		},
	})
	assert.ErrorContains(t, err, "resolution must be one of 720p, 1080p, 4k")

	_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.6-flash",
		"upstreamModel": "doubao-seedance-2.6-flash",
		"requestBody": map[string]any{
			"model":    "doubao-seedance-2.6-flash",
			"prompt":   "a short video",
			"metadata": map[string]any{"resolution": "4k"},
		},
	})
	assert.ErrorContains(t, err, "resolution must be one of 720p, 1080p")
}

func TestDoubaoSeedance26FlashAliasBuildsDatedArkRequest(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.6-flash",
		"upstreamModel": "doubao-seedance-2.6-flash",
		"baseUrl":       "https://ark.example",
		"apiKey":        "fixture-key",
		"requestBody": map[string]any{
			"model":  "doubao-seedance-2.6-flash",
			"prompt": "a short video",
			"metadata": map[string]any{
				"resolution": "720p",
				"duration":   5,
				"content":    []any{},
			},
		},
	})
	require.NoError(t, err)
	descriptor := value.(map[string]any)
	body := descriptor["body"].(map[string]any)
	assert.Equal(t, "doubao-seedance-2-6-flash-261215", body["model"])
	assert.Equal(t, "doubao-seedance-2-6-flash-261215", descriptor["rewriteModel"])
	assert.Equal(t, "https://ark.example/api/v3/contents/generations/tasks", descriptor["url"])

	for _, duration := range []int{3, 31} {
		_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model":         "doubao-seedance-2.6-flash",
			"upstreamModel": "doubao-seedance-2.6-flash",
			"requestBody": map[string]any{
				"model":    "doubao-seedance-2.6-flash",
				"seconds":  duration,
				"metadata": map[string]any{"resolution": "720p", "content": []any{}},
			},
		})
		require.ErrorContains(t, err, "duration must be an integer from 4 to 30")
	}
}

func TestDoubaoSeedance26AliasBuildsDatedArkRequest(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.6",
		"upstreamModel": "doubao-seedance-2.6",
		"baseUrl":       "https://ark.example",
		"apiKey":        "fixture-key",
		"requestBody": map[string]any{
			"model":  "doubao-seedance-2.6",
			"prompt": "a short video",
			"metadata": map[string]any{"resolution": "720p", "duration": 5, "content": []any{}},
		},
	})
	require.NoError(t, err)
	descriptor := value.(map[string]any)
	body := descriptor["body"].(map[string]any)
	assert.Equal(t, "doubao-seedance-2-6-261215", body["model"])
	assert.Equal(t, "doubao-seedance-2-6-261215", descriptor["rewriteModel"])
	assert.Equal(t, "https://ark.example/api/v3/contents/generations/tasks", descriptor["url"])

	for _, duration := range []int{3, 31} {
		_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
			"model": "doubao-seedance-2.6", "upstreamModel": "doubao-seedance-2.6",
			"requestBody": map[string]any{
				"model": "doubao-seedance-2.6", "seconds": duration,
				"metadata": map[string]any{"resolution": "720p", "content": []any{}},
			},
		})
		require.ErrorContains(t, err, "duration must be an integer from 4 to 30")
	}
}

func TestDoubaoSeedanceFlashAliasBuildsDatedArkRequest(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	request := map[string]any{
		"model":         "doubao-seedance-2.5-flash",
		"upstreamModel": "doubao-seedance-2.5-flash",
		"baseUrl":       "https://ark.example",
		"apiKey":        "fixture-key",
		"requestBody": map[string]any{
			"model":  "doubao-seedance-2.5-flash",
			"prompt": "a short video",
			"metadata": map[string]any{
				"resolution": "720p",
				"content":    []any{},
			},
		},
	}

	value, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", request)
	require.NoError(t, err)
	descriptor, ok := value.(map[string]any)
	require.True(t, ok)
	body, ok := descriptor["body"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "doubao-seedance-2-5-flash-261115", body["model"])
	assert.Equal(t, "doubao-seedance-2-5-flash-261115", descriptor["rewriteModel"])
	assert.Equal(t, "https://ark.example/api/v3/contents/generations/tasks", descriptor["url"])

	_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.5-flash",
		"upstreamModel": "doubao-seedance-2.5-flash",
		"requestBody": map[string]any{
			"model":  "doubao-seedance-2.5-flash",
			"prompt": "a short video",
			"metadata": map[string]any{
				"resolution": "1080p",
				"content":    []any{},
			},
		},
	})
	assert.ErrorContains(t, err, "resolution must be one of 480p, 720p")
}

func TestDoubaoSeedanceFlashUsageSeparatesReferenceVideo(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	base := func(content []any) map[string]any {
		return map[string]any{
			"model":         "doubao-seedance-2-5-flash-261115",
			"upstreamModel": "doubao-seedance-2-5-flash-261115",
			"usagePurpose":  "facts",
			"requestBody": map[string]any{
				"model":   "doubao-seedance-2-5-flash-261115",
				"seconds": 5,
				"metadata": map[string]any{
					"resolution": "480p",
					"content":    content,
				},
			},
		}
	}

	value, err := plugin.Engine.Call(t.Context(), "extractUsage", base([]any{}))
	require.NoError(t, err)
	withoutVideo, ok := value.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "480p", withoutVideo["resolution"])
	assert.Equal(t, "none", withoutVideo["video_input"])
	assert.Greater(t, withoutVideo["tokens"], float64(0))

	value, err = plugin.Engine.Call(t.Context(), "extractUsage", base([]any{
		map[string]any{
			"type":      "video_url",
			"video_url": map[string]any{"url": "https://cdn.example/reference.mp4"},
		},
	}))
	require.NoError(t, err)
	withVideo, ok := value.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "480p", withVideo["resolution"])
	assert.Equal(t, "video", withVideo["video_input"])
	assert.Greater(t, withVideo["tokens"], float64(0))
}

func TestDoubaoSeedreamFlashBoundsAndBillingFacts(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	request := func(model string, body map[string]any) map[string]any {
		return map[string]any{"model": model, "upstreamModel": model, "requestBody": body}
	}

	_, err := plugin.Engine.Call(t.Context(), "buildSubmitRequest", request("doubao-seedream-5-0-flash-260915", map[string]any{
		"model": "doubao-seedream-5-0-flash-260915", "prompt": "a cat", "size": "4K",
	}))
	require.ErrorContains(t, err, "size must be one of 1K, 1.5K, 2K")

	value, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{
		"model": "doubao-seedream-5-0-lite-260128", "upstreamModel": "doubao-seedream-5-0-lite-260128", "action": "text_to_image",
	}, map[string]any{
		"data": []any{map[string]any{"url": "https://cdn.example/1.png"}, map[string]any{"url": "https://cdn.example/2.png"}},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"images_above_1_5k": float64(2)}, value)

	value, err = plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{
		"model": "doubao-seedream-5-0-pro-260628", "upstreamModel": "doubao-seedream-5-0-pro-260628", "action": "text_to_image",
	}, map[string]any{
		"data": []any{
			map[string]any{"url": "https://cdn.example/1.png", "size": "1024x1024"},
			map[string]any{"url": "https://cdn.example/2.png", "size": "2048x2048"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"images_up_to_1_5k": float64(1), "images_above_1_5k": float64(1)}, value)
}

func TestDoubaoSeedreamCompletionUsesGeneratedImageCount(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	value, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{
		"model": "doubao-seedream-5.0-pro", "upstreamModel": "doubao-seedream-5-0-pro-260628", "action": "text_to_image",
	}, map[string]any{
		"data": []any{
			map[string]any{"url": "https://cdn.example/base.jpeg", "size": "2048x2048"},
			map[string]any{"url": "https://cdn.example/layer.png", "size": "1273x265"},
		},
		"usage": map[string]any{"input_images": 1, "generated_images": 8},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"images_up_to_1_5k": float64(1),
		"images_above_1_5k": float64(7),
		"input_images":      float64(1),
	}, value)
}

func TestDoubaoNativeVideoBodyPreservesProviderFields(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	original := map[string]any{
		"model": "doubao-seedance-2.0",
		"content": []any{
			map[string]any{"type": "text", "text": "keep this exact item"},
			map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/input.png"}},
		},
		"duration": 5,
		"ratio":    "16:9",
		"x_vendor": map[string]any{"preserve": true},
	}
	value, err := plugin.Engine.CallPath(t.Context(), "native", []string{"createTask"}, map[string]any{
		"body": map[string]any{"kind": "json", "value": original},
	})
	require.NoError(t, err)
	intent, ok := value.(map[string]any)
	require.True(t, ok)
	require.Equal(t, "doubao-seedance-2.0", intent["model"])
	requestBody, ok := intent["requestBody"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(5), requestBody["seconds"])
	nativeBody, ok := requestBody["__doubao_native_body"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "16:9", nativeBody["ratio"])
	require.Equal(t, map[string]any{"preserve": true}, nativeBody["x_vendor"])

	value, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", map[string]any{
		"model":         "doubao-seedance-2.0",
		"action":        intent["action"],
		"upstreamModel": "ark-video-id",
		"requestBody":   requestBody,
		"apiKey":        "secret",
		"baseUrl":       "https://ark.example",
	})
	require.NoError(t, err)
	descriptor, ok := value.(map[string]any)
	require.True(t, ok)
	body, ok := descriptor["body"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "ark-video-id", body["model"])
	assert.Equal(t, "image_to_video", descriptor["action"])
	assert.Equal(t, "16:9", body["ratio"])
	assert.Equal(t, map[string]any{"preserve": true}, body["x_vendor"])
	content, ok := body["content"].([]any)
	require.True(t, ok)
	require.Len(t, content, 2)
	assert.Equal(t, "text", content[0].(map[string]any)["type"])
	assert.Equal(t, "image_url", content[1].(map[string]any)["type"])
}

func TestDoubaoNativeVideoDurationIsBounded(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	_, err := plugin.Engine.CallPath(t.Context(), "native", []string{"createTask"}, map[string]any{
		"body": map[string]any{"kind": "json", "value": map[string]any{
			"model": "doubao-seedance-2.0", "content": []any{map[string]any{"type": "text", "text": "a cat"}}, "duration": 3601,
		}},
	})
	require.ErrorContains(t, err, "duration must be between 1 and 3600")
}

func TestDoubaoNativeVideoAutomaticDuration(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	value, err := plugin.Engine.CallPath(t.Context(), "native", []string{"createTask"}, map[string]any{
		"body": map[string]any{"kind": "json", "value": map[string]any{
			"model": "doubao-seedance-2.0", "content": []any{map[string]any{"type": "text", "text": "a cat"}}, "duration": -1,
		}},
	})
	require.NoError(t, err)
	requestBody := value.(map[string]any)["requestBody"].(map[string]any)
	assert.NotContains(t, requestBody, "seconds")
	ctx := map[string]any{"model": "doubao-seedance-2.0", "requestBody": requestBody, "baseUrl": "https://ark.example"}
	value, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
	require.NoError(t, err)
	assert.Equal(t, float64(-1), value.(map[string]any)["body"].(map[string]any)["duration"])
	value, err = plugin.Engine.Call(t.Context(), "extractUsage", ctx)
	require.NoError(t, err)
	assert.Greater(t, value.(map[string]any)["tokens"].(float64), float64(0))

	for _, duration := range []int{-2, 0, 3601} {
		_, err = plugin.Engine.CallPath(t.Context(), "native", []string{"createTask"}, map[string]any{
			"body": map[string]any{"kind": "json", "value": map[string]any{
				"model": "doubao-seedance-2.0", "content": []any{map[string]any{"type": "text", "text": "a cat"}}, "duration": duration,
			}},
		})
		require.ErrorContains(t, err, "duration must be between 1 and 3600")
	}
}
