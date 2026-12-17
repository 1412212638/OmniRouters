package model

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/billexport"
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

type PurchaseTerms struct {
	Enabled  bool           `json:"enabled"`
	Rate     float64        `json:"rate"`
	Discount *float64       `json:"discount"`
	Rules    []PurchaseRule `json:"rules"`
}

type PurchaseVersion struct {
	PurchaseTerms
	EffectiveAt int64 `json:"effective_at"`
	// Stable ordinal in the append-only history, including superseded prices.
	ordinal int64
}

// The original terms cover usage before the first dated change. Changes are
// appended in save order so a correction can supersede an earlier entry.
type ChannelCostConfig struct {
	PurchaseTerms
	History     []PurchaseVersion `json:"history,omitempty"`
	Revision    int64             `json:"revision,omitempty"`
	EffectiveAt int64             `json:"effective_at,omitempty"`
}

func validPurchasePrice(value *float64) bool {
	return value != nil && *value >= 0 && *value <= 1000000 && !math.IsNaN(*value)
}

func (c *Channel) PurchaseConfig() (ChannelCostConfig, error) {
	var config ChannelCostConfig
	if c.CostConfig == nil || *c.CostConfig == "" {
		return config, nil
	}
	if len(*c.CostConfig) > 65535 || common.UnmarshalJsonStr(*c.CostConfig, &config) != nil {
		return config, errors.New("invalid channel cost configuration")
	}
	for _, version := range config.History {
		if !validEffectiveTime(version.EffectiveAt) {
			return config, errors.New("invalid purchase history date")
		}
		if err := version.validate(); err != nil {
			return config, err
		}
	}
	if config.EffectiveAt != 0 && !validEffectiveTime(config.EffectiveAt) {
		return config, errors.New("invalid purchase effective date")
	}
	return config, config.validate()
}

func validEffectiveTime(at int64) bool {
	return at >= 946656000 && at < 253402272000
}

func (config PurchaseTerms) validate() error {
	if config.Rules == nil || config.Rate <= 0 || config.Rate > 10000 || !validPurchasePrice(config.Discount) {
		return errors.New("invalid procurement rate, discount or rules")
	}
	seen := map[string]bool{}
	for _, rule := range config.Rules {
		if strings.TrimSpace(rule.Model) != rule.Model || rule.Model == "" || seen[rule.Model] || !validPurchasePrice(rule.Price) {
			return errors.New("invalid or duplicate model cost rule")
		}
		seen[rule.Model] = true
		switch rule.Unit {
		case "ratio", "request", "credits", "second":
		case "tokens":
			if !validPurchasePrice(rule.Output) || !validPurchasePrice(rule.Read) || !validPurchasePrice(rule.Write) {
				return errors.New("missing or invalid token purchase price")
			}
		default:
			return errors.New("unsupported purchase unit")
		}
	}
	return nil
}

func (config ChannelCostConfig) versionAt(at int64) PurchaseVersion {
	result := PurchaseVersion{PurchaseTerms: config.PurchaseTerms, ordinal: 1}
	for i, version := range config.History {
		if version.EffectiveAt <= at && version.EffectiveAt >= result.EffectiveAt {
			result = version
			result.ordinal = int64(i) + 2
		}
	}
	return result
}

