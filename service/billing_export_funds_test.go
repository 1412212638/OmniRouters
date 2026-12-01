package service

import (
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billexport"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBillingExportReconcilesPaymentsWalletAndRefunds(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	oldDB, oldLogDB := model.DB, model.LOG_DB
	model.DB, model.LOG_DB = db, db
	t.Cleanup(func() {
		model.DB, model.LOG_DB = oldDB, oldLogDB
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.TopUp{}, &model.SubscriptionOrder{}, &model.WalletFundingEntry{},
		&model.OrganizationWalletTransaction{}, &model.AccountInvoiceFunding{}, &model.AccountInvoiceAction{}, &model.Log{}))

	const owner, other, org = 10, 20, 30
	october := time.Date(2026, time.October, 1, 0, 0, 0, 0, billexport.Timezone)
	november := october.AddDate(0, 1, 0)
	paidAt, creditedAt := october.AddDate(0, 0, 8).Unix(), october.AddDate(0, 0, 9).Unix()
	verifiedAt, refundedAt, cutoff := november.AddDate(0, 0, 1).Unix(), november.AddDate(0, 0, 3).Unix(), november.AddDate(0, 0, 14).Unix()
	orders := []model.TopUp{
		{UserId: owner, TradeNo: "PROMO", Amount: 1000, Money: 950, PaymentProvider: model.PaymentProviderEpay},
		{UserId: owner, TradeNo: "LEGACY", Amount: 400, Money: 380},
		{UserId: owner, TradeNo: "EXTERNAL-SUB", Money: 100}, // subscription mirror
		{UserId: owner, TradeNo: "STRIPE", PaymentProvider: model.PaymentProviderStripe},
		{UserId: other, TradeNo: "OTHER-ACCOUNT", Money: 990},
		{UserId: owner, OrganizationId: org, TradeNo: "ORGANIZATION", PaymentProvider: model.PaymentProviderEpay},
	}
	for i := range orders {
		orders[i].CompleteTime, orders[i].Status = creditedAt, common.TopUpStatusSuccess
	}
	require.NoError(t, db.Create(&orders).Error)
	// NULL occurred in older personal orders. A different user's subscription
	// with the same merchant reference must not suppress the genuine payment.
	require.NoError(t, db.Model(&orders[0]).Update("organization_id", nil).Error)
	require.NoError(t, db.Create(&[]model.SubscriptionOrder{
		{UserId: other, TradeNo: "PROMO", CompleteTime: creditedAt, Status: common.TopUpStatusSuccess},
		{UserId: owner, TradeNo: "EXTERNAL-SUB", PaymentProvider: model.PaymentProviderStripe, ProviderPayload: "charged_quota=123", CompleteTime: creditedAt, Status: common.TopUpStatusSuccess},
		{UserId: owner, TradeNo: "BALANCE-SUB", PaymentMethod: model.PaymentMethodBalance, Money: 99, ProviderPayload: "charged_quota=1500000", CompleteTime: creditedAt, Status: common.TopUpStatusSuccess},
	}).Error)
	require.NoError(t, db.Create(&[]model.WalletFundingEntry{
		{UserId: owner, EventKey: "fund-1", Kind: model.FundingPaid, Source: "topup", Reference: "PROMO", Amount: 100_000_000, CreatedAt: creditedAt},
		{UserId: owner, EventKey: "fund-2", Kind: model.FundingGift, Source: "admin", Reference: "PRIVATE-GIFT", Amount: 200_000, CreatedAt: creditedAt},
		{UserId: owner, EventKey: "fund-3", Kind: model.FundingPaid, Source: "topup", Reference: "OTHER-ACCOUNT", Amount: 300_000, CreatedAt: creditedAt},
	}).Error)
	receipts := []model.AccountInvoiceFunding{
		{UserID: owner, TopUpID: orders[0].Id, PaidFen: 95_000, RefundedFen: 2_300, PaidAt: paidAt, CreatedAt: verifiedAt, EvidenceKey: "receipt-1", EvidenceReference: "PRIVATE-GATEWAY"},
		{UserID: other, TopUpID: orders[1].Id, PaidFen: 38_000, PaidAt: paidAt, CreatedAt: verifiedAt, EvidenceKey: "wrong-owner"},
		{UserID: owner, TopUpID: orders[3].Id, PaidFen: 100, PaidAt: paidAt, CreatedAt: verifiedAt, EvidenceKey: "wrong-provider"},
		{UserID: owner, TopUpID: orders[5].Id, PaidFen: 100, PaidAt: paidAt, CreatedAt: verifiedAt, EvidenceKey: "wrong-scope"},
	}
	require.NoError(t, db.Create(&receipts).Error)
	require.NoError(t, db.Create(&[]model.AccountInvoiceAction{
		{UserID: owner, FundingID: receipts[0].ID, Action: "record_refund", AmountFen: 1_000, CreatedAt: refundedAt, Reference: "PRIVATE-REFUND"},
		{UserID: owner, FundingID: receipts[0].ID, Action: "record_refund", AmountFen: 1_300, CreatedAt: cutoff},
		{UserID: other, FundingID: receipts[0].ID, Action: "record_refund", AmountFen: 50, CreatedAt: refundedAt},
		{UserID: owner, FundingID: receipts[0].ID, Action: "verify_payment", AmountFen: 95_000, CreatedAt: verifiedAt},
	}).Error)

	type posting struct {
		kind, reference, unit, amount string
		at                            int64
	}
	statement := func(month time.Time, asOf int64, organizationID int) []posting {
		t.Helper()
		scope := model.BillingExport{UserID: owner, OrganizationID: organizationID, StartMonth: month.Format("2006-01"), EndMonth: month.Format("2006-01"),
			CreatedAt: cutoff + 3600, AsOf: asOf, Display: model.BillingExportDisplay{Mode: operation_setting.QuotaDisplayTypeCNY, Rate: 5, QuotaPerUnit: 500_000}}
		report, err := loadBillingStatement(t.Context(), scope)
		require.NoError(t, err)
		require.Equal(t, asOf, report.AsOf.Unix())
		rows := make([]posting, 0, len(report.Events))
		for _, event := range report.Events {
			require.Equal(t, owner, event.UserID)
			require.Zero(t, event.Requests)
			rows = append(rows, posting{event.Kind, event.Reference, event.Unit, event.Amount.String(), event.PostedAt})
		}
		return rows
	}
	unknown := billexport.UnverifiedCurrency
	octoberRows := []posting{
		{billexport.Payment, "PROMO", billexport.UnitCNY, "950", paidAt},
		{billexport.Funding, "PROMO", billexport.UnitCNY, "1000", creditedAt},
		{billexport.Payment, "LEGACY", unknown, "0", creditedAt},
		{billexport.Payment, "STRIPE", unknown, "0", creditedAt},
		{billexport.Payment, "EXTERNAL-SUB", unknown, "0", creditedAt},
		{billexport.WalletPurchase, "BALANCE-SUB", billexport.UnitCNY, "15", creditedAt},
		{billexport.Funding, "", billexport.UnitCNY, "2", creditedAt},
		{billexport.Funding, "", billexport.UnitCNY, "3", creditedAt},
	}
	require.ElementsMatch(t, octoberRows, statement(october, cutoff, 0))
	// A replay of the snapshot taken in the second of manual verification must
	// still see the order as unverified, even when generated weeks later.
	octoberRows[0] = posting{billexport.Payment, "PROMO", unknown, "0", creditedAt}
	require.ElementsMatch(t, octoberRows, statement(october, verifiedAt, 0))
	require.ElementsMatch(t, []posting{{billexport.PaymentRefund, "PROMO", billexport.UnitCNY, "-10", refundedAt}}, statement(november, cutoff, 0))
	require.ElementsMatch(t, []posting{
		{billexport.PaymentRefund, "PROMO", billexport.UnitCNY, "-10", refundedAt},
		{billexport.PaymentRefund, "PROMO", billexport.UnitCNY, "-13", cutoff},
	}, statement(november, cutoff+1, 0))
	require.ElementsMatch(t, []posting{{billexport.Payment, "ORGANIZATION", unknown, "0", creditedAt}}, statement(october, cutoff, org))
	require.Empty(t, statement(november, cutoff, org))

	t.Run("original receipt currency and display currency", func(t *testing.T) {
		scope := model.BillingExport{UserID: owner, StartMonth: "2026-10", EndMonth: "2026-10", CreatedAt: cutoff,
			Display: model.BillingExportDisplay{Mode: operation_setting.QuotaDisplayTypeUSD, Rate: 1, QuotaPerUnit: 500_000}}
		report, err := loadBillingStatement(t.Context(), scope)
		require.NoError(t, err)
		var promo []billexport.OverviewOrder
		for _, order := range report.Overview().Orders {
			if order.Reference == "PROMO" {
				promo = append(promo, order)
			}
		}
		require.Len(t, promo, 1)
		require.NotNil(t, promo[0].Paid)
		require.NotNil(t, promo[0].Paid.Amount)
		require.Equal(t, billexport.UnitCNY, promo[0].Paid.Unit)
		require.Equal(t, "950", promo[0].Paid.Amount.String())
		require.Equal(t, paidAt, promo[0].Paid.PostedAt)
		require.NotNil(t, promo[0].Funding)
		require.NotNil(t, promo[0].Funding.Amount)
		require.Equal(t, billexport.UnitUSD, promo[0].Funding.Unit)
		require.Equal(t, "200", promo[0].Funding.Amount.String())
		require.Equal(t, creditedAt, promo[0].Funding.PostedAt)
	})

	t.Run("refunds count toward the combined financial row limit", func(t *testing.T) {
		credits := make([]model.WalletFundingEntry, model.BillingExportRowLimit-1)
		for i := range credits {
			credits[i] = model.WalletFundingEntry{UserId: owner, EventKey: "gift-" + strconv.Itoa(i), Kind: model.FundingGift,
				Source: "admin", Amount: 1, CreatedAt: refundedAt}
		}
		require.NoError(t, db.CreateInBatches(&credits, 80).Error)
		scope := model.BillingExport{UserID: owner, CreatedAt: cutoff}
		data, err := model.LoadBillingExportData(t.Context(), scope, november.Unix(), cutoff)
		require.NoError(t, err)
		require.Equal(t, model.BillingExportRowLimit, data.RowCount())
		scope.CreatedAt++
		_, err = model.LoadBillingExportData(t.Context(), scope, november.Unix(), cutoff+1)
		require.ErrorIs(t, err, model.ErrBillingExportTooManyRows)
	})
}

