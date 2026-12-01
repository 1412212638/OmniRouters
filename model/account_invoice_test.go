package model

import (
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupAccountInvoiceTest(t *testing.T) {
	t.Helper()
	previousDB, previousType := DB, common.MainDatabaseType()
	dsn := filepath.ToSlash(filepath.Join(t.TempDir(), "invoice.db")) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(4)
	DB = db
	common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	t.Cleanup(func() {
		DB = previousDB
		common.SetMainDatabaseType(previousType)
		_ = sqlDB.Close()
	})
	require.NoError(t, db.AutoMigrate(&User{}, &TopUp{}, &RealNameVerification{}, &AccountInvoiceFunding{}, &AccountInvoice{}, &AccountInvoiceAllocation{}, &AccountInvoiceDocument{}, &AccountInvoiceEmailDelivery{}, &AccountInvoiceAction{}))
}

func createAccountInvoiceTestUser(t *testing.T, name string, role int) (*User, *RealNameVerification) {
	t.Helper()
	user := &User{Username: name, Email: name + "@example.com", Role: role, AffCode: "test-" + strconv.Itoa(role), Status: common.UserStatusEnabled}
	require.NoError(t, DB.Create(user).Error)
	verification := &RealNameVerification{UserID: user.Id, Type: "personal", Status: "verified", PersonalNameCipher: "initial-name-cipher", VerifiedAt: common.GetTimestamp()}
	require.NoError(t, DB.Create(verification).Error)
	return user, verification
}

func createAccountInvoiceTestTopUp(t *testing.T, userID int, tradeNo string) *TopUp {
	t.Helper()
	order := &TopUp{UserId: userID, TradeNo: tradeNo, Amount: 1000, Money: 950, PaymentMethod: "alipay", PaymentProvider: PaymentProviderEpay, Status: common.TopUpStatusSuccess}
	require.NoError(t, DB.Create(order).Error)
	return order
}

func verifyAccountInvoiceTestTopUp(t *testing.T, order *TopUp, adminID int, amount, paidAt int64, reference string) *AccountInvoiceFunding {
	t.Helper()
	funding, err := VerifyAccountInvoicePayment(order.UserId, adminID, AccountInvoiceReconcileInput{
		TopUpID: order.Id, PaidFen: amount, PaidAt: paidAt, EvidenceReference: reference, Note: "Gateway receipt checked",
	})
	require.NoError(t, err)
	return funding
}

func accountInvoiceTestApplication(verification *RealNameVerification, key string, amount int64) AccountInvoiceCreateInput {
	return AccountInvoiceCreateInput{RequestKey: key, RequestDigest: "profile-digest", ProfileCipher: "encrypted-invoice-profile", VerificationFingerprint: AccountInvoiceVerificationFingerprint(verification), AmountFen: amount}
}

func accountInvoiceTestBalance(t *testing.T, userID int) AccountInvoiceBalance {
	t.Helper()
	balance, err := GetAccountInvoiceBalance(userID)
	require.NoError(t, err)
	return balance
}

func TestAccountInvoiceAllocationAndApplicationStates(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	later := createAccountInvoiceTestTopUp(t, user.Id, "later")
	earlier := createAccountInvoiceTestTopUp(t, user.Id, "earlier")
	now := common.GetTimestamp()
	verifyAccountInvoiceTestTopUp(t, later, admin.Id, 95000, now, "provider-later")
	verifyAccountInvoiceTestTopUp(t, earlier, admin.Id, 5000, now-1, "provider-earlier")
	input := accountInvoiceTestApplication(verification, "application", 6000)
	invoice, err := CreateAccountInvoice(user.Id, input)
	require.NoError(t, err)
	replay, err := CreateAccountInvoice(user.Id, input)
	require.NoError(t, err)
	require.Equal(t, invoice.ID, replay.ID)
	conflicting := input
	conflicting.AmountFen++
	_, err = CreateAccountInvoice(user.Id, conflicting)
	require.ErrorIs(t, err, ErrAccountInvoiceConflict)
	detail, err := GetAccountInvoiceDetails(invoice.ID, 0)
	require.NoError(t, err)
	require.Len(t, detail.Allocations, 2)
	require.Equal(t, earlier.Id, detail.Allocations[0].TopUpID)
	require.EqualValues(t, 5000, detail.Allocations[0].AmountFen)
	require.Equal(t, later.Id, detail.Allocations[1].TopUpID)
	require.EqualValues(t, 1000, detail.Allocations[1].AmountFen)
	require.Len(t, detail.Actions, 1)
	require.Equal(t, "create", detail.Actions[0].Action)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 100000, ReservedFen: 6000, AvailableFen: 94000}, accountInvoiceTestBalance(t, user.Id))

	returnForInfo := AccountInvoiceUpdateInput{Action: AccountInvoiceActionRequestInfo, ExpectedStatus: invoice.Status, ExpectedVersion: invoice.Version, Note: "Review the delivery email"}
	returned, err := UpdateAccountInvoice(invoice.ID, admin.Id, true, returnForInfo)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceStatusNeedsInfo, returned.Status)
	require.EqualValues(t, 6000, accountInvoiceTestBalance(t, user.Id).ReservedFen)
	_, err = UpdateAccountInvoice(invoice.ID, admin.Id, true, returnForInfo)
	require.ErrorIs(t, err, ErrAccountInvoiceState)
	resubmit := AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionResubmit, ExpectedStatus: returned.Status, ExpectedVersion: returned.Version,
		RequestKey: "updated-application", RequestDigest: "updated-profile-digest", ProfileCipher: "encrypted-updated-profile", VerificationFingerprint: input.VerificationFingerprint,
	}
	verification.PersonalNameCipher = "new-name-cipher"
	require.NoError(t, DB.Save(verification).Error)
	_, err = UpdateAccountInvoice(invoice.ID, user.Id, false, resubmit)
	require.ErrorIs(t, err, ErrAccountInvoiceVerification)
	resubmit.VerificationFingerprint = AccountInvoiceVerificationFingerprint(verification)
	require.NoError(t, DB.Model(user).UpdateColumn("email", "Invalid <customer@example.com>").Error)
	_, err = UpdateAccountInvoice(invoice.ID, user.Id, false, resubmit)
	require.ErrorIs(t, err, ErrAccountInvoiceEmailRequired)
	unchanged, err := GetAccountInvoiceDetails(invoice.ID, 0)
	require.NoError(t, err)
	require.Equal(t, *returned, unchanged.AccountInvoice)
	require.Len(t, unchanged.Actions, 2)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 100000, ReservedFen: 6000, AvailableFen: 94000}, accountInvoiceTestBalance(t, user.Id))
	require.NoError(t, DB.Model(user).UpdateColumn("email", "customer@example.com").Error)
	resubmitted, err := UpdateAccountInvoice(invoice.ID, user.Id, false, resubmit)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceStatusPending, resubmitted.Status)
	require.NoError(t, DB.Model(user).UpdateColumn("email", "").Error)
	replayed, err := UpdateAccountInvoice(invoice.ID, user.Id, false, resubmit)
	require.NoError(t, err)
	require.Equal(t, resubmitted.Version, replayed.Version)
	_, err = UpdateAccountInvoice(invoice.ID, user.Id, false, AccountInvoiceUpdateInput{Action: AccountInvoiceActionCancel, ExpectedStatus: resubmitted.Status, ExpectedVersion: resubmitted.Version})
	require.NoError(t, err)
	require.EqualValues(t, 100000, accountInvoiceTestBalance(t, user.Id).AvailableFen)

	require.NoError(t, DB.Model(user).UpdateColumn("email", "customer@example.com").Error)
	second, err := CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, "rejected-application", 100000))
	require.NoError(t, err)
	_, err = UpdateAccountInvoice(second.ID, admin.Id, true, AccountInvoiceUpdateInput{Action: AccountInvoiceActionReject, ExpectedStatus: second.Status, ExpectedVersion: second.Version, Note: "Duplicate submitted to finance"})
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 100000, AvailableFen: 100000}, accountInvoiceTestBalance(t, user.Id))
}

