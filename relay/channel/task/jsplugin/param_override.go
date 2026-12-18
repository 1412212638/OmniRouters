package jsplugin

import (
	"cmp"
	"fmt"
	"reflect"

	"github.com/QuantumNous/new-api/common"
	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func (a *TaskAdaptor) overrideSubmitBody(body map[string]any, info *relaycommon.RelayInfo) (map[string]any, error) {
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	data, err = relaycommon.ApplyParamOverrideWithRelayInfo(data, info)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := common.Unmarshal(data, &result); err != nil || result == nil {
		return nil, fmt.Errorf("task parameter override must produce a JSON object")
	}
	schema, _ := a.plugin.Meta.UsageForModel(cmp.Or(info.UpstreamModelName, info.OriginModelName))
	// Check both directions to catch additions and removals, including when
	// an operation replaces an entire object or array.
	if err := checkTaskFields(body, result, schema); err != nil {
		return nil, err
	}
	if err := checkTaskFields(result, body, schema); err != nil {
		return nil, err
	}
	return result, nil
}

// The plugin derives routing, callback and billing facts from the validated
// request. A wire-only override must preserve these fields.
func checkTaskFields(source, target any, schema map[string]pluginruntime.UsageFieldSchema) error {
	switch src := source.(type) {
	case map[string]any:
		dst, _ := target.(map[string]any)
		for key, value := range src {
			other, exists := dst[key]
			if exists && reflect.DeepEqual(value, other) {
				continue
			}
			_, declared := schema[key]
			_, canonical := canonicalUsageLimit(key)
			if declared || canonical || key == "model" || key == "callback_url" || key == "__fileRef" {
				return fmt.Errorf("task parameter override cannot change %q", key)
			}
			if err := checkTaskFields(value, other, schema); err != nil {
				return err
			}
		}
	case []any:
		dst, _ := target.([]any)
		for i, value := range src {
			var other any
			if i < len(dst) {
				other = dst[i]
			}
			if err := checkTaskFields(value, other, schema); err != nil {
				return err
			}
		}
	}
	return nil
}