// Apply only the submitted terms. History is always taken from storage.
func (c *Channel) preparePurchaseUpdate(original *Channel, now int64) error {
	if c.CostConfig == nil {
		return nil
	}
	current, err := original.PurchaseConfig()
	if err != nil {
		return err
	}
	next, err := c.PurchaseConfig()
	if err != nil {
		return err
	}
	if next.Revision != current.Revision {
		return errors.New("purchase prices changed, reload the channel")
	}
	if len(next.History) != 0 {
		if reflect.DeepEqual(current, next) {
			c.CostConfig = nil
			return nil
		}
		return errors.New("submit only the purchase terms and effective date")
	}
	at := next.EffectiveAt
	if at == 0 {
		at = now
	} else if at < now && at != current.versionAt(at).EffectiveAt {
		local := time.Unix(at, 0).In(billexport.Timezone)
		if local.Hour() != 0 || local.Minute() != 0 || local.Second() != 0 {
			return errors.New("backdated purchase prices must start at midnight UTC+8")
		}
	}
	if current.Discount == nil {
		one := 1.0
		current.PurchaseTerms = PurchaseTerms{Rate: 1, Discount: &one, Rules: []PurchaseRule{}}
	}
	if reflect.DeepEqual(current.versionAt(at).PurchaseTerms, next.PurchaseTerms) && next.EffectiveAt == 0 {
		c.CostConfig = nil
		return nil
	}
	if !current.Enabled && len(current.History) == 0 && next.EffectiveAt == 0 {
		// First-time setup also prices retained usage without a snapshot.
		current.PurchaseTerms = next.PurchaseTerms
	} else {
		current.History = append(current.History, PurchaseVersion{PurchaseTerms: next.PurchaseTerms, EffectiveAt: at})
	}
	current.Revision++
	raw, err := common.Marshal(current)
	if err != nil || len(raw) > 65535 {
		return errors.New("purchase history exceeds channel storage limit")
	}
	value := string(raw)
	c.CostConfig = &value
	return nil
}

type PurchaseSnapshot struct {
	SelectedAt  int64        `json:"selected_at,omitempty"`
	EffectiveAt int64        `json:"effective_at,omitempty"`
	Version     int64        `json:"version,omitempty"`
	Rule        PurchaseRule `json:"rule"`
	Rate        float64      `json:"rate"`
	PerUnit     float64      `json:"per_unit"`
}

func (config ChannelCostConfig) resolve(name string) *PurchaseSnapshot {
	return config.versionAt(common.GetTimestamp()).snapshot(name)
}

func (config PurchaseVersion) snapshot(name string) *PurchaseSnapshot {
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
	return &PurchaseSnapshot{Rule: rule, Rate: config.Rate, PerUnit: common.QuotaPerUnit, EffectiveAt: config.EffectiveAt, Version: config.ordinal}
}

const purchaseKey = "channel_purchase_snapshot"
const unpricedPeriodKey = "channel_unpriced_period"

func (c *Channel) BindPurchase(ctx *gin.Context, name string) {
	cfg, err := c.PurchaseConfig()
	var snapshot *PurchaseSnapshot
	var unpricedAt int64
	if err == nil {
		now := common.GetTimestamp()
		version := cfg.versionAt(now)
		snapshot = version.snapshot(name)
		if snapshot != nil {
			snapshot.SelectedAt = now
		} else if len(cfg.History) > 0 {
			unpricedAt = purchasePeriodStart(now, version.EffectiveAt)
		}
	}
	// Always replace the previous attempt, including when this channel is unpriced.
	ctx.Set(purchaseKey, snapshot)
	ctx.Set(unpricedPeriodKey, unpricedAt)
}

func purchasePeriodStart(at, effective int64) int64 {
	local := time.Unix(at, 0).In(billexport.Timezone)
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, billexport.Timezone)
	return max(midnight.Unix(), effective)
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
		quantity, ok := purchaseQuantity(s.Rule.Unit, facts)
		return price.Mul(quantity), ok
	}
	return decimal.Zero, false
}

func purchaseQuantity(unit string, facts map[string]any) (decimal.Decimal, bool) {
	if pending, _ := facts["reconciliation_pending"].(bool); pending {
		return decimal.Zero, false
	}
	keys := []string{"credits"}
	if actual, ok := facts["credits_actual"].(bool); unit == "credits" && ok && !actual {
		return decimal.Zero, false
	}
	if unit == "second" {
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
		if n < 0 || n > common.MaxQuota || math.IsNaN(n) || (unit == "second" && n > relaycommon.MaxTaskDurationSeconds) {
			return decimal.Zero, false
		}
		return decimal.NewFromFloat(n), true
	}
	return decimal.Zero, false
}
