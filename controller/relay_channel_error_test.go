package controller

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relay"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestExhaustedAutoSelectionKeepsLastAttemptError(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	common.SetContextKey(c, constant.ContextKeyUserGroup, "default")
	common.SetContextKey(c, constant.ContextKeyTokenAutoGroups, []string{"default"})
	common.SetContextKey(c, constant.ContextKeyAutoGroupIndex, 1)
	param := &service.RetryParam{Ctx: c, TokenGroup: "auto", ModelName: "test-model"}
	info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{}}

	_, err := getChannel(c, info, param)
	require.NotNil(t, err)
	require.Equal(t, types.ErrorCodeGetChannelFailed, err.GetErrorCode())
	for _, status := range []int{http.StatusBadRequest, http.StatusBadGateway} {
		info.LastError = types.NewOpenAIError(errors.New("upstream rejected request"), types.ErrorCodeBadResponseStatusCode, status)
		_, err = getChannel(c, info, param)
		require.Same(t, info.LastError, err)
	}
}

func TestImageRelayRetryAndAutoDisableForLocalFailures(t *testing.T) {
	previousAutoDisable := common.AutomaticDisableChannelEnabled
	common.AutomaticDisableChannelEnabled = true
	t.Cleanup(func() { common.AutomaticDisableChannelEnabled = previousAutoDisable })

	condition := func(mode string, value any) map[string]any {
		return map[string]any{"operations": []any{map[string]any{
			"path": "size", "mode": "set", "value": "1024x1024",
			"conditions": []any{map[string]any{"path": "quality", "mode": mode, "value": value}},
		}}}
	}
	for _, tc := range []struct {
		name        string
		channel     int
		override    map[string]any
		status      int
		code        types.ErrorCode
		wantRetry   bool
		wantDisable bool
	}{
		{name: "adaptor rejects conversion", channel: constant.ChannelTypeAnthropic, status: http.StatusInternalServerError, code: types.ErrorCodeConvertRequestFailed},
		{name: "request type in numeric rule", channel: constant.ChannelTypeOpenAI, override: condition("gt", 1), status: http.StatusBadRequest, code: types.ErrorCodeInvalidRequest},
		{name: "request type in equality rule", channel: constant.ChannelTypeOpenAI, override: condition("full", 1), status: http.StatusBadRequest, code: types.ErrorCodeInvalidRequest},
		{name: "non-numeric rule with non-numeric request", channel: constant.ChannelTypeOpenAI, override: condition("gte", "1"), status: http.StatusInternalServerError, code: types.ErrorCodeChannelParamOverrideInvalid, wantRetry: true, wantDisable: true},
		{name: "unknown comparison mode", channel: constant.ChannelTypeOpenAI, override: condition("between", 1), status: http.StatusInternalServerError, code: types.ErrorCodeChannelParamOverrideInvalid, wantRetry: true, wantDisable: true},
		{
			name: "rule explicitly allows retry", channel: constant.ChannelTypeOpenAI,
			override: map[string]any{"operations": []any{map[string]any{"mode": "return_error", "value": map[string]any{
				"message": "custom rejection", "code": "custom_rejection", "status_code": 422, "skip_retry": false,
			}}}},
			status: http.StatusUnprocessableEntity, code: "custom_rejection", wantRetry: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", strings.NewReader(`{"model":"gpt-image-2","prompt":"a cat","quality":"high"}`))
			c.Request.Header.Set("Content-Type", "application/json")
			common.SetContextKey(c, constant.ContextKeyChannelType, tc.channel)
			common.SetContextKey(c, constant.ContextKeyOriginalModel, "gpt-image-2")
			common.SetContextKey(c, constant.ContextKeyChannelParamOverride, tc.override)
			request, err := helper.GetAndValidOpenAIImageRequest(c, relayconstant.RelayModeImagesGenerations)
			require.NoError(t, err)
			info := &relaycommon.RelayInfo{Request: request, OriginModelName: request.Model, RelayMode: relayconstant.RelayModeImagesGenerations}

			apiErr := relay.ImageHelper(c, info)

			require.NotNil(t, apiErr)
			require.Equal(t, tc.status, apiErr.StatusCode)
			require.Equal(t, tc.code, apiErr.GetErrorCode())
			require.Equal(t, tc.wantRetry, shouldRetry(c, apiErr, 2))
			require.Equal(t, tc.wantDisable, service.ShouldDisableChannel(apiErr))
			if tc.code == types.ErrorCodeInvalidRequest {
				require.ErrorContains(t, apiErr, "quality")
				require.True(t, types.IsSkipRetryError(apiErr))
			}
		})
	}
}
