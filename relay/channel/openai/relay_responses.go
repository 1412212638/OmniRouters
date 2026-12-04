package openai

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func OaiResponsesHandler(c *gin.Context, info *relaycommon.RelayInfo, resp *http.Response) (*dto.Usage, *types.NewAPIError) {
	defer service.CloseResponseBodyGracefully(resp)

	// read response body
	var responsesResponse dto.OpenAIResponsesResponse
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, types.NewOpenAIError(err, types.ErrorCodeReadResponseBodyFailed, http.StatusInternalServerError)
	}
	err = common.Unmarshal(responseBody, &responsesResponse)
	if err != nil {
		return nil, types.NewOpenAIError(err, types.ErrorCodeBadResponseBody, http.StatusInternalServerError)
	}
	if oaiError := responsesResponse.GetOpenAIError(); oaiError != nil && oaiError.Type != "" {
		return nil, types.WithOpenAIError(*oaiError, resp.StatusCode)
	}

	if err := observeStoredResponse(c, info, &responsesResponse); err != nil {
		logger.LogError(c, err.Error())
		return nil, types.NewError(fmt.Errorf("response registration failed"), types.ErrorCodeBadResponse, types.ErrOptionWithSkipRetry())
	}
	info.ObserveResponseModel(responsesResponse.Model)
	info.StreamStatus = relaycommon.NewStreamStatus()
	service.ObserveResponsesOutcome(info, &dto.ResponsesStreamResponse{Response: &responsesResponse})

	// 写入新的 response body
	service.IOCopyBytesGracefully(c, resp, responseBody)

	// compute usage
	usage := dto.Usage{}
	if responsesResponse.Usage != nil {
		usage.PromptTokens = responsesResponse.Usage.InputTokens
		usage.CompletionTokens = responsesResponse.Usage.OutputTokens
		usage.TotalTokens = responsesResponse.Usage.TotalTokens
		if responsesResponse.Usage.OutputTokensDetails != nil {
			usage.CompletionTokenDetails = *responsesResponse.Usage.OutputTokensDetails
		}
		if responsesResponse.Usage.InputTokensDetails != nil {
			usage.PromptTokensDetails = responsesResponse.Usage.InputTokensDetails.Clone()
		}
	}
	// Count actual tool invocations from Output (not tool declarations).
	for _, output := range responsesResponse.Output {
		switch output.Type {
		case dto.BuildInCallWebSearchCall:
			info.CountBillableToolCall(dto.BuildInCallWebSearchCall, "")
		case dto.BuildInCallFileSearchCall:
			info.CountBillableToolCall(dto.BuildInCallFileSearchCall, "")
		case dto.BuildInCallFunctionCall:
			info.CountBillableToolCall(dto.BuildInCallFunctionCall, output.Name)
		}
	}
	info.ApplyVendorToolUsage(responseBody)

	imageCounter := &relaycommon.ImageGenerationCallCounter{}
	if !relaycommon.IsNonBillableResponsesStatus(responsesResponse.Status) {
		for i := range responsesResponse.Output {
			idx := i
			imageCounter.Observe(&responsesResponse.Output[i], &idx)
		}
	}
	imageCounter.Commit(info)

	return &usage, nil
}

