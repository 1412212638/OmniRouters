package gemini

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeminiChatHandlerCompletionTokensExcludeToolUsePromptTokens(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatGemini,
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}

	payload := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "ok"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        151,
			ToolUsePromptTokenCount: 18329,
			CandidatesTokenCount:    1089,
			ThoughtsTokenCount:      1120,
			TotalTokenCount:         20689,
		},
	}

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiChatHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 18480, usage.PromptTokens)
	require.Equal(t, 2209, usage.CompletionTokens)
	require.Equal(t, 20689, usage.TotalTokens)
	require.Equal(t, 1120, usage.CompletionTokenDetails.ReasoningTokens)
}

func TestGeminiStreamHandlerCompletionTokensExcludeToolUsePromptTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	oldStreamingTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 300
	t.Cleanup(func() {
		constant.StreamingTimeout = oldStreamingTimeout
	})

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}

	chunk := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "partial"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        151,
			ToolUsePromptTokenCount: 18329,
			CandidatesTokenCount:    1089,
			ThoughtsTokenCount:      1120,
			TotalTokenCount:         20689,
		},
	}

	chunkData, err := common.Marshal(chunk)
	require.NoError(t, err)

	streamBody := []byte("data: " + string(chunkData) + "\n" + "data: [DONE]\n")
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(streamBody)),
	}

	usage, newAPIError := geminiStreamHandler(c, info, resp, func(_ string, _ *dto.GeminiChatResponse) bool {
		return true
	})
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 18480, usage.PromptTokens)
	require.Equal(t, 2209, usage.CompletionTokens)
	require.Equal(t, 20689, usage.TotalTokens)
	require.Equal(t, 1120, usage.CompletionTokenDetails.ReasoningTokens)
}

func TestGeminiTextGenerationHandlerPromptTokensIncludeToolUsePromptTokens(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-3-flash-preview:generateContent", nil)

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}

	payload := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "ok"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        151,
			ToolUsePromptTokenCount: 18329,
			CandidatesTokenCount:    1089,
			ThoughtsTokenCount:      1120,
			TotalTokenCount:         20689,
		},
	}

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiTextGenerationHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 18480, usage.PromptTokens)
	require.Equal(t, 2209, usage.CompletionTokens)
	require.Equal(t, 20689, usage.TotalTokens)
	require.Equal(t, 1120, usage.CompletionTokenDetails.ReasoningTokens)
}

func TestGeminiChatHandlerUsesEstimatedPromptTokensWhenUsagePromptMissing(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatGemini,
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	payload := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "ok"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        0,
			ToolUsePromptTokenCount: 0,
			CandidatesTokenCount:    90,
			ThoughtsTokenCount:      10,
			TotalTokenCount:         110,
		},
	}

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiChatHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 20, usage.PromptTokens)
	require.Equal(t, 100, usage.CompletionTokens)
	require.Equal(t, 110, usage.TotalTokens)
}

func TestGeminiStreamHandlerUsesEstimatedPromptTokensWhenUsagePromptMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	oldStreamingTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 300
	t.Cleanup(func() {
		constant.StreamingTimeout = oldStreamingTimeout
	})

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	chunk := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "partial"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        0,
			ToolUsePromptTokenCount: 0,
			CandidatesTokenCount:    90,
			ThoughtsTokenCount:      10,
			TotalTokenCount:         110,
		},
	}

	chunkData, err := common.Marshal(chunk)
	require.NoError(t, err)

	streamBody := []byte("data: " + string(chunkData) + "\n" + "data: [DONE]\n")
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(streamBody)),
	}

	usage, newAPIError := geminiStreamHandler(c, info, resp, func(_ string, _ *dto.GeminiChatResponse) bool {
		return true
	})
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 20, usage.PromptTokens)
	require.Equal(t, 100, usage.CompletionTokens)
	require.Equal(t, 110, usage.TotalTokens)
}