func TestBillingExportWalletPurchaseSnapshot(t *testing.T) {
	display := resolveBillingQuotaDisplay(model.BillingExportDisplay{Mode: operation_setting.QuotaDisplayTypeUSD, Rate: 1, QuotaPerUnit: 100})
	for _, test := range []struct{ payload, unit, amount string }{
		{"charged_quota=500", billexport.UnitUSD, "5"},
		{"charged_quota=0", billexport.UnitUSD, "0"},
		{"", billexport.UnverifiedCurrency, "0"},
		{"charged_quota=-3", billexport.UnverifiedCurrency, "0"},
		{"charged_quota=9007199254740992", billexport.UnverifiedCurrency, "0"},
		{"charged_quota=1.9", billexport.UnverifiedCurrency, "0"},
		{"charged_quota=100 trailing text", billexport.UnverifiedCurrency, "0"},
	} {
		t.Run(test.payload, func(t *testing.T) {
			events := billingFundingEvents(model.BillingExport{}, display, model.BillingExportData{
				Subscriptions: []model.BillingExportSubscription{{UserID: 1, TradeNo: "PLAN", WalletCharge: &test.payload}},
			})
			require.Len(t, events, 1)
			require.Equal(t, billexport.WalletPurchase, events[0].Kind)
			require.Equal(t, test.unit, events[0].Unit)
			require.Equal(t, test.amount, events[0].Amount.String())
		})
	}
}