func OaiResponsesStreamHandler(c *gin.Context, info *relaycommon.RelayInfo, resp *http.Response) (*dto.Usage, *types.NewAPIError) {
	if resp == nil || resp.Body == nil {
		logger.LogError(c, "invalid response or response body")
		return nil, types.NewError(fmt.Errorf("invalid response"), types.ErrorCodeBadResponse)
	}

	defer service.CloseResponseBodyGracefully(resp)

	var usage = &dto.Usage{}
	var responseTextBuilder strings.Builder
	imageCounter := &relaycommon.ImageGenerationCallCounter{}
	imageCommitted := false
	reportedUsage := false
	var registrationErr error

	helper.StreamScannerWithUsageDrain(c, resp, info, func(data string, sr *helper.StreamResult) {

		// 检查当前数据是否包含 completed 状态和 usage 信息
		var streamResponse dto.ResponsesStreamResponse
		if err := common.UnmarshalJsonStr(data, &streamResponse); err != nil {
			logger.LogError(c, "failed to unmarshal stream response: "+err.Error())
			sr.Error(err)
			return
		}
		if err := observeStoredResponse(c, info, streamResponse.Response); err != nil {
			registrationErr = err
			logger.LogError(c, err.Error())
			sr.Stop(err)
			return
		}
		service.ObserveResponsesOutcome(info, &streamResponse)
		if streamResponse.Response != nil {
			info.ObserveResponseModel(streamResponse.Response.Model)
		}
		// Read billing facts before attempting to deliver this event to the client.
		terminal := false
		switch streamResponse.Type {
		case "response.completed", "response.done", "response.failed", "response.incomplete", "response.cancelled", "response.canceled":
			terminal = true
		}
		if terminal && streamResponse.Response != nil && streamResponse.Response.Usage != nil {
			reported := streamResponse.Response.Usage
			reportedUsage = reportedUsage || dto.HasOpenAIUsageTokens(reported)
			if !reportedUsage {
				// Distinguish explicitly reported zero totals from an empty usage object.
				counts := gjson.GetMany(data, "response.usage.input_tokens", "response.usage.output_tokens")
				reportedUsage = counts[0].Type == gjson.Number && counts[1].Type == gjson.Number
			}
			incoming := &dto.Usage{PromptTokens: reported.InputTokens, CompletionTokens: reported.OutputTokens, TotalTokens: reported.TotalTokens}
			if reported.InputTokensDetails != nil {
				incoming.PromptTokensDetails = reported.InputTokensDetails.Clone()
			}
			if reported.OutputTokensDetails != nil {
				incoming.CompletionTokenDetails = *reported.OutputTokensDetails
			}
			usage = dto.MergeUsageNonZero(usage, incoming)
		}
		switch streamResponse.Type {
		case "response.completed", "response.done":
			if streamResponse.Response != nil {
				info.ApplyVendorToolUsage(common.StringToByteSlice(data))
				if !imageCommitted {
					if relaycommon.IsNonBillableResponsesStatus(streamResponse.Response.Status) {
						imageCounter.Reset()
						imageCounter.Commit(info)
						imageCommitted = true
					} else {
						for i := range streamResponse.Response.Output {
							idx := i
							imageCounter.Observe(&streamResponse.Response.Output[i], &idx)
						}
						imageCounter.Commit(info)
						imageCommitted = true
					}
				}
			} else if !imageCommitted {
				imageCounter.Commit(info)
				imageCommitted = true
			}
		case "response.failed", "response.incomplete", "response.cancelled", "response.canceled":
			if !imageCommitted {
				imageCounter.Reset()
				imageCounter.Commit(info)
				imageCommitted = true
			}
		case "response.output_text.delta":
			// 处理输出文本
			if !sr.DownstreamGone() && c.Request.Context().Err() == nil {
				responseTextBuilder.WriteString(streamResponse.Delta)
			}
		case dto.ResponsesOutputTypeItemDone:
			if streamResponse.Item != nil {
				switch streamResponse.Item.Type {
				case dto.BuildInCallWebSearchCall:
					info.CountBillableToolCall(dto.BuildInCallWebSearchCall, "")
				case dto.BuildInCallFileSearchCall:
					info.CountBillableToolCall(dto.BuildInCallFileSearchCall, "")
				case dto.BuildInCallFunctionCall:
					info.CountBillableToolCall(dto.BuildInCallFunctionCall, streamResponse.Item.Name)
				case dto.ResponsesOutputTypeImageGenerationCall:
					if !imageCommitted {
						imageCounter.Observe(streamResponse.Item, streamResponse.OutputIndex)
					}
				}
			}
		}
		if !sr.DownstreamGone() {
			sr.DrainAfterWriteError(helper.ResponseChunkData(c, streamResponse, data))
		}
		if sr.DownstreamGone() && terminal {
			// Stop the drain without reporting successful delivery to the client.
			sr.Stop(nil)
			return
		}
		if (streamResponse.Type == "response.completed" || streamResponse.Type == "response.done") &&
			streamResponse.Response != nil && info.StreamStatus.ResponseOutcome() == string(relaycommon.ResponseOutcomeCompleted) {
			sr.Done()
		}
	})
	if registrationErr != nil {
		return nil, types.NewError(fmt.Errorf("response registration failed"), types.ErrorCodeBadResponse, types.ErrOptionWithSkipRetry())
	}
	info.StreamStatus.RequireTerminal()

	// Real input-only or output-only usage takes precedence over a partial text estimate.
	if reportedUsage {
		return usage, nil
	}
	if responseTextBuilder.Len() == 0 && info.StreamStatus.EndReason == relaycommon.StreamEndReasonClientGone {
		return nil, nil
	}
	if responseTextBuilder.Len() > 0 {
		usage.CompletionTokens = service.CountTextToken(responseTextBuilder.String(), info.UpstreamModelName)
		if usage.CompletionTokens > 0 {
			usage.PromptTokens = info.GetEstimatePromptTokens()
		}
		common.SetContextKey(c, constant.ContextKeyLocalCountTokens, true)
	}
	usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	return usage, nil
}
