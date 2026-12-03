package common

import (
	"sync/atomic"

	"github.com/QuantumNous/new-api/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const clientModelKey = "relay_client_response_model"

type clientResponseModel struct {
	name, quoted string
	emitted      atomic.Bool
}

// Replace the policy on every attempt, including retries to a different channel.
func (info *RelayInfo) configureClientResponseModel(c *gin.Context) {
	previous := info.clientResponseModel
	info.clientResponseModel = nil
	if info.ChannelSetting.ReturnRequestedModel && info.OriginModelName != "" {
		switch info.RelayFormat {
		case types.RelayFormatOpenAI:
			if info.RelayMode != relayconstant.RelayModeChatCompletions && info.RelayMode != relayconstant.RelayModeCompletions {
				break
			}
			fallthrough
		case types.RelayFormatOpenAIResponses, types.RelayFormatOpenAIResponsesCompaction, types.RelayFormatClaude:
			quoted, err := common.Marshal(info.OriginModelName)
			if err == nil {
				info.clientResponseModel = &clientResponseModel{name: info.OriginModelName, quoted: string(quoted)}
			}
		}
	}
	if previous != nil || info.clientResponseModel != nil {
		c.Set(clientModelKey, info.clientResponseModel)
	}
}

// ClientModelForOutput is for adapters that emit a synthesized, typed model directly.
func (info *RelayInfo) ClientModelForOutput(model string) string {
	if p := info.clientResponseModel; p != nil {
		p.emitted.Store(true)
		return p.name
	}
	return model
}

func (info *RelayInfo) ClientResponseModelName() string {
	if p := info.clientResponseModel; p != nil && p.emitted.Load() {
		return p.name
	}
	return ""
}

// Change only a protocol field in the outgoing payload, preserving unknown JSON fields verbatim.
func ClientModelJSON[T string | []byte](c *gin.Context, data T, path string) T {
	v, _ := c.Get(clientModelKey)
	p, _ := v.(*clientResponseModel)
	if p == nil {
		return data
	}
	var field gjson.Result
	switch raw := any(data).(type) {
	case string:
		field = gjson.Get(raw, path)
	case []byte:
		field = gjson.GetBytes(raw, path)
	}
	if field.Type != gjson.String || field.Index <= 0 {
		return data
	}
	p.emitted.Store(true)
	if field.Str == p.name {
		return data
	}
	start, end := field.Index, field.Index+len(field.Raw)
	switch raw := any(data).(type) {
	case string:
		return any(raw[:start] + p.quoted + raw[end:]).(T)
	case []byte:
		out := make([]byte, 0, len(raw)-len(field.Raw)+len(p.quoted))
		out = append(out, raw[:start]...)
		out = append(out, p.quoted...)
		return any(append(out, raw[end:]...)).(T)
	}
	return data
}
