package billexport

import (
	"cmp"
	"slices"

	"github.com/shopspring/decimal"
)

// Overview exposes the same decimal amounts used in the downloaded statement.
// Each total has one unit and independent amount columns for cash and wallet activity.
type Overview struct {
	StartMonth     string          `json:"start_month"`
	EndMonth       string          `json:"end_month"`
	AsOf           int64           `json:"as_of"`
	DisplayUnit    string          `json:"display_unit"`
	CurrencySymbol string          `json:"currency_symbol"`
	ExchangeRate   string          `json:"exchange_rate"`
	Totals         []OverviewTotal `json:"totals"`
	Orders         []OverviewOrder `json:"orders"`
	Models         []OverviewUsage `json:"models"`
	Days           []OverviewUsage `json:"days"`
}

type OverviewTotal struct {
	Unit                string          `json:"unit"`
	Payments            decimal.Decimal `json:"payments"`
	PaymentRefunds      decimal.Decimal `json:"payment_refunds"`
	Funding             decimal.Decimal `json:"funding"`
	Adjustments         decimal.Decimal `json:"adjustments"`
	WalletPurchases     decimal.Decimal `json:"wallet_purchases"`
	Charges             decimal.Decimal `json:"charges"`
	Refunds             decimal.Decimal `json:"refunds"`
	NetUsage            decimal.Decimal `json:"net_usage"`
	Requests            int             `json:"requests"`
	UnconfirmedUsage    int             `json:"unconfirmed_usage"`
	UnverifiedPayments  int             `json:"unverified_payments"`
	UnverifiedPurchases int             `json:"unverified_purchases"`
}

// An entry with an unknown amount remains distinguishable from an evidenced zero.
type LedgerAmount struct {
	Unit     string           `json:"unit"`
	Amount   *decimal.Decimal `json:"amount"`
	PostedAt int64            `json:"posted_at"`
}

type OverviewOrder struct {
	Reference      string        `json:"reference"`
	PostedAt       int64         `json:"posted_at"`
	UserID         int           `json:"user_id"`
	Kind           string        `json:"kind"`
	Source         string        `json:"source"`
	Paid           *LedgerAmount `json:"paid,omitempty"`
	PaymentRefund  *LedgerAmount `json:"payment_refund,omitempty"`
	Funding        *LedgerAmount `json:"funding,omitempty"`
	Adjustment     *LedgerAmount `json:"adjustment,omitempty"`
	WalletPurchase *LedgerAmount `json:"wallet_purchase,omitempty"`
}

type OverviewUsage struct {
	Model            string          `json:"model"`
	Day              string          `json:"day"`
	Unit             string          `json:"unit"`
	Charges          decimal.Decimal `json:"charges"`
	Refunds          decimal.Decimal `json:"refunds"`
	NetUsage         decimal.Decimal `json:"net_usage"`
	Requests         int             `json:"requests"`
	UnconfirmedUsage int             `json:"unconfirmed_usage"`
}

type unitTotal struct {
	totals
	paid, gift, other decimal.Decimal
}

func (statement Statement) totalsByUnit() (map[string]*unitTotal, []string) {
	unitTotals := make(map[string]*unitTotal)
	for _, event := range statement.Events {
		total := unitTotals[event.Unit]
		if total == nil {
			total = &unitTotal{}
			unitTotals[event.Unit] = total
		}
		total.add(event)
		if event.Kind == Funding {
			switch event.Source {
			case "wallet_paid", "organization_topup":
				total.paid = total.paid.Add(event.Amount)
			case "wallet_gift":
				total.gift = total.gift.Add(event.Amount)
			default:
				total.other = total.other.Add(event.Amount)
			}
		}
	}

	units := make([]string, 0, len(unitTotals))
	for unit := range unitTotals {
		units = append(units, unit)
	}
	slices.Sort(units)
	if index := slices.Index(units, statement.quotaUnit()); index > 0 {
		unit := units[index]
		copy(units[1:index+1], units[:index])
		units[0] = unit
	}
	return unitTotals, units
}