func TestAccountInvoiceConcurrentRequestsCannotOverreserve(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	order := createAccountInvoiceTestTopUp(t, user.Id, "top-up")
	verifyAccountInvoiceTestTopUp(t, order, admin.Id, 95000, common.GetTimestamp(), "paid-order")
	start := make(chan struct{})
	results := make([]error, 2)
	var wait sync.WaitGroup
	for i, key := range []string{"first-request", "second-request"} {
		wait.Go(func() {
			<-start
			_, results[i] = CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, key, 60000))
		})
	}
	close(start)
	wait.Wait()
	var completed, insufficient int
	for _, err := range results {
		if err == nil {
			completed++
		} else {
			require.ErrorIs(t, err, ErrAccountInvoiceInsufficient)
			insufficient++
		}
	}
	require.Equal(t, 1, completed)
	require.Equal(t, 1, insufficient)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 95000, ReservedFen: 60000, AvailableFen: 35000}, accountInvoiceTestBalance(t, user.Id))
}

func TestAccountInvoiceRefundAndHistoricalCreditNote(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	first := createAccountInvoiceTestTopUp(t, user.Id, "first-topup")
	second := createAccountInvoiceTestTopUp(t, user.Id, "second-topup")
	now := common.GetTimestamp()
	verifyAccountInvoiceTestTopUp(t, first, admin.Id, 10000, now-1, "first-payment")
	verifyAccountInvoiceTestTopUp(t, second, admin.Id, 10000, now, "second-payment")
	history := AccountInvoiceHistoryInput{RequestKey: "old-invoice", AmountFen: 10000, IssuedAt: now, InvoiceNumber: "FIN-001", Note: "Recorded from finance archive"}
	issued, err := RegisterHistoricalAccountInvoice(user.Id, admin.Id, history)
	require.NoError(t, err)
	require.True(t, issued.Historical)
	require.Equal(t, AccountInvoiceStatusIssued, issued.Status)
	replayed, err := RegisterHistoricalAccountInvoice(user.Id, admin.Id, history)
	require.NoError(t, err)
	require.Equal(t, issued.ID, replayed.ID)
	history.RequestKey = "different-request"
	history.InvoiceNumber = "fin-001"
	_, err = RegisterHistoricalAccountInvoice(user.Id, admin.Id, history)
	require.ErrorIs(t, err, ErrAccountInvoiceConflict)

	refund := AccountInvoiceRefundInput{TopUpID: first.Id, AmountFen: 8000, EvidenceReference: "refund-1", Note: "Refund receipt checked"}
	for range 2 {
		funding, err := RecordAccountInvoiceRefund(user.Id, admin.Id, refund)
		require.NoError(t, err)
		require.EqualValues(t, 8000, funding.RefundedFen)
	}
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 20000, RefundedFen: 8000, IssuedFen: 10000, AvailableFen: 2000, AdjustmentFen: 8000}, accountInvoiceTestBalance(t, user.Id))
	_, err = CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, "above-account-limit", 2001))
	require.ErrorIs(t, err, ErrAccountInvoiceInsufficient)
	credit := AccountInvoiceRedLetterInput{AmountFen: 8000, EvidenceReference: "credit-note-1"}
	for range 2 {
		redLettered, err := RecordAccountInvoiceRedLetter(issued.ID, admin.Id, credit)
		require.NoError(t, err)
		require.EqualValues(t, 8000, redLettered.RedLetteredFen)
	}
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 20000, RefundedFen: 8000, IssuedFen: 2000, AvailableFen: 10000}, accountInvoiceTestBalance(t, user.Id))

	application, err := CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, "pending-for-refund", 6000))
	require.NoError(t, err)
	processing, err := UpdateAccountInvoice(application.ID, admin.Id, true, AccountInvoiceUpdateInput{Action: AccountInvoiceActionStartProcessing, ExpectedStatus: application.Status, ExpectedVersion: application.Version})
	require.NoError(t, err)
	_, err = RecordAccountInvoiceRefund(user.Id, admin.Id, AccountInvoiceRefundInput{TopUpID: second.Id, AmountFen: 5000, EvidenceReference: "refund-2", Note: refund.Note})
	require.NoError(t, err)
	_, err = UpdateAccountInvoice(application.ID, admin.Id, true, AccountInvoiceUpdateInput{Action: AccountInvoiceActionIssue, ExpectedStatus: processing.Status, ExpectedVersion: processing.Version, InvoiceNumber: "FIN-002", Document: []byte("%PDF-1.7\n%%EOF\n")})
	require.ErrorIs(t, err, ErrAccountInvoiceRefundConflict)
	_, err = GetAccountInvoiceDocument(application.ID, user.Id)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestAccountInvoiceIssuanceChecksRefundsAcrossPayments(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	first := createAccountInvoiceTestTopUp(t, user.Id, "first-topup")
	second := createAccountInvoiceTestTopUp(t, user.Id, "second-topup")
	const amount = 10000
	now := common.GetTimestamp()
	verifyAccountInvoiceTestTopUp(t, first, admin.Id, amount, now-1, "first-payment")
	verifyAccountInvoiceTestTopUp(t, second, admin.Id, amount, now, "second-payment")
	historical, err := RegisterHistoricalAccountInvoice(user.Id, admin.Id, AccountInvoiceHistoryInput{
		RequestKey: "historical-invoice", AmountFen: amount, IssuedAt: now, InvoiceNumber: "FIN-001", Note: "Recorded from finance archive",
	})
	require.NoError(t, err)
	application, err := CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, "new-application", amount))
	require.NoError(t, err)
	processing, err := UpdateAccountInvoice(application.ID, admin.Id, true, AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionStartProcessing, ExpectedStatus: application.Status, ExpectedVersion: application.Version,
	})
	require.NoError(t, err)
	_, err = RecordAccountInvoiceRefund(user.Id, admin.Id, AccountInvoiceRefundInput{
		TopUpID: first.Id, AmountFen: amount, EvidenceReference: "refund-first-payment", Note: "Refund receipt checked",
	})
	require.NoError(t, err)

	issue := AccountInvoiceUpdateInput{
		Action: AccountInvoiceActionIssue, ExpectedStatus: processing.Status, ExpectedVersion: processing.Version,
		InvoiceNumber: "FIN-002", Document: []byte("%PDF-1.7\n%%EOF\n"),
	}
	_, err = UpdateAccountInvoice(application.ID, admin.Id, true, issue)
	require.ErrorIs(t, err, ErrAccountInvoiceRefundConflict)
	details, err := GetAccountInvoiceDetails(application.ID, user.Id)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceStatusProcessing, details.Status)
	require.Equal(t, processing.Version, details.Version)
	_, err = GetAccountInvoiceDocument(application.ID, user.Id)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)

	_, err = RecordAccountInvoiceRedLetter(historical.ID, admin.Id, AccountInvoiceRedLetterInput{
		AmountFen: amount, EvidenceReference: "credit-note-first-payment",
	})
	require.NoError(t, err)
	issued, err := UpdateAccountInvoice(application.ID, admin.Id, true, issue)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceStatusIssued, issued.Status)
	pdf, err := GetAccountInvoiceDocument(issued.ID, user.Id)
	require.NoError(t, err)
	require.Equal(t, issue.Document, pdf)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 2 * amount, RefundedFen: amount, IssuedFen: amount}, accountInvoiceTestBalance(t, user.Id))
}

