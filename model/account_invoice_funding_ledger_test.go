package model

import (
	"context"
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAccountInvoiceFundingLedgerTracksCrossOrderClaimsAndReleasedHistory(t *testing.T) {
	setupAccountInvoiceTest(t)
	ctx := context.Background()
	customer, proof := createAccountInvoiceTestUser(t, "payer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "finance", common.RoleAdminUser)
	now := common.GetTimestamp()
	first := createAccountInvoiceTestTopUp(t, customer.Id, "A-1000")
	second := createAccountInvoiceTestTopUp(t, customer.Id, "B-300")
	verifyAccountInvoiceTestTopUp(t, first, admin.Id, 95000, now-2, "private-first-receipt")
	verifyAccountInvoiceTestTopUp(t, second, admin.Id, 30000, now-1, "private-second-receipt")
	pending := createAccountInvoiceTestTopUp(t, customer.Id, "C-legacy")
	require.NoError(t, DB.Model(pending).Updates(map[string]any{"complete_time": now, "invoice_checkout_fen": 10000}).Error)
	owner := AccountInvoiceFundingFilter{UserID: customer.Id}
	rows, total, err := ListAccountInvoiceFunding(ctx, owner, 0, 2)
	require.NoError(t, err)
	require.EqualValues(t, 3, total)
	require.Len(t, rows, 2)
	require.Equal(t, pending.Id, rows[0].TopUpID)
	require.Nil(t, rows[0].PaidFen)
	require.EqualValues(t, 10000, rows[0].CheckoutFen)
	require.EqualValues(t, 0, rows[0].AvailableFen)
	require.EqualValues(t, 30000, *rows[1].PaidFen)
	rows, total, err = ListAccountInvoiceFunding(ctx, owner, 2, 2)
	require.NoError(t, err)
	require.EqualValues(t, 3, total)
	require.Len(t, rows, 1)
	require.Equal(t, first.Id, rows[0].TopUpID)
	invoice, err := CreateAccountInvoice(customer.Id, accountInvoiceTestApplication(proof, "first-application", 100000))
	require.NoError(t, err)
	public, err := GetOwnAccountInvoiceDetails(ctx, invoice.ID, customer.Id)
	require.NoError(t, err)
	require.Len(t, public.Allocations, 2)
	require.EqualValues(t, 95000, public.Allocations[0].AmountFen)
	require.EqualValues(t, 5000, public.Allocations[1].AmountFen)
	require.Equal(t, "A-1000", public.Allocations[0].TradeNo)
	require.Equal(t, "B-300", public.Allocations[1].TradeNo)
	detail, err := GetAccountInvoiceFundingDetail(ctx, owner, second.Id, false)
	require.NoError(t, err)
	require.EqualValues(t, 5000, detail.ReservedFen)
	require.EqualValues(t, 25000, detail.AvailableFen)
	require.Len(t, detail.Allocations, 1)
	require.Equal(t, invoice.ID, detail.Allocations[0].InvoiceID)
	require.Empty(t, detail.Actions)
	_, err = GetOwnAccountInvoiceDetails(ctx, invoice.ID, admin.Id)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = GetAccountInvoiceFundingDetail(ctx, AccountInvoiceFundingFilter{UserID: admin.Id}, second.Id, false)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = UpdateAccountInvoice(invoice.ID, customer.Id, false, AccountInvoiceUpdateInput{Action: AccountInvoiceActionCancel, ExpectedStatus: invoice.Status, ExpectedVersion: invoice.Version})
	require.NoError(t, err)
	detail, err = GetAccountInvoiceFundingDetail(ctx, owner, second.Id, false)
	require.NoError(t, err)
	require.EqualValues(t, 0, detail.ReservedFen)
	require.EqualValues(t, 30000, detail.AvailableFen)
	require.Equal(t, AccountInvoiceStatusCanceled, detail.Allocations[0].Status)
	historical, err := RegisterHistoricalAccountInvoice(customer.Id, admin.Id, AccountInvoiceHistoryInput{RequestKey: "historic", AmountFen: 100000, IssuedAt: now, InvoiceNumber: "FIN-A", Note: "private archive note"})
	require.NoError(t, err)
	_, err = RecordAccountInvoiceRefund(customer.Id, admin.Id, AccountInvoiceRefundInput{TopUpID: first.Id, AmountFen: 12000, EvidenceReference: "private-refund", Note: "finance-only reason"})
	require.NoError(t, err)
	require.EqualValues(t, 12000, accountInvoiceTestBalance(t, customer.Id).AdjustmentFen)
	_, err = RecordAccountInvoiceRedLetter(historical.ID, admin.Id, AccountInvoiceRedLetterInput{AmountFen: 10000, EvidenceReference: "private-credit-note", Note: "finance-only red letter"})
	require.NoError(t, err)
	require.EqualValues(t, 2000, accountInvoiceTestBalance(t, customer.Id).AdjustmentFen)
	detail, err = GetAccountInvoiceFundingDetail(ctx, owner, first.Id, true)
	require.NoError(t, err)
	require.EqualValues(t, 12000, detail.RefundedFen)
	require.EqualValues(t, 85000, detail.IssuedFen)
	require.EqualValues(t, 0, detail.AvailableFen)
	require.Len(t, detail.Allocations, 2)
	require.Equal(t, historical.ID, detail.Allocations[0].InvoiceID)
	require.Equal(t, "FIN-A", detail.Allocations[0].InvoiceNumber)
	require.EqualValues(t, 10000, detail.Allocations[0].RedLetteredFen)
	require.Len(t, detail.Actions, 2)
	require.Equal(t, admin.Username, detail.Actions[0].ActorName)
	require.Equal(t, "private-refund", detail.Actions[1].Reference)
	public, err = GetOwnAccountInvoiceDetails(ctx, historical.ID, customer.Id)
	require.NoError(t, err)
	serialized, err := common.Marshal(public)
	require.NoError(t, err)
	for _, internal := range []string{"private-", "finance-only", "actor_name", "actor_id", "funding_id", "evidence", "profile_cipher"} {
		require.NotContains(t, string(serialized), internal)
	}
	require.Len(t, public.Actions, 2)
	require.Equal(t, "red_letter", public.Actions[1].Action)
	for _, filter := range []AccountInvoiceListFilter{
		{UserID: customer.Id, InvoiceID: historical.ID, Limit: 5},
		{UserID: customer.Id, InvoiceNumber: "fin-a", Limit: 5},
		{UserID: customer.Id, TradeNo: first.TradeNo, Status: AccountInvoiceStatusIssued, StartTime: historical.CreatedAt, EndTime: historical.CreatedAt + 1, Limit: 5},
	} {
		items, count, err := ListAccountInvoices(filter)
		require.NoError(t, err)
		require.EqualValues(t, 1, count)
		require.Equal(t, historical.ID, items[0].ID)
	}
	items, count, err := ListAccountInvoices(AccountInvoiceListFilter{TradeNo: first.TradeNo, StartTime: historical.CreatedAt + 1, Limit: 5})
	require.NoError(t, err)
	require.Zero(t, count)
	require.Empty(t, items)
	selected := AccountInvoiceFundingFilter{UserID: customer.Id, Status: "verified", StartTime: now - 1, EndTime: now, TradeNo: second.TradeNo}
	export, err := ExportAccountInvoiceFunding(ctx, selected)
	require.NoError(t, err)
	require.Len(t, export, 1)
	require.Equal(t, second.Id, export[0].TopUpID)
}

func TestAccountInvoiceFundingEligibilityAndRoleScope(t *testing.T) {
	setupAccountInvoiceTest(t)
	oldMethods := operation_setting.PayMethods
	operation_setting.PayMethods = []map[string]string{{"type": "local_epay"}, {"type": "stripe"}}
	t.Cleanup(func() { operation_setting.PayMethods = oldMethods })
	ctx := context.Background()
	customer, _ := createAccountInvoiceTestUser(t, "payer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "finance", common.RoleAdminUser)
	now := common.GetTimestamp()
	for _, example := range []struct {
		trade, provider, method, status string
		org                             int
		eligible                        bool
	}{
		{"modern", "epay", "new-method", common.TopUpStatusSuccess, 0, true},
		{"legacy", "", " ALIPAY ", common.TopUpStatusSuccess, 0, true},
		{"USR-configured", "", "local_epay", common.TopUpStatusSuccess, 0, true},
		{"USR-bad-provider", "stripe", "alipay", common.TopUpStatusSuccess, 0, false},
		{"USR-denied-method", "", "stripe", common.TopUpStatusSuccess, 0, false},
		{"USR-no-method", "", "", common.TopUpStatusSuccess, 0, false},
		{"non-gateway", "", "local_epay", common.TopUpStatusSuccess, 0, false},
		{"organization", "epay", "alipay", common.TopUpStatusSuccess, 9, false},
		{"incomplete", "epay", "alipay", common.TopUpStatusPending, 0, false},
	} {
		order := &TopUp{UserId: customer.Id, TradeNo: example.trade, PaymentProvider: example.provider, PaymentMethod: example.method, OrganizationId: example.org, Status: example.status, CompleteTime: now}
		require.NoError(t, DB.Create(order).Error)
		f := AccountInvoiceFundingFilter{UserID: customer.Id, TradeNo: example.trade, Status: "pending"}
		items, _, err := ListAccountInvoiceFunding(ctx, f, 0, 5)
		require.NoError(t, err, example.trade)
		_, err = VerifyAccountInvoicePayment(customer.Id, admin.Id, AccountInvoiceReconcileInput{TopUpID: order.Id, PaidFen: 10000, PaidAt: now, EvidenceReference: "receipt-" + example.trade, Note: "checked"})
		if example.eligible {
			require.Len(t, items, 1, example.trade)
			require.NoError(t, err)
		} else {
			require.Empty(t, items, example.trade)
			require.ErrorIs(t, err, ErrAccountInvoiceInvalid, example.trade)
		}
	}
	peerOrder := createAccountInvoiceTestTopUp(t, admin.Id, "peer-payment")
	f := AccountInvoiceFundingFilter{TargetRoleBelow: common.RoleAdminUser}
	rows, total, err := ListAccountInvoiceFunding(ctx, f, 0, 100)
	require.NoError(t, err)
	require.EqualValues(t, 3, total)
	for _, row := range rows {
		require.Equal(t, customer.Id, row.UserID)
	}
	_, err = GetAccountInvoiceFundingDetail(ctx, f, peerOrder.Id, true)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = ExportAccountInvoiceFunding(ctx, AccountInvoiceFundingFilter{StartTime: 20, EndTime: 20})
	require.ErrorIs(t, err, ErrAccountInvoiceInvalid)
}

func TestAccountInvoiceFundingExportRefusesTruncation(t *testing.T) {
	setupAccountInvoiceTest(t)
	orders := make([]TopUp, MaxAccountInvoiceFundingExportRows+1)
	for i := range orders {
		orders[i] = TopUp{TradeNo: fmt.Sprintf("export-%05d", i), UserId: 1, PaymentProvider: PaymentProviderEpay, Status: common.TopUpStatusSuccess}
	}
	require.NoError(t, DB.CreateInBatches(orders, 50).Error)
	records, err := ExportAccountInvoiceFunding(context.Background(), AccountInvoiceFundingFilter{UserID: 1})
	require.ErrorIs(t, err, ErrAccountInvoiceExportLimit)
	require.Nil(t, records)
	records, err = ExportAccountInvoiceFunding(context.Background(), AccountInvoiceFundingFilter{UserID: 1, TradeNo: orders[0].TradeNo})
	require.NoError(t, err)
	require.Len(t, records, 1)
}