func TestGeminiTextGenerationHandlerUsesEstimatedPromptTokensWhenUsagePromptMissing(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-3-flash-preview:generateContent", nil)

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	payload := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "ok"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:        0,
			ToolUsePromptTokenCount: 0,
			CandidatesTokenCount:    90,
			ThoughtsTokenCount:      10,
			TotalTokenCount:         110,
		},
	}

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiTextGenerationHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 20, usage.PromptTokens)
	require.Equal(t, 100, usage.CompletionTokens)
	require.Equal(t, 110, usage.TotalTokens)
}

func TestGeminiChatHandlerMissingUsageMetadataBuildsEstimatedBillingUsage(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatGemini,
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	body := []byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]}}]}`)
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiChatHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 20, usage.PromptTokens)
	require.NotNil(t, usage.BillingUsage)
	require.True(t, usage.BillingUsage.Estimated)
	require.Equal(t, dto.BillingUsageSourceGeminiChat, usage.BillingUsage.Source)
	require.Equal(t, dto.BillingUsageSemanticGemini, usage.BillingUsage.Semantic)
	require.NotNil(t, usage.BillingUsage.GeminiUsageMetadata)
	require.Equal(t, usage.PromptTokens, usage.BillingUsage.GeminiUsageMetadata.PromptTokenCount)
	require.Equal(t, usage.CompletionTokens, usage.BillingUsage.GeminiUsageMetadata.CandidatesTokenCount)
	require.True(t, common.GetContextKeyBool(c, constant.ContextKeyLocalCountTokens))
}

func TestGeminiStreamHandlerPromptOnlyUsageMetadataEstimatesCompletionTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	oldStreamingTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 300
	t.Cleanup(func() {
		constant.StreamingTimeout = oldStreamingTimeout
	})

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	// Simulates a client aborting the stream before the final chunk: text was
	// streamed but the last observed usageMetadata only carries prompt tokens.
	chunk := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "partial streamed answer before disconnect"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount: 151,
			TotalTokenCount:  151,
		},
	}

	chunkData, err := common.Marshal(chunk)
	require.NoError(t, err)

	streamBody := []byte("data: " + string(chunkData) + "\n" + "data: [DONE]\n")
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(streamBody)),
	}

	usage, newAPIError := geminiStreamHandler(c, info, resp, func(_ string, _ *dto.GeminiChatResponse) bool {
		return true
	})
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 151, usage.PromptTokens)
	require.Greater(t, usage.CompletionTokens, 0)
	require.Equal(t, usage.PromptTokens+usage.CompletionTokens, usage.TotalTokens)
	require.NotNil(t, usage.BillingUsage)
	require.True(t, usage.BillingUsage.Estimated)
	require.NotNil(t, usage.BillingUsage.GeminiUsageMetadata)
	require.Equal(t, usage.CompletionTokens, usage.BillingUsage.GeminiUsageMetadata.CandidatesTokenCount)
}

func TestGeminiChatHandlerPromptOnlyUsageMetadataEstimatesCompletionTokens(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatGemini,
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}

	payload := dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Role: "model",
					Parts: []dto.GeminiPart{
						{Text: "answer text without candidate token count"},
					},
				},
			},
		},
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount: 151,
			TotalTokenCount:  151,
		},
	}

	body, err := common.Marshal(payload)
	require.NoError(t, err)

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	usage, newAPIError := GeminiChatHandler(c, info, resp)
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 151, usage.PromptTokens)
	require.Greater(t, usage.CompletionTokens, 0)
	require.Equal(t, usage.PromptTokens+usage.CompletionTokens, usage.TotalTokens)
	require.NotNil(t, usage.BillingUsage)
	require.True(t, usage.BillingUsage.Estimated)
}

func TestGeminiStreamHandlerEmptyUsageMetadataBuildsEstimatedBillingUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)

	oldStreamingTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 300
	t.Cleanup(func() {
		constant.StreamingTimeout = oldStreamingTimeout
	})

	info := &relaycommon.RelayInfo{
		OriginModelName: "gemini-3-flash-preview",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gemini-3-flash-preview",
		},
	}
	info.SetEstimatePromptTokens(20)

	streamBody := []byte("data: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"partial\"}]}}],\"usageMetadata\":{}}\n" + "data: [DONE]\n")
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(streamBody)),
	}

	usage, newAPIError := geminiStreamHandler(c, info, resp, func(_ string, _ *dto.GeminiChatResponse) bool {
		return true
	})
	require.Nil(t, newAPIError)
	require.NotNil(t, usage)
	require.Equal(t, 20, usage.PromptTokens)
	require.NotNil(t, usage.BillingUsage)
	require.True(t, usage.BillingUsage.Estimated)
	require.Equal(t, dto.BillingUsageSourceGeminiChat, usage.BillingUsage.Source)
	require.NotNil(t, usage.BillingUsage.GeminiUsageMetadata)
	require.Equal(t, usage.PromptTokens, usage.BillingUsage.GeminiUsageMetadata.PromptTokenCount)
	require.Equal(t, usage.CompletionTokens, usage.BillingUsage.GeminiUsageMetadata.CandidatesTokenCount)
	require.True(t, common.GetContextKeyBool(c, constant.ContextKeyLocalCountTokens))
}

func TestGeminiInlineUsageSettlement(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldTimeout := constant.StreamingTimeout
	constant.StreamingTimeout = 300
	t.Cleanup(func() { constant.StreamingTimeout = oldTimeout })

	media := func(mimeType, data string) dto.GeminiPart {
		return dto.GeminiPart{InlineData: &dto.GeminiInlineData{MimeType: mimeType, Data: data}}
	}
	// 4800 bytes of 16-bit mono PCM at 24 kHz, or 100 ms.
	pcm := strings.Repeat("A", 6400)
	audio := media("audio/L16;codec=pcm;rate=24000", pcm)
	image := media("IMAGE/PNG", "iVBORw0KGgo=")
	promptOnly := dto.GeminiUsageMetadata{
		PromptTokenCount: 12, ToolUsePromptTokenCount: 3, TotalTokenCount: 15, CachedContentTokenCount: 4,
		PromptTokensDetails:        []dto.GeminiPromptTokensDetails{{Modality: "AUDIO", TokenCount: 2}},
		ToolUsePromptTokensDetails: []dto.GeminiPromptTokensDetails{{Modality: "TEXT", TokenCount: 3}},
		CandidatesTokensDetails:    []dto.GeminiPromptTokensDetails{{Modality: "AuDiO", TokenCount: 999}},
	}
	actual := promptOnly
	actual.CandidatesTokenCount, actual.TotalTokenCount = 42, 57
	actual.CandidatesTokensDetails = []dto.GeminiPromptTokensDetails{{Modality: "AUDIO", TokenCount: 31}}

	for _, tc := range []struct {
		name                      string
		parts                     []dto.GeminiPart
		metadata                  dto.GeminiUsageMetadata
		prompt, completion, audio int
		estimated                 bool
	}{
		{"split audio", []dto.GeminiPart{audio, audio, audio}, dto.GeminiUsageMetadata{}, 20, 8, 8, true},
		{"unsplit audio", []dto.GeminiPart{media("audio/pcm;rate=24000", strings.Repeat(pcm, 3))}, dto.GeminiUsageMetadata{}, 20, 8, 8, true},
		{"stereo", []dto.GeminiPart{media("audio/l16;rate=24000;channels=2", pcm)}, dto.GeminiUsageMetadata{}, 20, 2, 2, true},
		{"prompt only", []dto.GeminiPart{audio, audio, audio}, promptOnly, 15, 8, 8, true},
		{"mixed media", []dto.GeminiPart{image, audio}, promptOnly, 15, 1403, 3, true},
		{"images clear stale audio", []dto.GeminiPart{image, image}, promptOnly, 15, 2800, 0, true},
		{"actual completion prevails", []dto.GeminiPart{audio, audio, audio}, actual, 15, 42, 31, false},
		{"unmeasurable media", []dto.GeminiPart{media("audio/mpeg", pcm), media("video/mp4", pcm), media("image/jpeg", " ")}, dto.GeminiUsageMetadata{}, 20, 0, 0, true},
	} {
		for _, mode := range []string{"chat", "gemini", "stream"} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				c, _ := gin.CreateTestContext(httptest.NewRecorder())
				c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini:generateContent", nil)
				info := &relaycommon.RelayInfo{RelayFormat: types.RelayFormatGemini, ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "gemini-tts"}}
				info.SetEstimatePromptTokens(20)
				frame := func(parts []dto.GeminiPart, metadata dto.GeminiUsageMetadata) []byte {
					body, err := common.Marshal(dto.GeminiChatResponse{
						Candidates:    []dto.GeminiChatCandidate{{Content: dto.GeminiChatContent{Role: "model", Parts: parts}}},
						UsageMetadata: metadata,
					})
					require.NoError(t, err)
					return body
				}
				var usage *dto.Usage
				var apiErr *types.NewAPIError
				switch mode {
				case "stream":
					var body strings.Builder
					for _, part := range tc.parts {
						body.WriteString("data: " + string(frame([]dto.GeminiPart{part}, dto.GeminiUsageMetadata{})) + "\n")
					}
					body.WriteString("data: " + string(frame(nil, tc.metadata)) + "\ndata: [DONE]\n")
					usage, apiErr = GeminiTextGenerationStreamHandler(c, info, &http.Response{Body: io.NopCloser(strings.NewReader(body.String()))})
				case "gemini":
					usage, apiErr = GeminiTextGenerationHandler(c, info, &http.Response{Body: io.NopCloser(bytes.NewReader(frame(tc.parts, tc.metadata)))})
				case "chat":
					info.RelayFormat = types.RelayFormatOpenAI
					usage, apiErr = GeminiChatHandler(c, info, &http.Response{Body: io.NopCloser(bytes.NewReader(frame(tc.parts, tc.metadata)))})
				}
				require.Nil(t, apiErr)
				require.NotNil(t, usage)
				require.NotNil(t, usage.BillingUsage)
				settled, ok := usage.BillingUsage.CanonicalUsage()
				require.True(t, ok)
				for _, u := range []*dto.Usage{usage, settled} {
					require.Equal(t, tc.prompt, u.PromptTokens)
					require.Equal(t, tc.completion, u.CompletionTokens)
					require.Equal(t, tc.audio, u.CompletionTokenDetails.AudioTokens)
					require.Equal(t, tc.prompt+tc.completion, u.TotalTokens)
				}
				prices := service.BuildTieredTokenParams(settled, false, map[string]bool{"ao": true})
				require.Equal(t, float64(tc.audio), prices.AO)
				require.Equal(t, float64(tc.completion-tc.audio), prices.C)
				require.Equal(t, tc.estimated, usage.BillingUsage.Estimated)
				require.Equal(t, tc.estimated, common.GetContextKeyBool(c, constant.ContextKeyLocalCountTokens))
				if tc.metadata.ToolUsePromptTokenCount > 0 {
					metadata := usage.BillingUsage.GeminiUsageMetadata
					require.Equal(t, 12, metadata.PromptTokenCount)
					require.Equal(t, tc.metadata.ToolUsePromptTokenCount, metadata.ToolUsePromptTokenCount)
					require.Equal(t, tc.metadata.ToolUsePromptTokensDetails, metadata.ToolUsePromptTokensDetails)
					require.Equal(t, tc.metadata.CachedContentTokenCount, settled.PromptTokensDetails.CachedTokens)
					require.Equal(t, 2, settled.PromptTokensDetails.AudioTokens)
				}
			})
		}
	}
}

func TestGeminiPCMRejectsUnusableData(t *testing.T) {
	for _, tc := range []struct{ name, rate, channels, data string }{
		{"missing rate", "", "1", "AAA="}, {"rate too low", "7999", "1", "AAA="}, {"rate too high", "192001", "1", "AAA="},
		{"invalid channels", "24000", "9", "AAA="}, {"partial sample", "24000", "1", "AA=="},
		{"partial stereo frame", "24000", "2", "AAA="}, {"empty", "24000", "1", ""},
		{"invalid alphabet", "24000", "1", "A!AA"}, {"truncated", "24000", "1", "AAA"},
		{"early padding on decoder block boundary", "24000", "1", strings.Repeat("A", 1023) + "=AAA="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, frames := geminiPCMFrames(map[string]string{"rate": tc.rate, "channels": tc.channels}, tc.data)
			require.Zero(t, frames)
		})
	}
	// The final sample spans two input blocks, with a line break before the padding.
	data := base64.StdEncoding.EncodeToString(make([]byte, 770))
	rate, frames := geminiPCMFrames(map[string]string{"rate": "8000"}, data[:len(data)-1]+"\r\n"+data[len(data)-1:])
	require.Equal(t, 8000, rate)
	require.EqualValues(t, 385, frames)
}

func TestGeminiInlineEstimateAuditsSaturation(t *testing.T) {
	info := &relaycommon.RelayInfo{}
	usage := &dto.Usage{}
	inline := geminiInlineOutput{images: common.MaxQuota}
	require.True(t, inline.fillZeroCompletion(info, usage))
	require.Equal(t, common.MaxQuota, usage.CompletionTokens)
	require.NotNil(t, info.QuotaClamp)
	require.Equal(t, common.QuotaClampOverflow, info.QuotaClamp.Kind)
}

func TestGeminiInlineUsagePreservesForwardedBillingMetadata(t *testing.T) {
	pcm := dto.GeminiPart{InlineData: &dto.GeminiInlineData{MimeType: "audio/l16;rate=24000", Data: strings.Repeat("A", 6400)}}
	openAI := dto.Usage{InputTokens: 100, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 30}}
	actual := openAI
	actual.OutputTokens, actual.TotalTokens, actual.CompletionTokenDetails.AudioTokens = 9, 109, 6
	for _, tc := range []struct {
		name                             string
		upstream                         *dto.BillingUsage
		wantOutput, wantAudio, wantCache int
		estimated                        bool
	}{
		{"OpenAI prompt only", dto.NewOpenAIResponsesBillingUsage(&openAI), 3, 3, 30, true},
		{"OpenAI actual", dto.NewOpenAIResponsesBillingUsage(&actual), 9, 6, 30, false},
		{"Claude prompt only", dto.NewClaudeMessagesBillingUsage(&dto.ClaudeUsage{InputTokens: 100, CacheReadInputTokens: 25}), 3, 0, 25, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "gemini-tts"}}
			response := dto.GeminiChatResponse{
				Candidates:    []dto.GeminiChatCandidate{{Content: dto.GeminiChatContent{Role: "model", Parts: []dto.GeminiPart{pcm}}}},
				UsageMetadata: dto.GeminiUsageMetadata{PromptTokenCount: 80, TotalTokenCount: 80, BillingUsage: tc.upstream},
			}
			usage := buildUsageFromGeminiResponse(c, info, &response)
			require.Equal(t, tc.wantOutput, usage.CompletionTokens)
			require.Equal(t, tc.upstream.Source, usage.BillingUsage.Source)
			require.Equal(t, tc.estimated, usage.BillingUsage.Estimated)
			require.False(t, tc.upstream.Estimated)
			settled, ok := usage.BillingUsage.CanonicalUsage()
			require.True(t, ok)
			require.Equal(t, 100, settled.PromptTokens)
			require.Equal(t, tc.wantCache, settled.PromptTokensDetails.CachedTokens)
			require.Equal(t, tc.wantOutput, settled.CompletionTokens)
			require.Equal(t, tc.wantAudio, settled.CompletionTokenDetails.AudioTokens)
			require.Equal(t, 100+tc.wantOutput, settled.TotalTokens)
		})
	}
}
