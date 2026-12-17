package controller

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/require"
)

func TestPublicSolutionPricingPreservesCatalogDescription(t *testing.T) {
	for _, description := range []string{
		"Vidu Q4 Preview 是生数科技新一代旗舰音视频模型的预览版。",
		"VIDU Q4 Preview",
		"生数科技",
		"",
	} {
		item := model.Pricing{
			ModelName:          "viduq4-preview",
			Description:        description,
			BillingUsageSchema: map[string]jsplugin.UsageFieldSchema{"credits": {PricingDisplay: "per_video_second"}},
		}
		hideSolutionProvider(&item)
		require.Equal(t, description, item.Description)
	}
}

func TestPublicSolutionPricingKeepsConfiguredVendorAndHidesPluginBrand(t *testing.T) {
	const expr = `tier("usage", u("credits") * 0.07)`
	vendors := []model.PricingVendor{{ID: 9, Name: "omnirouters", Icon: "omnirouters"}}
	source := model.Pricing{
		ModelName:       "public-video",
		VendorID:        9,
		VendorName:      "omnirouters",
		VendorIcon:      "omnirouters",
		Icon:            "Vidu.Color",
		AvailableVendors: vendors,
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
	require.Equal(t, 9, public.VendorID)
	require.Equal(t, "omnirouters", public.VendorName)
	require.Equal(t, "omnirouters", public.VendorIcon)
	require.Equal(t, vendors, public.AvailableVendors)
	require.Equal(t, vendors, publicPricingVendors(vendors, []model.Pricing{public}))
}
