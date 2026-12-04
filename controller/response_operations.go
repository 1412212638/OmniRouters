package controller

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/openai"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/sjson"
	"gorm.io/gorm"
)

func operationError(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"error": gin.H{"type": "invalid_request_error", "code": code, "message": msg}})
}
func StoredResponseOperation(c *gin.Context) {
	id := c.Param("response_id")
	if !model.ValidResponseID(id) {
		writeTaskPluginResponseNotFound(c, id, "invalid")
		return
	}
	op := "retrieve"
	suffix := "/" + id
	switch {
	case c.Request.Method == http.MethodDelete:
		op = "delete"
	case strings.HasSuffix(c.FullPath(), "/cancel"):
		op = "cancel"
		suffix += "/cancel"
	case strings.HasSuffix(c.FullPath(), "/input_items"):
		op = "input_items"
		suffix += "/input_items"
	case c.Query("stream") != "" && c.Query("stream") != "false" && c.Query("stream") != "0":
		op = "resume"
	}
	row, err := model.FindResponseOrigin(id, c.GetInt("id"), c.GetInt("organization_id"), c.GetInt("token_id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if op == "retrieve" {
			RetrieveTaskPluginResponse(c)
		} else {
			writeTaskPluginResponseNotFound(c, id, "missing")
		}
		return
	}
	if err != nil {
		operationError(c, 503, "lookup_failed", "Response lookup unavailable")
		return
	}
	if op == "delete" && (row.BillingState == "pending" || row.BillingState == "settling") {
		operationError(c, 409, "response_in_progress", "Response settlement is pending. Retry deletion later.")
		return
	}
	if !middleware.ResponseModelAllowed(c, row.ModelName) {
		operationError(c, 403, "model_access_denied", "Model access denied")
		return
	}
	if selected := c.GetString("specific_channel_id"); selected != "" && selected != strconv.Itoa(row.ChannelID) {
		writeTaskPluginResponseNotFound(c, id, "scope")
		return
	}
	if pin, ok, _ := service.GetChannelConstraints(c).ResolvedPin(); ok && pin.ChannelId != row.ChannelID {
		writeTaskPluginResponseNotFound(c, id, "scope")
		return
	}
	ch, err := model.GetChannelById(row.ChannelID, true)
	if err != nil {
		operationError(c, 503, "origin_unavailable", "Original provider unavailable")
		return
	}
	if !ch.SupportsResponseOperation(op) {
		operationError(c, 400, "unsupported_operation", "Original provider does not support this operation")
		return
	}
	c.Set("previous_response_origin", row)
	if apiErr := middleware.SetupContextForSelectedChannel(c, ch, row.ModelName); apiErr != nil {
		operationError(c, 503, "origin_unavailable", "Original credential unavailable")
		return
	}
	info := relaycommon.GenRelayInfoResponses(c, &dto.OpenAIResponsesRequest{Model: row.ModelName})
	info.RequestURLPath = "/v1/responses"
	info.InitChannelMeta(c)
	info.ApiVersion = row.APIVersion
	forwardResponseOperation(c, info, suffix, nil)
}
func CountResponseInputTokens(c *gin.Context) {
	var req dto.OpenAIResponsesRequest
	if err := common.UnmarshalBodyReusable(c, &req); err != nil || req.Model == "" {
		operationError(c, 400, "invalid_request", "A model is required")
		return
	}
	info := relaycommon.GenRelayInfoResponses(c, &req)
	info.RequestURLPath = "/v1/responses"
	info.InitChannelMeta(c)
	if err := helper.ModelMappedHelper(c, info, &req); err != nil {
		operationError(c, 400, "invalid_model", "Invalid model mapping")
		return
	}
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		operationError(c, 400, "invalid_request", "Invalid body")
		return
	}
	raw, err := storage.Bytes()
	if err == nil {
		raw, err = sjson.SetBytes(raw, "model", info.UpstreamModelName)
	}
	if err != nil {
		operationError(c, 400, "invalid_request", "Invalid body")
		return
	}
	forwardResponseOperation(c, info, "/input_tokens", bytes.NewReader(raw))
}
func forwardResponseOperation(c *gin.Context, info *relaycommon.RelayInfo, suffix string, body io.Reader) {
	resp, err := openai.DoResponseOperation(c.Request.Context(), c, info, c.Request.Method, suffix, c.Request.URL.Query(), body)
	if err != nil {
		operationError(c, 502, "upstream_error", "Response provider unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		operationError(c, 502, "upstream_error", "Unexpected provider redirect")
		return
	}
	if resp.StatusCode >= 400 {
		apiErr := service.RelayErrorHandler(c.Request.Context(), resp, false)
		c.JSON(apiErr.StatusCode, gin.H{"error": apiErr.ToOpenAIError()})
		return
	}
	ct := resp.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "text/event-stream") {
		helper.SetEventStreamHeaders(c)
		scanner := helper.NewStreamScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if data, ok := strings.CutPrefix(line, "data:"); ok {
				line = "data:" + relaycommon.ClientModelJSON(c, data, "response.model")
			}
			if _, err := io.WriteString(c.Writer, line+"\n"); err != nil {
				return
			}
			if line == "" && helper.FlushWriter(c) != nil {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			logger.LogError(c, "responses resume stream interrupted: "+err.Error())
		}
		return
	}
	if resp.StatusCode == 204 {
		c.Status(204)
		return
	}
	if ct == "" {
		ct = "application/json"
	}
	if !info.ChannelSetting.ReturnRequestedModel {
		c.DataFromReader(resp.StatusCode, resp.ContentLength, ct, resp.Body, nil)
		return
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		operationError(c, 502, "upstream_error", "Incomplete response from provider")
		return
	}
	c.Data(resp.StatusCode, ct, relaycommon.ClientModelJSON(c, raw, "model"))
}
