package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestAccountInvoiceEmailRequiresExplicitSiteAddress(t *testing.T) {
	t.Setenv("ACCOUNT_INVOICING_MODE", "enabled")
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	originalDB := model.DB
	model.DB = db
	t.Cleanup(func() {
		model.DB = originalDB
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.AccountInvoice{}))

	user := model.User{Username: "invoice-customer", Email: "customer@example.test", Status: common.UserStatusEnabled}
	require.NoError(t, db.Create(&user).Error)
	invoice := model.AccountInvoice{UserID: user.Id, Status: model.AccountInvoiceStatusIssued, AmountFen: 900, HasDocument: true}
	require.NoError(t, db.Create(&invoice).Error)

	common.OptionMapRWMutex.Lock()
	originalOptions := common.OptionMap
	originalServerAddress := system_setting.ServerAddress
	common.OptionMap = map[string]string{"ServerAddress": ""}
	system_setting.ServerAddress = "http://localhost:3000"
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		defer common.OptionMapRWMutex.Unlock()
		common.OptionMap = originalOptions
		system_setting.ServerAddress = originalServerAddress
	})

	ctx := context.Background()
	require.Equal(t, model.AccountInvoiceEmailSiteURLInvalid, sendAccountInvoiceEmail(ctx, invoice.ID, func(context.Context, string, string, string) error {
		t.Fatal("attempted invoice email with no explicit site address")
		return nil
	}))

	common.OptionMapRWMutex.Lock()
	common.OptionMap["ServerAddress"] = "https://billing.example.test/console/?auth=old#section"
	system_setting.ServerAddress = common.OptionMap["ServerAddress"]
	common.OptionMapRWMutex.Unlock()

	calls := 0
	require.Empty(t, sendAccountInvoiceEmail(ctx, invoice.ID, func(_ context.Context, subject, to, body string) error {
		calls++
		require.NotEmpty(t, subject)
		require.Equal(t, user.Email, to)
		require.Contains(t, body, fmt.Sprintf(`href="https://billing.example.test/console/account-invoices?invoice=%d"`, invoice.ID))
		return nil
	}))
	require.Equal(t, 1, calls)
}
