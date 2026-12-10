package jsplugin

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestDecodeUsageSchemaAcceptsFieldSpecificMaximum(t *testing.T) {
	schema, err := decodeUsageSchema(map[string]any{
		"characters": map[string]any{
			"type": "number",
			"unit": "count",
			"max": 10000.0,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, schema["characters"].Max)
	require.Equal(t, 10000.0, *schema["characters"].Max)
}

func TestDecodeUsageSchemaRejectsUnsafeFieldSpecificMaximum(t *testing.T) {
	_, err := decodeUsageSchema(map[string]any{
		"characters": map[string]any{
			"type": "number",
			"unit": "count",
			"max": float64(common.MaxQuota) + 1,
		},
	})
	require.ErrorContains(t, err, "max must be greater than 0")
}

func TestDecodeUsageSchemaPricingOptionsByResolution(t *testing.T) {
	options := map[string]any{"540p": []any{"false"}}
	fields := map[string]any{
		"resolution": map[string]any{"enum": []any{"540p", "720p"}},
		"lip_sync": map[string]any{"type": "boolean", "pricingOptionsByResolution": options},
	}
	schema, err := decodeUsageSchema(fields)
	require.NoError(t, err)
	cloned := CloneUsageSchema(schema)
	cloned["lip_sync"].PricingOptionsByResolution["540p"][0] = "true"
	require.Equal(t, []string{"false"}, schema["lip_sync"].PricingOptionsByResolution["540p"])
	options["540p"] = []any{"on"}
	_, err = decodeUsageSchema(fields)
	require.ErrorContains(t, err, "unknown pricing option")
	delete(options, "540p")
	options["4k"] = []any{"true"}
	_, err = decodeUsageSchema(fields)
	require.ErrorContains(t, err, "unknown pricing resolution")
}
