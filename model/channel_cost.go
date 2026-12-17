package model

import (
	"errors"
	"math"
	"strings"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// Prices are in settlement currency. Only ratio rules use the procurement
// exchange rate. A nil price is distinct from an explicitly free unit.
type PurchaseRule struct {
	Model  string   `json:"model,omitempty"`
	Unit   string   `json:"unit"`
	Price  *float64 `json:"price,omitempty"`
	Output *float64 `json:"output,omitempty"`
	Read   *float64 `json:"read,omitempty"`
	Write  *float64 `json:"write,omitempty"`
}

type ChannelCostConfig struct {
	Enabled  bool           `json:"enabled"`
	Rate     float64        `json:"rate"`
	Discount *float64       `json:"discount"`
	Rules    []PurchaseRule `json:"rules"`
}

func validPurchasePrice(value *float64) bool {
	return value != nil && *value >= 0 && *value <= 1000000 && !math.IsNaN(*value)
}

func (c *Channel) PurchaseConfig() (ChannelCostConfig, error) {
	var config ChannelCostConfig
	if c.CostConfig == nil || *c.CostConfig == "" {
		return config, nil
	}
	if len(*c.CostConfig) > 65535 || common.UnmarshalJsonStr(*c.CostConfig, &config) != nil || config.Rules == nil {
		return config, errors.New("invalid channel cost configuration")
	}
	if config.Rate <= 0 || config.Rate > 10000 || !validPurchasePrice(config.Discount) {
		return config, errors.New("invalid procurement rate or discount")
	}
	seen := map[string]bool{}
	for _, rule := range config.Rules {
		if strings.TrimSpace(rule.Model) != rule.Model || rule.Model == "" || seen[rule.Model] || !validPurchasePrice(rule.Price) {
			return config, errors.New("invalid or duplicate model cost rule")
		}
		seen[rule.Model] = true
		switch rule.Unit {
		case "ratio", "request", "credits", "second":
		case "tokens":
			if !validPurchasePrice(rule.Output) || !validPurchasePrice(rule.Read) || !validPurchasePrice(rule.Write) {
				return config, errors.New("missing or invalid token purchase price")
			}
		default:
			return config, errors.New("unsupported purchase unit")
		}
	}
	return config, nil
}

type PurchaseSnapshot struct {
	Rule    PurchaseRule `json:"rule"`
	Rate    float64      `json:"rate"`
	PerUnit float64      `json:"per_unit"`
}

func (config ChannelCostConfig) resolve(name string) *PurchaseSnapshot {
	if !config.Enabled {
		return nil
	}
	rule := PurchaseRule{Unit: "ratio", Price: config.Discount}
	for _, r := range config.Rules {
		if r.Model == name {
			rule = r
			break
		}
	}
	return &PurchaseSnapshot{Rule: rule, Rate: config.Rate, PerUnit: common.QuotaPerUnit}
}

const purchaseKey = "channel_purchase_snapshot"

func (c *Channel) BindPurchase(ctx *gin.Context, name string) {
	cfg, err := c.PurchaseConfig()
	var snapshot *PurchaseSnapshot
	if err == nil {
		snapshot = cfg.resolve(name)
	}
	// Always replace the previous attempt, including when this channel is unpriced.
	ctx.Set(purchaseKey, snapshot)
}

func SelectedPurchase(ctx *gin.Context) *PurchaseSnapshot {
	if ctx == nil {
		return nil
	}
	value, _ := ctx.Get(purchaseKey)
	snap, _ := value.(*PurchaseSnapshot)
	return snap
}

// Cost facts live exclusively in admin_info or the private task snapshot.
// The customer's quota and the supplier's invoice are independent.
type PurchaseFacts struct {
	Snapshot    *PurchaseSnapshot `json:"snapshot,omitempty"`
	BaseQuota   *float64          `json:"base_quota,omitempty"`
	Pending     bool              `json:"pending,omitempty"`
	RevenueOnly bool              `json:"revenue_only,omitempty"`
	Unknown     bool              `json:"unknown,omitempty"`
}

func (o *LogOther) SetPurchase(p PurchaseFacts) {
	o.SetAdmin("purchase", p)
}

func (p PurchaseFacts) amount(usage ChannelUsageTotals, facts map[string]any) (decimal.Decimal, bool) {
	s := p.Snapshot
	if p.Unknown || s == nil || !validPurchasePrice(s.Rule.Price) {
		return decimal.Zero, false
	}
	price := decimal.NewFromFloat(*s.Rule.Price)
	switch s.Rule.Unit {
	case "ratio":
		if p.BaseQuota == nil || *p.BaseQuota < 0 || *p.BaseQuota > common.MaxQuota || s.PerUnit <= 0 || s.Rate <= 0 || s.Rate > 10000 {
			return decimal.Zero, false
		}
		return decimal.NewFromFloat(*p.BaseQuota).Mul(decimal.NewFromFloat(s.Rate)).Mul(price).Div(decimal.NewFromFloat(s.PerUnit)), true
	case "request":
		return price, true
	case "tokens":
		r := s.Rule
		if usage.TokenEvents == 0 || !validPurchasePrice(r.Output) || !validPurchasePrice(r.Read) || !validPurchasePrice(r.Write) {
			return decimal.Zero, false
		}
		input := max(0, usage.InputTokens-usage.CacheRead-usage.CacheWrite)
		total := price.Mul(decimal.NewFromInt(input))
		for _, part := range []struct {
			count int64
			price float64
		}{
			{usage.OutputTokens, *r.Output}, {usage.CacheRead, *r.Read}, {usage.CacheWrite, *r.Write},
		} {
			total = total.Add(decimal.NewFromInt(part.count).Mul(decimal.NewFromFloat(part.price)))
		}
		return total.Shift(-6), true
	case "credits", "second":
		if pending, _ := facts["reconciliation_pending"].(bool); pending {
			return decimal.Zero, false
		}
		keys := []string{"credits"}
		if actual, ok := facts["credits_actual"].(bool); s.Rule.Unit == "credits" && ok && !actual {
			return decimal.Zero, false
		}
		if s.Rule.Unit == "second" {
			keys = []string{"billable_seconds", "duration", "seconds", "audio_seconds", "video_duration"}
		}
		for _, key := range keys {
			raw, ok := facts[key]
			if !ok {
				continue
			}
			var n float64
			switch v := raw.(type) {
			case int:
				n = float64(v)
			case int64:
				n = float64(v)
			case float64:
				n = v
			default:
				return decimal.Zero, false
			}
			if n < 0 || n > common.MaxQuota || math.IsNaN(n) || (s.Rule.Unit == "second" && n > relaycommon.MaxTaskDurationSeconds) {
				return decimal.Zero, false
			}
			return price.Mul(decimal.NewFromFloat(n)), true
		}
	}
	return decimal.Zero, false
}
