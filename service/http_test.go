package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCaptureUpstreamRequestIDFromProviderHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Set(common.RequestIdKey, "gateway-id")

	CaptureUpstreamRequestIDFromHeaders(ctx, http.Header{
		"X-Modelverse-Request-Id": []string{"modelverse-id"},
		"X-Request-Id":            []string{"fallback-id"},
	})

	require.Equal(t, "modelverse-id", ctx.GetString(common.UpstreamRequestIdKey))
	require.False(t, ShouldCopyUpstreamHeader(ctx, "X-Modelverse-Request-Id", []string{"modelverse-id"}))
	require.False(t, ShouldCopyUpstreamHeader(ctx, "X-Trace-Id", []string{"trace-id"}))
	require.True(t, ShouldCopyUpstreamHeader(ctx, "X-RateLimit-Remaining", []string{"1"}))
}

func TestCapturePrivateTraceIDFromJSONRemovesProviderField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Set(common.RequestIdKey, "gateway-id")

	cleaned := capturePrivateTraceIDFromJSON(ctx, []byte(`{"id":"resp_1","u_trace_id":"trace-private","output":[]}`))

	require.Equal(t, "trace-private", ctx.GetString(common.UpstreamRequestIdKey))
	require.JSONEq(t, `{"id":"resp_1","output":[]}`, string(cleaned))
}
