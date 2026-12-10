package plugins_test

import (
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/stretchr/testify/require"
)

func TestViduAdvertising(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)
	for _, tc := range []struct {
		model, resolution, mode, path, auth, template string
		rate                                          int
	}{
		{"agent-ecommerce-ad-1.0", "1080p", "", "/ent/v2/ad-one-click", "Token", "", 40},
		{"agent-drama-ad-1.0", "720p", "standard", "/ent/v2/template", "Bearer", "new_drama_ads", 34},
		{"agent-drama-ad-1.0", "720p", "fast", "/ent/v2/template", "Bearer", "short_drama_ads_fast", 21},
		{"agent-drama-ad-1.0", "1080p", "standard", "/ent/v2/template", "Bearer", "new_drama_ads", 85},
	} {
		t.Run(tc.model+tc.resolution+tc.mode, func(t *testing.T) {
			request := map[string]any{"model": tc.model, "images": []any{"https://assets.example/product.jpg"}}
			if tc.mode != "" {
				request["mode"], request["resolution"], request["duration"], request["prompt"] = tc.mode, tc.resolution, 15, "A shopkeeper opens a parcel."
				request["watermark"] = false
			}
			ctx := map[string]any{"model": tc.model, "upstreamModel": tc.model, "apiKey": "test-key", "baseUrl": "https://vendor.example", "body": map[string]any{"kind": "json", "value": request}}
			for _, protocol := range []string{"openai_video", "openai_responses"} {
				resolved, err := plugin.Engine.CallPath(t.Context(), "protocols", []string{protocol, "decodeRequest"}, ctx)
				require.NoError(t, err)
				ctx["requestBody"] = viduTestObject(t, resolved)["requestBody"]
			}
			call := func(hook string, args ...any) map[string]any {
				value, err := plugin.Engine.Call(t.Context(), hook, append([]any{ctx}, args...)...)
				require.NoError(t, err)
				return viduTestObject(t, value)
			}
			submit := call("buildSubmitRequest")
			require.Equal(t, "https://vendor.example"+tc.path, submit["url"])
			require.Equal(t, tc.auth+" test-key", viduTestObject(t, submit["headers"])["Authorization"])
			body := viduTestObject(t, submit["body"])
			require.Equal(t, float64(15), body["duration"])
			if tc.mode == "" {
				require.NotContains(t, body, "resolution")
			} else {
				require.Equal(t, tc.template, body["template"])
				require.Equal(t, false, body["watermark"])
			}
			ctx["taskId"] = call("parseSubmitResponse", map[string]any{"body": map[string]any{"task_id": "task/1", "state": "created", "credits": 1}})["taskId"]
			query := call("buildQueryRequest")
			require.Equal(t, "Token test-key", viduTestObject(t, query["headers"])["Authorization"])
			require.Equal(t, "https://vendor.example/ent/v2/tasks/task%2F1/creations", query["url"])
			require.Equal(t, "32%", call("parseTaskResult", map[string]any{"state": "processing", "progress": 32})["progress"])
			require.Equal(t, "FAILURE", call("parseTaskResult", map[string]any{"state": "failed"})["status"])
			facts := call("extractUsage")
			ctx["billingUsageFacts"] = facts
			require.Equal(t, float64(tc.rate), facts["credits_per_second"])
			require.Equal(t, float64(15*tc.rate), facts["credits"])
			expr, ok := billing_setting.GetBuiltinBillingExpr(tc.model)
			require.True(t, ok)
			snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), ExprVersion: 1, TaskUsageBilling: true, QuotaPerUnit: 1000000, GroupRatio: 1, UsageFacts: facts}
			reserved, _, err := service.EvaluateTaskCompletionUsage(snap, nil)
			require.NoError(t, err)
			require.Equal(t, 15*tc.rate*50000, reserved.ActualQuotaAfterGroup)
			terminal := map[string]any{"state": "success", "creations": []any{map[string]any{"url": "https://assets.example/final.mp4"}}}
			for _, seconds := range []int{0, 10, 20} {
				terminal["credits"] = seconds * tc.rate
				result := call("parseTaskResult", terminal)
				require.Equal(t, "https://assets.example/final.mp4", result["url"])
				actual := call("extractUsageOnComplete", result, terminal)
				final, _, err := service.EvaluateTaskCompletionUsage(snap, actual)
				require.NoError(t, err)
				require.Equal(t, seconds*tc.rate*50000, final.ActualQuotaAfterGroup)
			}
			delete(terminal, "credits")
			state := viduTestObject(t, call("parseTaskResult", terminal)["state"])
			require.Equal(t, true, viduTestObject(t, state["billing"])["reconciliation_pending"])
			for _, invalid := range []any{nil, false, "0", -1, 0.5} {
				terminal["credits"] = invalid
				require.Equal(t, true, call("extractUsageOnComplete", nil, terminal)["reconciliation_pending"])
			}
			request["duration"] = 61
			ctx["requestBody"] = request
			_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
			require.Error(t, err)
			if tc.mode != "" {
				request["duration"], request["mode"], request["resolution"] = 15, "fast", "1080p"
				_, err = plugin.Engine.Call(t.Context(), "buildSubmitRequest", ctx)
				require.Error(t, err)
			}
		})
	}
}
