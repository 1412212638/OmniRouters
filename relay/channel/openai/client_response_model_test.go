package openai

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const privateModel = "provider/internal-chat-deployment"
const publicModel = "public-chat-v1"

func configureAlias(c *gin.Context, info *relaycommon.RelayInfo, enabled bool) {
	common.SetContextKey(c, constant.ContextKeyOriginalModel, publicModel)
	common.SetContextKey(c, constant.ContextKeyChannelSetting, dto.ChannelSettings{ReturnRequestedModel: enabled})
	info.OriginModelName = publicModel
	info.InitChannelMeta(c)
	info.UpstreamModelName = privateModel
}

func TestClientModelResponseBoundary(t *testing.T) {
	oldTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 30
	t.Cleanup(func() { constant.StreamingTimeout = oldTimeout })
	for _, enabled := range []bool{false, true} {
		t.Run(strconv.FormatBool(enabled), func(t *testing.T) {
			expected := privateModel
			if enabled {
				expected = publicModel
			}
			raw := `{"id":"resp_id","model":"` + privateModel + `","output":[],"vendor":{"model":"` + privateModel + `"},"usage":{"input_tokens":41,"output_tokens":1,"total_tokens":42}}`
			c, w, resp, info := newResponsesChatTestContext(t, raw, false)
			info.RelayFormat = types.RelayFormatOpenAIResponses
			configureAlias(c, info, enabled)
			usage, apiErr := OaiResponsesHandler(c, info, resp)
			require.Nil(t, apiErr)
			require.Equal(t, 42, usage.TotalTokens)
			require.Equal(t, privateModel, info.ResponseModel.ReturnedModel)
			require.Equal(t, privateModel, info.UpstreamModelName)
			require.Equal(t, expected, gjson.Get(w.Body.String(), "model").Str)
			require.Equal(t, privateModel, gjson.Get(w.Body.String(), "vendor.model").Str)
			require.Equal(t, strconv.Itoa(w.Body.Len()), w.Header().Get("Content-Length"))
			if !enabled {
				require.Equal(t, raw, w.Body.String())
			}

			created := `{"type":"response.created","response":{"model":"` + privateModel + `"}}`
			delta := `{"type":"response.output_text.delta","delta":"` + privateModel + `"}`
			ended := `{"type":"response.completed","response":` + raw + `}`
			c, w, resp, info = newResponsesChatTestContext(t, "data: "+created+"\n\ndata: "+delta+"\n\ndata: "+ended+"\n\ndata: [DONE]\n\n", true)
			info.RelayFormat = types.RelayFormatOpenAIResponses
			configureAlias(c, info, enabled)
			usage, apiErr = OaiResponsesStreamHandler(c, info, resp)
			require.Nil(t, apiErr)
			require.Equal(t, 42, usage.TotalTokens)
			require.Contains(t, w.Body.String(), delta)
			require.Equal(t, privateModel, info.ResponseModel.ReturnedModel)
			var names []string
			for _, line := range strings.Split(w.Body.String(), "\n") {
				if payload, ok := strings.CutPrefix(line, "data: "); ok {
					if got := gjson.Get(payload, "response.model"); got.Exists() {
						names = append(names, got.Str)
					}
				}
			}
			require.Equal(t, []string{expected, expected}, names)
		})
	}
}

func TestClientModelChatConversionAndRetry(t *testing.T) {
	raw := `{"id":"r","model":"` + privateModel + `","object":"response","output":[],"usage":{"input_tokens":3,"output_tokens":1,"total_tokens":4}}`
	c, w, resp, info := newResponsesChatTestContext(t, raw, false)
	info.RelayMode = relayconstant.RelayModeChatCompletions
	configureAlias(c, info, true)
	usage, e := OaiResponsesToChatHandler(c, info, resp)
	require.Nil(t, e)
	require.Equal(t, 4, usage.TotalTokens)
	require.Equal(t, publicModel, gjson.Get(w.Body.String(), "model").Str)
	require.Equal(t, privateModel, info.ResponseModel.ReturnedModel)
	for _, enabled := range []bool{true, false} {
		configureAlias(c, info, enabled)
		w.Body.Reset()
		require.NoError(t, helper.StringData(c, `{"model":"`+privateModel+`","choices":[{"delta":{"content":"keep"}}]}`))
		name := privateModel
		if enabled {
			name = publicModel
		}
		require.Contains(t, w.Body.String(), `"model":"`+name+`"`)
	}
}

