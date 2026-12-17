package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAdminPricingSnapshotIncludesBuiltinDefaults(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, db.AutoMigrate(&Option{}))
	previous := DB
	DB = db
	t.Cleanup(func() { DB = previous })

	snapshot, err := GetModelPricingSnapshot([]string{"gpt-6-astra", "viduq4-preview"})
	require.NoError(t, err)
	var modes, expressions map[string]string
	require.NoError(t, common.UnmarshalJsonStr(snapshot.Options["billing_setting.billing_mode"], &modes))
	require.NoError(t, common.UnmarshalJsonStr(snapshot.Options["billing_setting.billing_expr"], &expressions))
	for _, name := range []string{"gpt-6-astra", "viduq4-preview"} {
		expr, ok := billing_setting.GetBuiltinBillingExpr(name)
		require.True(t, ok)
		require.Equal(t, billing_setting.BillingModeTieredExpr, modes[name])
		require.Equal(t, expr, expressions[name])
	}
	require.Equal(t, `tier("usage", u("credits") * 0.05)`, expressions["viduq4-preview"])
	var count int64
	require.NoError(t, db.Model(&Option{}).Count(&count).Error)
	require.Zero(t, count)
}

func registerPricingValidationPlugin(t *testing.T, key, model string, field string) {
	t.Helper()
	source := `
export const meta = {
  apiVersion: 1,
  key: "` + key + `",
  name: "Pricing validation test",
  version: "1.0.0",
  author: {name: "Test"},
  models: ["` + model + `"],
  fetchMode: "per_task",
  usageProfiles: [{models: ["` + model + `"], schema: {` + field + `: {type: "number", unit: "count"}}}]
};
export function buildSubmitRequest() { return {}; }
export function parseSubmitResponse() { return {}; }
export function parseTaskResult() { return {}; }
export function buildQueryRequest() { return {}; }
`
	_, err := jsplugin.DefaultRegistry.Register(source, jsplugin.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, jsplugin.DefaultRegistry.Unregister(key)) })
}

func TestValidateModelPricingKeepsUnchangedSingleProviderPricesAfterProfileNarrowing(t *testing.T) {
	const pluginKey = "pricing-validation-single"
	const modelName = "pricing-validation-single-model"
	registerPricingValidationPlugin(t, pluginKey, modelName, "images")

	const expression = `u("image_count")`
	previousBase := PricingValues{"billing_setting.billing_expr": expression}
	unchangedBase := PricingValues{"billing_setting.billing_expr": expression}
	require.NoError(t, validateModelPricing(modelName, unchangedBase, previousBase))
	require.ErrorContains(t, validateModelPricing(modelName, PricingValues{
		"billing_setting.billing_expr": `u("image_count") * 2`,
	}, previousBase), "not declared")

	previousOverride := PricingValues{
		"billing_setting.billing_expr":          expression,
		billing_setting.PluginBillingExprOption: map[string]any{pluginKey: expression},
	}
	unchangedOverride := PricingValues{
		"billing_setting.billing_expr":          expression,
		billing_setting.PluginBillingExprOption: map[string]any{pluginKey: expression},
	}
	require.NoError(t, validateModelPricing(modelName, unchangedOverride, previousOverride))

	edited := PricingValues{
		"billing_setting.billing_expr":          `u("image_count") * 2`,
		billing_setting.PluginBillingExprOption: map[string]any{pluginKey: `u("image_count") * 2`},
	}
	require.ErrorContains(t, validateModelPricing(modelName, edited, previousOverride), "not declared")
}

func TestValidateModelPricingStillChecksUnchangedSharedProviderPrices(t *testing.T) {
	const modelName = "pricing-validation-shared-model"
	registerPricingValidationPlugin(t, "pricing-validation-alpha", modelName, "images")
	registerPricingValidationPlugin(t, "pricing-validation-beta", modelName, "credits")

	const expression = `u("image_count")`
	values := PricingValues{"billing_setting.billing_expr": expression}
	previous := PricingValues{"billing_setting.billing_expr": expression}
	require.ErrorContains(t, validateModelPricing(modelName, values, previous), "not declared")
}