func TestAccountInvoiceVerifiedPaymentCanAcceptMatchingCallback(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, _ := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, _ := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	order := createAccountInvoiceTestTopUp(t, user.Id, "customer-topup")
	order.InvoiceCheckoutFen = 95000
	order.CompleteTime = common.GetTimestamp()
	require.NoError(t, DB.Save(order).Error)

	const receipt = "verified-provider-receipt"
	funding := verifyAccountInvoiceTestTopUp(t, order, admin.Id, order.InvoiceCheckoutFen, order.CompleteTime-1, receipt)
	require.Equal(t, accountInvoiceFundingManual, funding.Source)
	require.NoError(t, DB.Transaction(func(tx *gorm.DB) error {
		return RecordEpayAccountInvoiceFundingTx(tx, order, order.InvoiceCheckoutFen, receipt)
	}))

	var ledger []AccountInvoiceFunding
	require.NoError(t, DB.Find(&ledger).Error)
	require.Equal(t, []AccountInvoiceFunding{*funding}, ledger)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 95000, AvailableFen: 95000}, accountInvoiceTestBalance(t, user.Id))
}

func TestAccountInvoicePaymentConflictAndDocumentScope(t *testing.T) {
	setupAccountInvoiceTest(t)
	user, verification := createAccountInvoiceTestUser(t, "customer", common.RoleCommonUser)
	admin, adminVerification := createAccountInvoiceTestUser(t, "billing-admin", common.RoleAdminUser)
	order := createAccountInvoiceTestTopUp(t, user.Id, "customer-topup")
	otherOrder := createAccountInvoiceTestTopUp(t, admin.Id, "admin-topup")
	now := common.GetTimestamp()
	first := verifyAccountInvoiceTestTopUp(t, order, admin.Id, 95000, now, "shared-evidence")
	replayed := verifyAccountInvoiceTestTopUp(t, order, admin.Id, 95000, now, "shared-evidence")
	require.Equal(t, first.ID, replayed.ID)
	_, err := VerifyAccountInvoicePayment(admin.Id, admin.Id, AccountInvoiceReconcileInput{TopUpID: otherOrder.Id, PaidFen: 95000, PaidAt: now, EvidenceReference: "shared-evidence", Note: "Matched payment"})
	require.ErrorIs(t, err, ErrAccountInvoiceConflict)
	require.Zero(t, accountInvoiceTestBalance(t, admin.Id).VerifiedPaidFen)
	verifyAccountInvoiceTestTopUp(t, otherOrder, admin.Id, 95000, now, "admin-evidence")
	_, err = CreateAccountInvoice(admin.Id, accountInvoiceTestApplication(adminVerification, "admin-request", 95000))
	require.NoError(t, err)
	application, err := CreateAccountInvoice(user.Id, accountInvoiceTestApplication(verification, "customer-request", 95000))
	require.NoError(t, err)
	rows, total, err := ListAccountInvoices(AccountInvoiceListFilter{TargetRoleBelow: common.RoleAdminUser, Limit: 10})
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, rows, 1)
	require.Equal(t, application.ID, rows[0].ID)
	owner, err := GetAccountInvoiceOwnerID(application.ID)
	require.NoError(t, err)
	require.Equal(t, user.Id, owner)
	_, err = GetAccountInvoiceDetails(application.ID, admin.Id)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)

	processing, err := UpdateAccountInvoice(application.ID, admin.Id, true, AccountInvoiceUpdateInput{Action: AccountInvoiceActionStartProcessing, ExpectedStatus: application.Status, ExpectedVersion: application.Version})
	require.NoError(t, err)
	issue := AccountInvoiceUpdateInput{Action: AccountInvoiceActionIssue, ExpectedStatus: processing.Status, ExpectedVersion: processing.Version, InvoiceNumber: "FIN-003", Document: []byte("%PDF-1.7\nmissing trailer")}
	_, err = UpdateAccountInvoice(application.ID, admin.Id, true, issue)
	require.ErrorIs(t, err, ErrAccountInvoiceInvalid)
	issue.Document = []byte("%PDF-1.7\n%%EOF\n")
	issued, err := UpdateAccountInvoice(application.ID, admin.Id, true, issue)
	require.NoError(t, err)
	require.Equal(t, AccountInvoiceStatusIssued, issued.Status)
	require.Equal(t, AccountInvoiceBalance{VerifiedPaidFen: 95000, IssuedFen: 95000}, accountInvoiceTestBalance(t, user.Id))
	for _, ownerID := range []int{user.Id, 0} {
		pdf, err := GetAccountInvoiceDocument(issued.ID, ownerID)
		require.NoError(t, err)
		require.Equal(t, issue.Document, pdf)
	}
	_, err = GetAccountInvoiceDocument(issued.ID, admin.Id)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
