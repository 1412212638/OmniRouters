package service

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	relaycommon "github.com/QuantumNous/new-api/relay/common"

	"github.com/gin-gonic/gin"
)

func CloseResponseBodyGracefully(httpResponse *http.Response) {
	if httpResponse == nil || httpResponse.Body == nil {
		return
	}
	err := httpResponse.Body.Close()
	if err != nil {
		common.SysError("failed to close response body: " + err.Error())
	}
}

// CaptureUpstreamRequestIDFromHeaders records a provider request identifier
// for administrator diagnostics. Providers use several equivalent header
// names, so keep the selection centralized and deterministic.
func CaptureUpstreamRequestIDFromHeaders(c *gin.Context, headers http.Header) {
	if c == nil || headers == nil || c.GetString(common.UpstreamRequestIdKey) != "" {
		return
	}
	for _, key := range []string{
		common.RequestIdKey,
		"X-Upstream-Request-Id",
		"X-Modelverse-Request-Id",
		"X-Trace-Id",
		"X-Request-Id",
	} {
		if value := strings.TrimSpace(headers.Get(key)); value != "" && value != c.GetString(common.RequestIdKey) {
			c.Set(common.UpstreamRequestIdKey, value)
			return
		}
	}
}

func isPrivateUpstreamHeader(key string) bool {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case strings.ToLower(common.VersionHeaderKey),
		strings.ToLower(common.RequestIdKey),
		strings.ToLower(common.UpstreamRequestIdKey),
		"x-modelverse-request-id",
		"x-trace-id",
		"x-request-id":
		return true
	default:
		return false
	}
}

func capturePrivateTraceIDFromJSON(c *gin.Context, data []byte) []byte {
	if c == nil || len(data) == 0 || !bytes.Contains(data, []byte("trace_id")) {
		return data
	}
	var value any
	if err := common.Unmarshal(data, &value); err != nil {
		return data
	}
	var visit func(any) bool
	visit = func(item any) bool {
		changed := false
		switch typed := item.(type) {
		case map[string]any:
			for key, child := range typed {
				normalized := strings.ToLower(strings.TrimSpace(key))
				if normalized == "u_trace_id" || normalized == "trace_id" || normalized == "x_trace_id" {
					if value, ok := child.(string); ok && c.GetString(common.UpstreamRequestIdKey) == "" && value != "" && value != c.GetString(common.RequestIdKey) {
						c.Set(common.UpstreamRequestIdKey, value)
					}
					delete(typed, key)
					changed = true
					continue
				}
				if visit(child) {
					changed = true
				}
			}
		case []any:
			for _, child := range typed {
				if visit(child) {
					changed = true
				}
			}
		}
		return changed
	}
	if !visit(value) {
		return data
	}
	encoded, err := common.Marshal(value)
	if err != nil {
		return data
	}
	return encoded
}

type traceCaptureReadCloser struct {
	reader io.ReadCloser
	ctx    *gin.Context
	data   bytes.Buffer
	done   bool
}

func (r *traceCaptureReadCloser) Read(p []byte) (int, error) {
	readN, err := r.reader.Read(p)
	if readN > 0 && r.data.Len() < 256*1024 {
		remaining := 256*1024 - r.data.Len()
		captureN := readN
		if captureN > remaining {
			captureN = remaining
		}
		_, _ = r.data.Write(p[:captureN])
	}
	if err == io.EOF {
		r.capture()
	}
	return readN, err
}

func (r *traceCaptureReadCloser) Close() error {
	r.capture()
	return r.reader.Close()
}

func (r *traceCaptureReadCloser) capture() {
	if r.done {
		return
	}
	r.done = true
	_ = capturePrivateTraceIDFromJSON(r.ctx, r.data.Bytes())
}

// WrapUpstreamTraceCaptureBody captures provider-private trace IDs from JSON
// responses without buffering binary media responses.
func WrapUpstreamTraceCaptureBody(c *gin.Context, response *http.Response) {
	if response == nil || response.Body == nil {
		return
	}
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	if contentType != "" && !strings.Contains(contentType, "json") &&
		!strings.Contains(contentType, "text/") && !strings.Contains(contentType, "event-stream") {
		return
	}
	response.Body = &traceCaptureReadCloser{reader: response.Body, ctx: c}
}

// ShouldCopyUpstreamHeader reserves gateway identity headers for local middleware.
// Keep the direct upstream request ID for diagnostics. Callers manage body length.
func ShouldCopyUpstreamHeader(c *gin.Context, k string, v []string) bool {
	if len(v) == 0 || strings.EqualFold(k, "Content-Length") {
		return false
	}
	if isPrivateUpstreamHeader(k) {
		if !strings.EqualFold(k, common.VersionHeaderKey) {
			CaptureUpstreamRequestIDFromHeaders(c, http.Header{k: v})
		}
		return false
	}
	return true
}

func IOCopyBytesGracefully(c *gin.Context, src *http.Response, data []byte) {
	if c.Writer == nil {
		return
	}

	if src == nil || src.StatusCode < 400 {
		data = relaycommon.ClientModelJSON(c, data, "model")
	}
	data = capturePrivateTraceIDFromJSON(c, data)
	body := io.NopCloser(bytes.NewBuffer(data))

	// We shouldn't set the header before we parse the response body, because the parse part may fail.
	// And then we will have to send an error response, but in this case, the header has already been set.
	// So the httpClient will be confused by the response.
	// For example, Postman will report error, and we cannot check the response at all.
	if src != nil {
		CaptureUpstreamRequestIDFromHeaders(c, src.Header)
		for k, v := range src.Header {
			if !ShouldCopyUpstreamHeader(c, k, v) {
				continue
			}
			c.Writer.Header().Set(k, v[0])
		}
	}

	// set Content-Length header manually BEFORE calling WriteHeader
	c.Writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))

	// Write header with status code (this sends the headers)
	if src != nil {
		c.Writer.WriteHeader(src.StatusCode)
	} else {
		c.Writer.WriteHeader(http.StatusOK)
	}

	_, err := io.Copy(c.Writer, body)
	if err != nil {
		logger.LogError(c, fmt.Sprintf("failed to copy response body: %s", err.Error()))
	}
	c.Writer.Flush()
}
