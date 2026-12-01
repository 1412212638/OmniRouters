package model

import (
	"context"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAccountInvoiceDelegationAndPublicHistory(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "finance-agent", common.RoleAdminUser)
	require.NoError(t, DB.Model(admin).UpdateColumn("display_name", "Finance operator").Error)
	order := createAccountInvoiceTestTopUp(t, user.Id, "order-a")
	funding := verifyAccountInvoiceTestTopUp(t, order, admin.Id, 95000, common.GetTimestamp(), "internal-payment-reference")
	input := accountInvoiceTestApplication(verification, "delegated-application", 70000)
	input.ImpersonatorID = admin.Id
	invoice, err := CreateAccountInvoice(user.Id, input)
	require.NoError(t, err)
	input.ImpersonatorID = 0
	replay, err := CreateAccountInvoice(user.Id, input)
	require.NoError(t, err)
	require.Equal(t, invoice.ID, replay.ID)
	_, err = UpdateAccountInvoice(invoice.ID, admin.Id, false, AccountInvoiceUpdateInput{
		ImpersonatorID: admin.Id, Action: AccountInvoiceActionCancel, ExpectedStatus: invoice.Status, ExpectedVersion: invoice.Version,
	})
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	returned, err := UpdateAccountInvoice(invoice.ID, admin.Id, true, AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionRequestInfo, ExpectedStatus: invoice.Status, ExpectedVersion: invoice.Version, Note: "Please confirm your invoice details",
	})
	require.NoError(t, err)
	resubmitted, err := UpdateAccountInvoice(invoice.ID, user.Id, false, AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionResubmit, ExpectedStatus: returned.Status, ExpectedVersion: returned.Version,
		Note: "I have confirmed my details", RequestKey: "resubmit", RequestDigest: input.RequestDigest,
		ProfileCipher: input.ProfileCipher, VerificationFingerprint: input.VerificationFingerprint,
	})
	require.NoError(t, err)
	processing, err := UpdateAccountInvoice(invoice.ID, admin.Id, true, AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionStartProcessing, ExpectedStatus: resubmitted.Status, ExpectedVersion: resubmitted.Version, Note: "internal review batch",
	})
	require.NoError(t, err)
	_, err = UpdateAccountInvoice(invoice.ID, admin.Id, true, AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionReject, ExpectedStatus: processing.Status, ExpectedVersion: processing.Version, Note: "This application has a duplicate",
	})
	require.NoError(t, err)
	// Rows written before actor snapshots record the effective account only.
	require.NoError(t, DB.Create(&AccountInvoiceAction{UserID: user.Id, InvoiceID: invoice.ID, ActorID: user.Id, Action: "create", Note: "private legacy note"}).Error)
	require.NoError(t, DB.Create(&AccountInvoiceAction{UserID: user.Id, InvoiceID: invoice.ID, ActorID: admin.Id, Action: "legacy_internal_admin", Note: "private legacy action"}).Error)
	require.NoError(t, DB.Model(admin).Updates(map[string]any{"username": "renamed", "display_name": "New display name"}).Error)
	require.NoError(t, DB.Delete(admin).Error)

	var paymentAction AccountInvoiceAction
	require.NoError(t, DB.Where("funding_id = ?", funding.ID).Take(&paymentAction).Error)
	require.Equal(t, accountInvoiceActorAdmin, paymentAction.ActorKind)
	require.Equal(t, "finance-agent", paymentAction.ActorName)
	detail, err := GetAccountInvoiceDetails(invoice.ID, 0)
	require.NoError(t, err)
	require.Len(t, detail.Actions, 7)
	snapshot := detail.Actions[0]
	require.Equal(t, admin.Id, snapshot.ActorID)
	require.Equal(t, user.Id, snapshot.UserID)
	require.Equal(t, accountInvoiceActorDelegated, snapshot.ActorKind)
	require.Equal(t, "finance-agent", snapshot.ActorName)
	require.Equal(t, "Finance operator", snapshot.ActorDisplayName)
	require.Equal(t, common.RoleAdminUser, snapshot.ActorRole)
	require.Equal(t, accountInvoiceActorSelf, detail.Actions[2].ActorKind)
	require.Equal(t, accountInvoiceActorAccount, detail.Actions[5].ActorKind)
	require.NoError(t, DB.Model(user).UpdateColumn("username", "renamed-customer").Error)
	require.NoError(t, EnrichAccountInvoiceActionActors(DB, detail.Actions))
	require.Empty(t, detail.Actions[0].ActorCurrentUsername)
	require.Equal(t, "customer", detail.Actions[2].ActorName)
	require.Empty(t, detail.Actions[2].ActorCurrentUsername)
	require.Empty(t, detail.Actions[5].ActorName)
	require.Equal(t, "renamed-customer", detail.Actions[5].ActorCurrentUsername)
	require.Empty(t, detail.Actions[6].ActorCurrentUsername)

	public, err := listAccountInvoicePublicActions(DB, invoice.ID, user.Id)
	require.NoError(t, err)
	require.Len(t, public, 6)
	require.Equal(t, accountInvoiceActorDelegated, public[0].ActorKind)
	require.Equal(t, "Please confirm your invoice details", public[1].Note)
	require.Equal(t, "I have confirmed my details", public[2].Note)
	require.Empty(t, public[3].Note)
	require.Equal(t, "This application has a duplicate", public[4].Note)
	require.Equal(t, accountInvoiceActorAccount, public[5].ActorKind)
	data, err := common.Marshal(public)
	require.NoError(t, err)
	for _, private := range []string{"actor_id", "user_id", "actor_name", "actor_current_username", "renamed-customer", "finance-agent", "actor_role", "actor_display_name", "reference", "private legacy", "internal review batch", "legacy_internal_admin", "email_error_code"} {
		require.NotContains(t, string(data), private)
	}
	others, err := listAccountInvoicePublicActions(DB, invoice.ID, admin.Id)
	require.NoError(t, err)
	require.Empty(t, others)
}

