package plugins_test

import (
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/service"
	"github.com/stretchr/testify/require"
)

func TestSeed3DUsageAndLimits(t *testing.T) {
	plugin := newDoubaoProfilePlugin(t)
	const alias = "doubao-seed3d-3.0"
	image := map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://media.example/front.jpg"}}
	mesh := map[string]any{"type": "file_url", "role": "mesh_to_texture", "file_url": map[string]any{"url": "https://media.example/model.glb"}}
	usage := func(body map[string]any) (any, error) {
		return plugin.Engine.Call(t.Context(), "extractUsage", map[string]any{"model": alias, "requestBody": body})
	}
	for _, tc := range []struct {
		body              map[string]any
		geometry, texture int
	}{
		{map[string]any{"content": []any{image}, "geometry_quality": "low", "texture": false, "face": 10000}, 14000, 0},
		{map[string]any{"content": []any{image}, "geometry_quality": "high"}, 34000, 24000},
		{map[string]any{"content": []any{image}, "geometry_quality": "ultra", "texture_resolution": "8k", "face": 3500000}, 182000, 36000},
		{map[string]any{"content": []any{mesh, image}, "preserve_uv": false}, 0, 24000},
	} {
		v, err := usage(tc.body)
		require.NoError(t, err)
		facts := seedanceObject(t, v)
		require.EqualValues(t, tc.geometry, facts["geometry_tokens"])
		require.EqualValues(t, tc.texture, facts["texture_tokens"])
	}
	for _, body := range []map[string]any{
		{"content": []any{mesh}}, {"content": []any{image, mesh}, "texture": true},
		{"content": []any{image, mesh}, "geometry_quality": "low"},
		{"content": []any{image, image}, "geometry_quality": "medium"},
		{"content": []any{image}, "geometry_quality": "low", "geometry_detail": "micro"},
		{"content": []any{image}, "geometry_quality": "ultra", "face": 3500001},
		{"content": []any{image}, "geometry_quality": "high", "texture": false, "texture_resolution": "4k"},
		{"content": []any{image}, "geometry_quality": "high", "file_format": "stl"},
		{"content": []any{image}, "geometry_quality": "high", "texture_resolution": "16k"},
	} {
		_, err := usage(body)
		require.Error(t, err)
	}
	const expr = `tier("base", u("geometry_tokens") * 80 / 1000000 + u("texture_tokens") * 100 / 1000000)`
	snap := &billingexpr.BillingSnapshot{
		ExprString:       expr,
		ExprHash:         billingexpr.ExprHashString(expr),
		ExprVersion:      1,
		TaskUsageBilling: true,
		QuotaPerUnit:     10000,
		GroupRatio:       0.5,
	}
	for _, tc := range []struct {
		geometry, texture any
		quota             int
	}{
		{34000, 24000, 25600}, {0, 36000, 18000}, {14000, 0, 5600}, {0, 0, 0},
		{0, nil, -1}, {-1, 0, -1}, {182001, 0, -1}, {0, 36001, -1}, {0, 1.5, -1},
	} {
		details := map[string]any{"geometry_tokens": tc.geometry, "texture_tokens": tc.texture}
		result := map[string]any{"status": "succeeded", "usage": map[string]any{"completion_tokens_details": details}}
		v, err := plugin.Engine.Call(t.Context(), "extractUsageOnComplete", map[string]any{"model": alias}, nil, result)
		require.NoError(t, err)
		facts := seedanceObject(t, v)
		if tc.quota < 0 {
			require.Equal(t, map[string]any{"reconciliation_pending": true}, facts)
			continue
		}
		settled, _, err := service.EvaluateTaskCompletionUsage(snap, facts)
		require.NoError(t, err)
		require.Equal(t, tc.quota, settled.ActualQuotaAfterGroup)
	}
}
