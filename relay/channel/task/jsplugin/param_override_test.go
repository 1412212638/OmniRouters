package jsplugin

import (
	"testing"

	pluginruntime "github.com/QuantumNous/new-api/pkg/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestTaskOverrideUsesSelectedChannelAndFinalModel(t *testing.T) {
	adaptor := New(&pluginruntime.LoadedPlugin{})
	body := map[string]any{"model": "video-v2", "duration": float64(-1)}
	info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		UpstreamModelName: "video-v2",
		ParamOverride: map[string]any{"operations": []any{map[string]any{
			"mode": "set", "path": "options.watermark", "value": false,
			"conditions": map[string]any{"model": "video-v2"},
		}}},
	}}
	got, err := adaptor.overrideSubmitBody(body, info)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"watermark": false}, got["options"])
	require.Equal(t, float64(-1), got["duration"])
	require.NotContains(t, body, "options")

	body["model"] = "another-version"
	got, err = adaptor.overrideSubmitBody(body, info)
	require.NoError(t, err)
	require.Equal(t, body, got)
}

func TestTaskOverrideRejectsChangesToValidatedFields(t *testing.T) {
	adaptor := New(&pluginruntime.LoadedPlugin{Meta: pluginruntime.Meta{
		UsageSchema: map[string]pluginruntime.UsageFieldSchema{"resolution": {Enum: []string{"720p", "1080p"}}},
	}})
	body := map[string]any{
		"model": "video", "resolution": "720p",
		"inputs": []any{map[string]any{"duration": float64(5)}},
	}
	for key, value := range map[string]any{
		"model": "other", "resolution": "1080p", "inputs": []any{},
		"parameters":   map[string]any{"n": 1000000},
		"callback_url": "https://example.com/hook",
	} {
		info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
			ParamOverride: map[string]any{key: value},
		}}
		_, err := adaptor.overrideSubmitBody(body, info)
		require.ErrorContains(t, err, "task parameter override", key)
	}
}
