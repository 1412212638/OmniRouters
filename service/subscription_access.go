package service

import (
	"errors"
	"fmt"
	"slices"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/gin-gonic/gin"
)

// IsStandaloneToolRequest identifies the independent Search/Fetch endpoints.
// They are per-call wallet charges even when the caller uses a token key.
func IsStandaloneToolRequest(info *relaycommon.RelayInfo) bool {
	return info != nil && isStandaloneToolMode(info.RelayMode)
}

func isStandaloneToolMode(mode int) bool {
	return mode == relayconstant.RelayModeToolsSearch || mode == relayconstant.RelayModeToolsFetch
}

// IsTokenSubscriptionKey identifies an authenticated key bound to a subscription
// plan, including calls to the independent Web Tools endpoints.
func IsTokenSubscriptionKey(info *relaycommon.RelayInfo) bool {
	return info != nil && info.TokenKeyType == "subscription" && (info.SubscriptionBillingMode == "token" || info.SubscriptionBillingMode == "quota")
}

// IsTokenSubscriptionRequest identifies LLM traffic billed by raw input and
// output tokens from a token-based subscription. Standalone Web Tools use the
// same key but are billed separately from the wallet.
func IsTokenSubscriptionRequest(info *relaycommon.RelayInfo) bool {
	return info != nil && info.TokenKeyType == "subscription" && info.SubscriptionBillingMode == "token" && !IsStandaloneToolRequest(info)
}

// ValidateSubscriptionModelForRouting checks the resolved model before channel
// availability is exposed. Controllers still validate the request protocol.
func ValidateSubscriptionModelForRouting(c *gin.Context, modelName string) error {
	if common.GetContextKeyString(c, constant.ContextKeyTokenKeyType) != model.TokenKeyTypeSubscription ||
		common.GetContextKeyString(c, constant.ContextKeySubscriptionBillingMode) != model.SubscriptionBillingModeToken {
		return nil
	}
	allowed, _ := common.GetContextKeyType[[]string](c, constant.ContextKeySubscriptionAllowedModels)
	return validateTokenSubscriptionModel(modelName, allowed, relayconstant.Path2RelayMode(c.Request.URL.Path))
}

func validateTokenSubscriptionModel(modelName string, allowed []string, relayMode int) error {
	if isStandaloneToolMode(relayMode) || slices.Contains(allowed, modelName) {
		return nil
	}
	return fmt.Errorf("model %s is not included in this subscription", modelName)
}

// ValidateSubscriptionRequest applies the restrictions carried by a
// subscription key after the request model and relay mode are known.
func ValidateSubscriptionRequest(info *relaycommon.RelayInfo) error {
	if info == nil || info.TokenKeyType != "subscription" {
		return nil
	}
	if info.SubscriptionBillingMode != "token" && info.SubscriptionBillingMode != "quota" {
		return errors.New("subscription key is bound to an unsupported plan")
	}
	switch info.RelayMode {
	case relayconstant.RelayModeChatCompletions,
		relayconstant.RelayModeCompletions,
		relayconstant.RelayModeResponses,
		relayconstant.RelayModeResponsesCompact,
		relayconstant.RelayModeToolsSearch,
		relayconstant.RelayModeToolsFetch:
		// Supported model request protocols and standalone web tools are allowed.
	default:
		return fmt.Errorf("subscription key does not support this request type")
	}
	if info.SubscriptionBillingMode == "quota" {
		return nil
	}
	return validateTokenSubscriptionModel(info.OriginModelName, info.SubscriptionAllowedModels, info.RelayMode)
}