func TestAccountInvoiceEmailAuditsEveryAttemptOnce(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, _ := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "email-admin", common.RoleAdminUser)
	ctx := context.Background()
	invoice := &AccountInvoice{UserID: user.Id, Status: AccountInvoiceStatusIssued, AmountFen: 1000, RequestKey: "one"}
	require.NoError(t, DB.Create(invoice).Error)
	require.NoError(t, DB.Create(&AccountInvoiceEmailDelivery{InvoiceID: invoice.ID, Status: AccountInvoiceEmailPending}).Error)
	first, err := ClaimAccountInvoiceEmail(ctx, 100)
	require.NoError(t, err)
	require.NoError(t, FinishAccountInvoiceEmail(ctx, *first, 0, AccountInvoiceEmailTransportFailed))
	require.ErrorIs(t, FinishAccountInvoiceEmail(ctx, *first, 1, ""), ErrAccountInvoiceState)
	// The retry and its audit event either both commit or both roll back.
	_, err = RetryAccountInvoiceEmail(ctx, invoice.ID, 1, admin.Id+10000)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	retry, err := RetryAccountInvoiceEmail(ctx, invoice.ID, 1, admin.Id)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceEmailPending, retry.Status)
	_, err = RetryAccountInvoiceEmail(ctx, invoice.ID, 1, admin.Id)
	require.ErrorIs(t, err, ErrAccountInvoiceState)
	second, err := ClaimAccountInvoiceEmail(ctx, 200)
	require.NoError(t, err)
	require.EqualValues(t, 2, second.Attempts)
	require.NoError(t, ExpireAccountInvoiceEmailClaims(ctx, 199))
	require.NoError(t, ExpireAccountInvoiceEmailClaims(ctx, 200))
	require.NoError(t, ExpireAccountInvoiceEmailClaims(ctx, 201))
	require.ErrorIs(t, FinishAccountInvoiceEmail(ctx, *second, 202, ""), ErrAccountInvoiceState)
	_, err = RetryAccountInvoiceEmail(ctx, invoice.ID, 2, admin.Id)
	require.ErrorIs(t, err, ErrAccountInvoiceState)

	detail, err := GetAccountInvoiceDetails(invoice.ID, 0)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceEmailUncertain, detail.EmailDelivery.Status)
	require.Len(t, detail.Actions, 3)
	failed, requested, uncertain := detail.Actions[0], detail.Actions[1], detail.Actions[2]
	require.Equal(t, "email_failed", failed.Action)
	require.Equal(t, accountInvoiceActorSystem, failed.ActorKind)
	require.Zero(t, failed.ActorID)
	require.EqualValues(t, 1, failed.EmailAttempt)
	require.Equal(t, AccountInvoiceEmailTransportFailed, failed.EmailErrorCode)
	require.Equal(t, "email_retry", requested.Action)
	require.Equal(t, accountInvoiceActorAdmin, requested.ActorKind)
	require.Equal(t, admin.Id, requested.ActorID)
	require.Equal(t, "email-admin", requested.ActorName)
	require.EqualValues(t, 2, requested.EmailAttempt)
	require.Equal(t, "email_uncertain", uncertain.Action)
	require.Equal(t, accountInvoiceActorSystem, uncertain.ActorKind)
	require.EqualValues(t, 2, uncertain.EmailAttempt)
	require.Equal(t, AccountInvoiceEmailDeliveryUnknown, uncertain.EmailErrorCode)
	public, err := listAccountInvoicePublicActions(DB, invoice.ID, user.Id)
	require.NoError(t, err)
	require.Empty(t, public)

	other := &AccountInvoice{UserID: user.Id, Status: AccountInvoiceStatusIssued, AmountFen: 1000, RequestKey: "two"}
	require.NoError(t, DB.Create(other).Error)
	require.NoError(t, DB.Create(&AccountInvoiceEmailDelivery{InvoiceID: other.ID, Status: AccountInvoiceEmailPending}).Error)
	third, err := ClaimAccountInvoiceEmail(ctx, 300)
	require.NoError(t, err)
	require.NoError(t, FinishAccountInvoiceEmail(ctx, *third, 295, ""))
	require.NoError(t, ExpireAccountInvoiceEmailClaims(ctx, 301))
	detail, err = GetAccountInvoiceDetails(other.ID, 0)
	require.NoError(t, err)
	require.EqualValues(t, 295, detail.EmailDelivery.SentAt)
	require.Len(t, detail.Actions, 1)
	require.Equal(t, "email_sent", detail.Actions[0].Action)
	require.Equal(t, accountInvoiceActorSystem, detail.Actions[0].ActorKind)
}
