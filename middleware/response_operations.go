package middleware

import (
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// All ordinary selection and retry paths share the same filter; a previous
// response narrows candidates without bypassing group and model authorization.
func PrepareResponseOperation(c *gin.Context) {
	if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
		responseRoutingError(c, 415, "invalid_request", "Responses requests require application/json")
		return
	}
	var body struct {
		Model             string
		Store, Background *bool
		Previous          string `json:"previous_response_id"`
	}
	if err := common.UnmarshalBodyReusable(c, &body); err != nil {
		responseRoutingError(c, 400, "invalid_request", "Invalid Responses request")
		return
	}
	var ops []string
	switch c.Request.URL.Path {
	case "/v1/responses/input_tokens":
		ops = append(ops, "input_tokens")
	case "/v1/responses/compact":
		ops = append(ops, "compact")
	default:
		if body.Background != nil && *body.Background {
			if body.Store != nil && !*body.Store {
				responseRoutingError(c, 400, "invalid_request", "Background responses require storage")
				return
			}
			ops = append(ops, "background", "retrieve")
		} else if body.Store != nil && *body.Store {
			ops = append(ops, "retrieve")
		}
	}
	originID := 0
	if body.Previous != "" {
		r, err := model.FindResponseOrigin(body.Previous, c.GetInt("id"), c.GetInt("organization_id"), c.GetInt("token_id"))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				responseRoutingError(c, 404, "not_found", "Previous response not found")
			} else {
				responseRoutingError(c, 503, "lookup_failed", "Cannot look up previous response")
			}
			return
		}
		if !ResponseModelAllowed(c, r.ModelName) {
			responseRoutingError(c, 403, "model_access_denied", "Model access denied")
			return
		}
		originID = r.ChannelID
		c.Set("previous_response_origin", r)
		ops = append(ops, "retrieve")
	}
	var plugins []string
	var channelTypes []int
	if originID == 0 && len(ops) > 0 && c.Request.URL.Path == "/v1/responses" {
		if generation := pluginruntime.DefaultRegistry.Generation(); generation != nil {
			if endpoint, ok := lookupTaskPluginEndpoint(generation, c.Request.Method, c.Request.URL.Path, body.Model); ok {
				for _, candidate := range endpoint.Candidates {
					if candidate.Plugin != nil {
						plugins = append(plugins, candidate.Plugin.Meta.Key)
						channelTypes = append(channelTypes, candidate.Plugin.Meta.ChannelTypes...)
					}
				}
			}
		}
	}
	for _, op := range ops {
		service.GetChannelConstraints(c).AddFilter(dto.ChannelFilter{Kind: dto.FilterResponsesOperation, ResponsesOperation: op, ResponseChannelID: originID, TaskPluginKeys: plugins, TaskPluginChannelTypes: channelTypes})
	}
	c.Next()
}
func responseRoutingError(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"type": "invalid_request_error", "code": code, "message": msg}})
}
func ResponseModelAllowed(c *gin.Context, name string) bool {
	if service.ValidateSubscriptionModelForRouting(c, name) != nil {
		return false
	}
	if !common.GetContextKeyBool(c, constant.ContextKeyTokenModelLimitEnabled) {
		return true
	}
	limit, _ := common.GetContextKeyType[map[string]bool](c, constant.ContextKeyTokenModelLimit)
	return tokenModelLimitAllows(limit, name)
}
