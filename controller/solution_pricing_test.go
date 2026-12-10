package controller

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/require"
)

func TestPublicSolutionPricingKeepsEffectivePriceAndHidesProvider(t *testing.T) {
	const expr = `tier("usage", u("credits") * 0.07)`
	source := model.Pricing{
		ModelName: "public-video", VendorID: 9, VendorName: "Vidu", Icon: "Vidu.Color",
		BillingUsageSchema:    map[string]jsplugin.UsageFieldSchema{"credits": {PricingDisplay: "per_video_second"}},
		BillingPluginVariants: []model.PricingPluginVariant{{PluginKey: "vidu", PluginName: "Vidu", BillingExpr: expr}},
	}
	public := source
	hideSolutionProvider(&public)
	data, err := common.Marshal(public)
	require.NoError(t, err)
	require.NotContains(t, strings.ToLower(string(data)), "vidu")
	require.Equal(t, expr, public.BillingPluginVariants[0].BillingExpr)
	require.Equal(t, "vidu", source.BillingPluginVariants[0].PluginKey)
	vendors := []model.PricingVendor{{ID: 9, Name: "Vidu"}}
	require.Empty(t, publicPricingVendors(vendors, []model.Pricing{public}))
	require.Equal(t, vendors, publicPricingVendors(vendors, []model.Pricing{{VendorID: 9}}))
}