func (statement Statement) Overview() Overview {
	overview := Overview{
		StartMonth: statement.StartMonth, EndMonth: statement.EndMonth, AsOf: statement.AsOf.Unix(),
		DisplayUnit: statement.quotaUnit(), CurrencySymbol: statement.CurrencySymbol, ExchangeRate: statement.ExchangeRate,
		Totals: []OverviewTotal{}, Orders: statement.ledger(),
		Models: []OverviewUsage{}, Days: []OverviewUsage{},
	}
	byUnit, units := statement.totalsByUnit()
	for _, unit := range units {
		total := byUnit[unit]
		overview.Totals = append(overview.Totals, OverviewTotal{
			Unit: unit, Payments: total.payments, PaymentRefunds: total.paymentRefunds,
			Funding: total.funding, Adjustments: total.adjustments, WalletPurchases: total.walletPurchases,
			Charges: total.charges, Refunds: total.refunds, NetUsage: total.net(), Requests: total.requests,
			UnconfirmedUsage: total.unconfirmedUsage, UnverifiedPayments: total.unverifiedPayments, UnverifiedPurchases: total.unverifiedPurchases,
		})
	}
	type dimension struct{ value, unit string }
	byModel, byDay := make(map[dimension]*totals), make(map[dimension]*totals)
	add := func(groups map[dimension]*totals, value string, event Event) {
		key := dimension{value, event.Unit}
		if groups[key] == nil {
			groups[key] = &totals{}
		}
		groups[key].add(event)
	}
	for _, event := range statement.Events {
		if eventCategory(event.Kind) != usageCategory {
			continue
		}
		add(byModel, event.Model, event)
		add(byDay, postedDate(event.PostedAt), event)
	}
	usage := func(unit string, total *totals) OverviewUsage {
		return OverviewUsage{
			Unit: unit, Charges: total.charges, Refunds: total.refunds, NetUsage: total.net(),
			Requests: total.requests, UnconfirmedUsage: total.unconfirmedUsage,
		}
	}
	for key, total := range byModel {
		row := usage(key.unit, total)
		row.Model = key.value
		overview.Models = append(overview.Models, row)
	}
	for key, total := range byDay {
		row := usage(key.unit, total)
		row.Day = key.value
		overview.Days = append(overview.Days, row)
	}
	// Only rank amounts within a common unit.
	slices.SortFunc(overview.Models, func(a, b OverviewUsage) int {
		if a.Unit != b.Unit {
			return cmp.Compare(a.Unit, b.Unit)
		}
		if diff := b.NetUsage.Cmp(a.NetUsage); diff != 0 {
			return diff
		}
		return cmp.Compare(a.Model, b.Model)
	})
	slices.SortFunc(overview.Days, func(a, b OverviewUsage) int {
		if a.Day != b.Day {
			return cmp.Compare(b.Day, a.Day)
		}
		return cmp.Compare(a.Unit, b.Unit)
	})
	return overview
}

func (statement Statement) ledger() []OverviewOrder {
	// A paid top-up has at most one matching wallet credit (the order event key is unique).
	// Match across both posting order and currency, even when the receipt was verified later.
	type orderKey struct {
		userID    int
		reference string
	}
	receipts := make(map[orderKey]int)
	rows := make([]OverviewOrder, 0)
	for _, event := range statement.Events {
		if eventCategory(event.Kind) == usageCategory {
			continue
		}
		row := OverviewOrder{Reference: event.Reference, PostedAt: event.PostedAt, UserID: event.UserID, Kind: event.Kind, Source: event.Source}
		entry := &LedgerAmount{Unit: event.Unit, PostedAt: event.PostedAt}
		if event.Unit != UnverifiedCurrency {
			value := event.Amount
			if event.Kind == PaymentRefund {
				value = value.Neg()
			}
			entry.Amount = &value
		}
		switch event.Kind {
		case Payment:
			row.Paid = entry
			if event.Reference != "" && event.Source == "wallet_topup" {
				receipts[orderKey{event.UserID, event.Reference}] = len(rows)
			}
		case PaymentRefund:
			row.PaymentRefund = entry
		case WalletPurchase:
			row.WalletPurchase = entry
		case Funding:
			row.Funding = entry
		case Adjustment:
			row.Adjustment = entry
		default:
			continue
		}
		rows = append(rows, row)
	}
	for i, row := range rows {
		if row.Funding == nil || row.Source != "wallet_paid" || row.Reference == "" {
			continue
		}
		key := orderKey{row.UserID, row.Reference}
		if index, found := receipts[key]; found {
			rows[index].Funding = row.Funding
			rows[index].PostedAt = max(rows[index].PostedAt, row.PostedAt)
			rows[i].Kind = ""
			delete(receipts, key)
		}
	}
	rows = slices.DeleteFunc(rows, func(row OverviewOrder) bool { return row.Kind == "" })
	slices.SortStableFunc(rows, func(a, b OverviewOrder) int {
		if a.PostedAt != b.PostedAt {
			return cmp.Compare(b.PostedAt, a.PostedAt)
		}
		if a.Reference != b.Reference {
			return cmp.Compare(a.Reference, b.Reference)
		}
		if a.UserID != b.UserID {
			return cmp.Compare(a.UserID, b.UserID)
		}
		if a.Kind != b.Kind {
			return cmp.Compare(a.Kind, b.Kind)
		}
		return cmp.Compare(a.Source, b.Source)
	})
	return rows
}
