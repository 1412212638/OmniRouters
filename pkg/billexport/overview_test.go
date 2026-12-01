package billexport

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/sfnt"
)

func TestOverviewAndExportsReconcileCashWalletAndUsage(t *testing.T) {
	paidAt := time.Date(2026, 11, 30, 23, 59, 40, 0, Timezone).Unix()
	fundedAt := paidAt + 4
	refundAt := paidAt + 30
	const order = "=ORDER-001"
	statement := Statement{StartMonth: "2026-11", EndMonth: "2026-12", DisplayUnit: UnitCNY, AsOf: time.Unix(refundAt+1, 0), Events: []Event{
		{Kind: Funding, Source: "wallet_paid", Unit: UnitCNY, Reference: order, UserID: 1, Amount: decimal.NewFromInt(1000), PostedAt: fundedAt},
		{Kind: Payment, Source: "wallet_topup", Unit: UnitCNY, Reference: order, UserID: 1, Amount: decimal.NewFromInt(950), PostedAt: paidAt},
		{Kind: PaymentRefund, Source: "wallet_topup", Unit: UnitCNY, Reference: order, UserID: 1, Amount: decimal.NewFromInt(-75), PostedAt: refundAt},
		{Kind: WalletPurchase, Source: "subscription_order", Unit: UnitCNY, Reference: "PLAN", UserID: 1, Amount: decimal.NewFromInt(120), PostedAt: paidAt},
		{Kind: Payment, Source: "wallet_topup", Unit: UnverifiedCurrency, Reference: "OLD", UserID: 1, Amount: decimal.NewFromInt(999), PostedAt: paidAt},
		{Kind: WalletPurchase, Source: "subscription_order", Unit: UnverifiedCurrency, Reference: "OLD-PLAN", UserID: 1, PostedAt: paidAt},
		{Kind: WalletPurchase, Source: "subscription_order", Unit: UnitCNY, Reference: "FREE", UserID: 1, PostedAt: paidAt},
		{Kind: Adjustment, Source: "wallet_adjustment", Unit: UnitCNY, UserID: 1, Amount: decimal.NewFromInt(-10), PostedAt: paidAt},
		{Kind: Payment, Source: "wallet_topup", Unit: UnitUSD, Reference: "USD-ORDER", UserID: 1, Amount: decimal.NewFromInt(10), PostedAt: paidAt},
		{Kind: Charge, Source: "wallet", Unit: UnitCNY, Model: "text", Requests: 2, Amount: decimal.RequireFromString("2.125"), PostedAt: paidAt},
		{Kind: Refund, Source: "wallet", Unit: UnitCNY, Model: "text", Amount: decimal.RequireFromString("-0.25"), PostedAt: refundAt},
		{Kind: Charge, Source: "subscription", Unit: UnitTokens, Model: "text", Requests: 1, Amount: decimal.NewFromInt(380), PostedAt: paidAt},
	}}
	overview := statement.Overview()
	require.Equal(t, statement.AsOf.Unix(), overview.AsOf)
	require.Len(t, overview.Totals, 4)
	require.Equal(t, UnitCNY, overview.Totals[0].Unit)
	byUnit := map[string]OverviewTotal{}
	for _, row := range overview.Totals {
		byUnit[row.Unit] = row
	}
	cny := byUnit[UnitCNY]
	require.Equal(t, []string{"950", "75", "1000", "120", "-10", "2.125", "0.25", "1.875"}, []string{
		cny.Payments.String(), cny.PaymentRefunds.String(), cny.Funding.String(), cny.WalletPurchases.String(), cny.Adjustments.String(), cny.Charges.String(), cny.Refunds.String(), cny.NetUsage.String(),
	})
	require.Equal(t, 2, cny.Requests)
	require.Equal(t, "10", byUnit[UnitUSD].Payments.String())
	require.Equal(t, "380", byUnit[UnitTokens].NetUsage.String())
	unknown := byUnit[UnverifiedCurrency]
	require.Equal(t, 1, unknown.UnverifiedPayments)
	require.Equal(t, 1, unknown.UnverifiedPurchases)
	require.True(t, unknown.Payments.IsZero())
	require.Len(t, overview.Models, 2)
	require.Len(t, overview.Days, 3)
	require.Equal(t, "2026-12-01", overview.Days[0].Day)
	require.Equal(t, "-0.25", overview.Days[0].NetUsage.String())
	require.Len(t, overview.Orders, 8)
	require.Equal(t, PaymentRefund, overview.Orders[0].Kind)
	require.Equal(t, refundAt, overview.Orders[0].PaymentRefund.PostedAt)
	require.Equal(t, "75", overview.Orders[0].PaymentRefund.Amount.String())
	var paired, legacy, legacyPlan, free OverviewOrder
	for _, row := range overview.Orders {
		switch row.Reference {
		case order:
			if row.Kind == Payment {
				paired = row
			}
		case "OLD":
			legacy = row
		case "OLD-PLAN":
			legacyPlan = row
		case "FREE":
			free = row
		}
	}
	require.NotNil(t, paired.Paid)
	require.NotNil(t, paired.Funding)
	require.Equal(t, "950", paired.Paid.Amount.String())
	require.Equal(t, "1000", paired.Funding.Amount.String())
	require.Equal(t, paidAt, paired.Paid.PostedAt)
	require.Equal(t, fundedAt, paired.Funding.PostedAt)
	require.NotNil(t, legacy.Paid)
	require.NotNil(t, legacyPlan.WalletPurchase)
	require.NotNil(t, free.WalletPurchase)
	require.Nil(t, legacy.Paid.Amount)
	require.Nil(t, legacyPlan.WalletPurchase.Amount)
	require.Equal(t, "0", free.WalletPurchase.Amount.String())

	csv := readExportCSV(t, resources(statement))
	for _, expected := range []struct{ category, unit, month, column, value string }{
		{"Payment", UnitCNY, "2026-11", "Recorded payments", "950"},
		{"Payment refunds", UnitCNY, "2026-12", "Payment refunds", "75"},
		{"Funding", UnitCNY, "2026-11", "Funding", "1000"},
		{"Wallet purchases", UnitCNY, "2026-11", "Wallet purchases", "120"},
		{"Wallet purchases", UnverifiedCurrency, "2026-11", "Unverified wallet purchases (count)", "1"},
	} {
		index := slices.IndexFunc(csv, func(row map[string]string) bool {
			return row["Record category"] == expected.category && row["Unit"] == expected.unit && row["Posting month"] == expected.month
		})
		require.NotEqual(t, -1, index, expected)
		require.Equal(t, expected.value, csv[index][expected.column])
		require.Empty(t, csv[index]["Charges"])
	}
	models := readExportCSV(t, details(statement))
	require.Len(t, models, 2)
	require.Equal(t, "1.875", models[0]["Net usage"])
	require.Equal(t, "380", models[1]["Net usage"])

	// The ledger stores order numbers as text cells and preserves both units and times.
	ledger := workbookLedger(statement).tables[0].rows
	require.Len(t, ledger, len(overview.Orders)+1)
	index := slices.IndexFunc(ledger[1:], func(row []cell) bool { return row[1].value == order && row[5].value == "950" })
	require.NotEqual(t, -1, index)
	row := ledger[1+index]
	require.False(t, row[1].numeric)
	require.Equal(t, "1000", row[9].value)
	require.Equal(t, postedTime(paidAt), row[8].value)
	require.Equal(t, postedTime(fundedAt), row[13].value)
	var workbook bytes.Buffer
	require.NoError(t, writeWorkbook(&workbook, statement))
	archive, err := zip.NewReader(bytes.NewReader(workbook.Bytes()), int64(workbook.Len()))
	require.NoError(t, err)
	file, err := archive.Open("xl/worksheets/sheet5.xml")
	require.NoError(t, err)
	defer file.Close()
	var sheet struct {
		Rows []struct {
			Cells []struct {
				Text    string  `xml:"is>t"`
				Value   string  `xml:"v"`
				Type    string  `xml:"t,attr"`
				Formula *string `xml:"f"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	require.NoError(t, xml.NewDecoder(file).Decode(&sheet))
	foundOrder := false
	for _, r := range sheet.Rows {
		if len(r.Cells) < 14 || r.Cells[1].Text != order || r.Cells[5].Value != "950" {
			continue
		}
		require.Equal(t, "1000", r.Cells[9].Value)
		require.Equal(t, "inlineStr", r.Cells[1].Type)
		require.Nil(t, r.Cells[1].Formula)
		foundOrder = true
	}
	require.True(t, foundOrder)

	// A receipt and its refund share the same source and currency. All measures must render.
	groups, keys := aggregate(statement.Events, nil)
	lines := pdfTotalLines(groups, keys)
	expected := map[string]string{"Recorded payments": "950", "Payment refunds": "75", "Funding": "1000", "Wallet purchases": "120", "Charges": "2.125", "Refunds": "0.25", "Net usage": "1.875"}
	for _, line := range lines {
		if value, ok := expected[line.label]; ok && line.unit == UnitCNY {
			require.Equal(t, value, line.value.String())
			delete(expected, line.label)
		}
	}
	require.Empty(t, expected)
}

func TestLedgerPairsOnlyTheSameOwnersTopUpAndRetainsDifferentCurrencies(t *testing.T) {
	statement := Statement{Events: []Event{
		{Kind: Payment, Source: "wallet_topup", Reference: "order", UserID: 1, Unit: UnitCNY, Amount: decimal.NewFromInt(950)},
		{Kind: Funding, Source: "wallet_paid", Reference: "order", UserID: 1, Unit: UnitUSD, Amount: decimal.NewFromInt(140)},
		{Kind: Funding, Source: "wallet_paid", Reference: "order", UserID: 2, Unit: UnitUSD, Amount: decimal.NewFromInt(20)},
		{Kind: Funding, Source: "wallet_gift", Reference: "order", UserID: 1, Unit: UnitUSD, Amount: decimal.NewFromInt(3)},
		{Kind: Payment, Source: "wallet_topup", UserID: 1, Unit: UnverifiedCurrency},
		{Kind: Funding, Source: "wallet_paid", UserID: 1, Unit: UnitUSD, Amount: decimal.NewFromInt(7)},
	}}
	ledger := statement.ledger()
	require.Len(t, ledger, 5)
	paired := 0
	for _, row := range ledger {
		if row.Paid != nil && row.Funding != nil {
			paired++
			require.Equal(t, 1, row.UserID)
			require.Equal(t, UnitCNY, row.Paid.Unit)
			require.Equal(t, UnitUSD, row.Funding.Unit)
			require.Equal(t, "140", row.Funding.Amount.String())
		}
	}
	require.Equal(t, 1, paired)
}

func TestOverviewIncludesAllRowsBeforePresentationPagination(t *testing.T) {
	statement := Statement{}
	for n := range 135 {
		statement.Events = append(statement.Events,
			Event{Kind: Charge, Source: "wallet", Model: fmt.Sprint(n), Unit: UnitCNY, Amount: decimal.RequireFromString("0.1"), PostedAt: int64(n+1) * 86400},
			Event{Kind: Payment, Source: "wallet_topup", Reference: fmt.Sprint(n), Unit: UnitCNY, Amount: decimal.NewFromInt(1), PostedAt: int64(n+1) * 86400},
		)
	}
	overview := statement.Overview()
	require.Len(t, overview.Orders, 135)
	require.Len(t, overview.Models, 135)
	require.Len(t, overview.Days, 135)
	require.Equal(t, "135", overview.Totals[0].Payments.String())
	require.Equal(t, "13.5", overview.Totals[0].NetUsage.String())
	require.Equal(t, "134", overview.Orders[0].Reference)
	require.Equal(t, "0", overview.Orders[134].Reference)
}

func TestPDFReconciliationLabelsHaveChineseGlyphs(t *testing.T) {
	require.NoError(t, billingFontError)
	var buf sfnt.Buffer
	statement := Statement{Language: "zh"}
	for _, key := range []string{"Amount", "Record category", "Payment refunds", "Wallet purchases", "Recorded payments", "Unverified payments (count)", "Unverified wallet purchases (count)", "Unverified payments and wallet purchases are listed by count."} {
		for _, char := range statement.label(key) {
			glyph, err := billingFont.GlyphIndex(&buf, char)
			require.NoError(t, err)
			require.NotZero(t, glyph, "missing glyph %q in %s", char, key)
		}
	}
}

func TestPDFDisplaysMicrochargesAndMarksRoundedLargeAmounts(t *testing.T) {
	for _, value := range []string{"0", "0.0000000000000001", "-0.00000009", "123456.1234567891234567"} {
		require.Equal(t, value, pdfAmount(decimal.RequireFromString(value)))
	}
	require.Equal(t, "1e+40", pdfAmount(decimal.New(1, 40)))
	require.Equal(t, "~1.2345678912e+28", pdfAmount(decimal.RequireFromString("12345678912345678912345678900")))
}
