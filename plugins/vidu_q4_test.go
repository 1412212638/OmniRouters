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

func TestViduQ4(t *testing.T) {
	source, err := builtinplugins.Source("vidu")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "vidu"})
	require.NoError(t, err)
	const model = "viduq4-preview"
	const image = "https://media.example.com/a.jpg"
	expr, ok := billing_setting.GetBuiltinBillingExpr(model)
	require.True(t, ok)
	for _, tc := range []struct {
		path     string
		req      map[string]any
		estimate float64
	}{
		{"text2video", map[string]any{"prompt": "dawn", "audio": false, "seed": 0}, 80},
		{"img2video", map[string]any{"images": []string{image}, "is_rec": false, "resolution": "540p", "seconds": 3}, 27},
		{"start-end2video", map[string]any{"images": []string{image, image}, "prompt": "dawn", "duration": 16, "resolution": "4K"}, 1024},
		{"reference2video", map[string]any{"images": []string{image}, "prompt": "dawn", "sounds": []string{"https://media.example.com/a.mp3"}, "resolution": "2K"}, 160},
		{"reference2video", map[string]any{"images": []string{image, image}, "metadata": map[string]any{"action": "reference_to_video", "resolution": "1080p"}, "prompt": "dawn"}, 80},
	} {
		t.Run(tc.path, func(t *testing.T) {
			tc.req["model"] = model
			ctx := map[string]any{"model": model, "upstreamModel": model, "baseUrl": "https://vendor.example", "apiKey": "fixture", "body": map[string]any{"kind": "json", "value": tc.req}}
			call := func(hook string, args ...any) map[string]any {
				t.Helper()
				v, err := plugin.Engine.Call(t.Context(), hook, append([]any{ctx}, args...)...)
				require.NoError(t, err)
				return viduTestObject(t, v)
			}
			for _, protocol := range []string{"openai_video", "openai_responses"} {
				intent, err := plugin.Engine.CallPath(t.Context(), "protocols", []string{protocol, "decodeRequest"}, ctx)
				require.NoError(t, err)
				ctx["requestBody"] = viduTestObject(t, intent)["requestBody"]
				submit := call("buildSubmitRequest")
				require.Equal(t, "https://vendor.example/ent/v2/"+tc.path, submit["url"])
				body := viduTestObject(t, submit["body"])
				require.Equal(t, model, body["model"])
				require.NotContains(t, body, "metadata")
				if tc.path == "text2video" {
					require.Equal(t, false, body["audio"])
					require.Equal(t, float64(0), body["seed"])
				}
				require.Equal(t, tc.estimate, call("extractUsage")["credits"])
			}
			ctx["taskId"] = call("parseSubmitResponse", map[string]any{"body": map[string]any{"task_id": "id/1", "state": "created"}})["taskId"]
			require.Equal(t, "https://vendor.example/ent/v2/tasks/id%2F1/creations", call("buildQueryRequest")["url"])
			for state, want := range map[string]string{"created": "SUBMITTED", "queueing": "SUBMITTED", "processing": "IN_PROGRESS", "failed": "FAILURE"} {
				require.Equal(t, want, call("parseTaskResult", map[string]any{"state": state})["status"])
			}
			snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), ExprVersion: 1, TaskUsageBilling: true, QuotaPerUnit: 1000000, GroupRatio: 2, UsageFacts: call("extractUsage")}
			reserved, _, err := service.EvaluateTaskCompletionUsage(snap, nil)
			require.NoError(t, err)
			require.EqualValues(t, tc.estimate*100000, reserved.ActualQuotaAfterGroup)
			const url = "https://media.example.com/clip.mp4"
			terminal := map[string]any{"state": "success", "creations": []any{map[string]any{"url": url}}}
			for _, credits := range []any{nil, -1, 0.5, "0", 1249} {
				if credits != nil {
					terminal["credits"] = credits
				}
				result := call("parseTaskResult", terminal)
				require.Equal(t, "SUCCESS", result["status"])
				require.Equal(t, url, result["url"])
				facts := call("extractUsageOnComplete", result, terminal)
				require.Equal(t, true, facts["reconciliation_pending"])
				require.Equal(t, facts, viduTestObject(t, result["state"])["billing"])
			}
			for _, credits := range []int{0, 50, 1248} {
				terminal["credits"] = credits
				result := call("parseTaskResult", terminal)
				facts := call("extractUsageOnComplete", result, terminal)
				require.Equal(t, true, facts["credits_actual"])
				require.Equal(t, facts, viduTestObject(t, result["state"])["billing"])
				final, _, err := service.EvaluateTaskCompletionUsage(snap, facts)
				require.NoError(t, err)
				require.Equal(t, credits*100000, final.ActualQuotaAfterGroup)
			}
			ctx["data"] = terminal
			ctx["clientRequest"] = map[string]any{"method": "GET"}
			ctx["artifactKey"] = "video"
			content := call("buildContentRequest")
			require.Equal(t, url, content["url"])
			require.Equal(t, true, content["credentialless"])
		})
	}
	for _, req := range []map[string]any{
		{"duration": 2}, {"seconds": 17}, {"duration": 3.5}, {"duration": 5, "seconds": 4},
		{"resolution": "360p"}, {"metadata": map[string]any{"duration": 999999}},
		{"metadata": map[string]any{"model": "viduq1"}}, {"aspect_ratio": "21:9"},
		{"audio": "true"}, {"videos": []string{image}}, {"action": "reference_to_video"}, {"action": []string{"text_to_video"}},
		{"images": []string{image}, "sounds": []string{image, image, image, image}},
		{"action": "image_to_video", "images": []string{image, image}},
	} {
		req["prompt"] = "dawn"
		req["model"] = model
		for _, hook := range []string{"extractUsage", "buildSubmitRequest"} {
			_, err := plugin.Engine.Call(t.Context(), hook, map[string]any{"requestBody": req, "upstreamModel": model})
			require.Error(t, err, "%s: %v", hook, req)
		}
	}
}