func TestClientModelNativeChatAndDiagnostic(t *testing.T) {
	oldTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 30
	t.Cleanup(func() { constant.StreamingTimeout = oldTimeout })
	usageJSON := `"usage":{"prompt_tokens":7,"completion_tokens":3,"total_tokens":10,"prompt_tokens_details":{"cached_tokens":2}}`
	for _, stream := range []bool{false, true} {
		t.Run(strconv.FormatBool(stream), func(t *testing.T) {
			raw := `{"model":"` + privateModel + `","choices":[{"message":{"role":"assistant","content":"` + privateModel + `"}}],` + usageJSON + `}`
			if stream {
				raw = "data: " + `{"model":"` + privateModel + `","choices":[{"index":0,"delta":{"content":"` + privateModel + `"}}]}` + "\n\ndata: " + `{"model":"` + privateModel + `","choices":[],` + usageJSON + `}` + "\n\ndata: [DONE]\n\n"
			}
			c, w, resp, info := newResponsesChatTestContext(t, raw, stream)
			c.Header(common.RequestIdKey, c.GetString(common.RequestIdKey))
			c.Header("X-New-Api-Version", common.Version)
			resp.Header["x-oneapi-request-id"] = []string{"private-id", "second-id"}
			resp.Header["x-new-api-version"] = []string{"private-build"}
			resp.Header["x-upstream-request-id"] = []string{"nested-id"}
			resp.Header.Set("X-Codex-Turn-State", "turn-state")
			info.RelayMode = relayconstant.RelayModeChatCompletions
			configureAlias(c, info, true)
			handler := OpenaiHandler
			if stream {
				handler = OaiStreamHandler
			}
			usage, e := handler(c, info, resp)
			require.Nil(t, e)
			require.Equal(t, 10, usage.TotalTokens)
			require.Equal(t, 2, usage.PromptTokensDetails.CachedTokens)
			headers := w.Result().Header
			require.Equal(t, []string{"responses-test"}, headers.Values(common.RequestIdKey))
			require.Equal(t, []string{common.Version}, headers.Values("X-New-Api-Version"))
			require.Empty(t, headers.Values(common.UpstreamRequestIdKey))
			require.Equal(t, "turn-state", headers.Get("X-Codex-Turn-State"))
			require.Contains(t, w.Body.String(), `"content":"`+privateModel+`"`)
			require.Contains(t, w.Body.String(), `"model":"`+publicModel+`"`)
			require.NotContains(t, w.Body.String(), `"model":"`+privateModel+`"`)
			logInfo := model.NewLogOther()
			service.AppendResponseModelLogInfo(info, logInfo)
			stored := logInfo.JSONString()
			require.Equal(t, privateModel, gjson.Get(stored, "admin_info.response_model.returned_model").Str)
			require.Equal(t, publicModel, gjson.Get(stored, "admin_info.response_model.client_model").Str)
			require.False(t, gjson.Get(stored, "response_model").Exists())
		})
	}
}

// Measure local first-content writes and parallel long streams against an in-memory
// HTTP writer, keeping transport and model inference out of both runs.
func BenchmarkClientModelStream(b *testing.B) {
	gin.SetMode(gin.TestMode)
	chunk := `{"id":"chatcmpl-1","model":"` + privateModel + `","choices":[{"index":0,"delta":{"content":"some output"}}]}`
	for _, n := range []int{1, 256} {
		for _, enabled := range []bool{false, true} {
			b.Run(fmt.Sprintf("chunks%d/on%t", n, enabled), func(b *testing.B) {
				b.ReportAllocs()
				b.RunParallel(func(pb *testing.PB) {
					w := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(w)
					c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
					info := &relaycommon.RelayInfo{RelayFormat: types.RelayFormatOpenAI, RelayMode: relayconstant.RelayModeChatCompletions}
					configureAlias(c, info, enabled)
					for pb.Next() {
						for i := 0; i < n; i++ {
							w.Body.Reset()
							if err := helper.StringData(c, chunk); err != nil {
								b.Error(err)
								return
							}
						}
					}
				})
			})
		}
	}
}

func TestClientModelMessagesAndEscaping(t *testing.T) {
	c, w, _, info := newResponsesChatTestContext(t, "", true)
	info.RelayFormat = types.RelayFormatClaude
	configureAlias(c, info, true)
	info.OriginModelName = `alias"with\escapes`
	info.InitChannelMeta(c)
	raw := `{"type":"message_start","message":{"model":"private","unknown":42}}`
	helper.ClaudeChunkData(c, dto.ClaudeResponse{Type: "message_start"}, raw)
	parts := strings.Split(w.Body.String(), "data: ")
	require.Len(t, parts, 2)
	require.Equal(t, info.OriginModelName, gjson.Get(parts[1], "message.model").Str)
	require.Equal(t, int64(42), gjson.Get(parts[1], "message.unknown").Int())
	w.Body.Reset()
	delta := `{"type":"content_block_delta","delta":{"model":"private"}}`
	helper.ClaudeChunkData(c, dto.ClaudeResponse{Type: "content_block_delta"}, delta)
	require.Contains(t, w.Body.String(), delta)
	for _, raw := range []string{`{"unrelated":{"model":"private"}}`, `{"model":null}`, `{"model":12}`} {
		require.Equal(t, raw, relaycommon.ClientModelJSON(c, raw, "model"))
	}
}
