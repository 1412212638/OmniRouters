package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestPancakePollHistoricalTopUpsAndLateConfirmation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	conn, err := db.DB()
	require.NoError(t, err)
	conn.SetMaxOpenConns(1)
	oldDB, oldLog, redis := model.DB, model.LOG_DB, common.RedisEnabled
	mainType, logType := common.MainDatabaseType(), common.LogDatabaseType()
	t.Cleanup(func() {
		model.DB, model.LOG_DB, common.RedisEnabled = oldDB, oldLog, redis
		common.SetDatabaseTypes(mainType, logType)
		_ = conn.Close()
	})
	model.DB, model.LOG_DB, common.RedisEnabled = db, db, false
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}, &model.WalletFundingEntry{}, &model.Log{}))
	user := model.User{Id: 9, Username: "pancake-payer", Status: common.UserStatusEnabled}
	require.NoError(t, db.Create(&user).Error)
	now := time.Now()
	for _, ref := range []string{"paid", "canceled", "missing", "timeout", "other"} {
		method := model.PaymentMethodWaffoPancake
		if ref == "other" {
			method = model.PaymentMethodStripe
		}
		require.NoError(t, (&model.TopUp{UserId: user.Id, Amount: 10, Money: 10, TradeNo: ref, PaymentMethod: method, CreateTime: now.Add(-48 * time.Hour).Unix(), Status: common.TopUpStatusPending}).Insert())
	}
	query := func(_ context.Context, order *model.TopUp) (string, error) {
		switch order.TradeNo {
		case "paid":
			return common.TopUpStatusSuccess, nil
		case "canceled":
			return common.TopUpStatusExpired, nil
		case "missing":
			return common.TopUpStatusPending, nil
		case "timeout":
			return "", errors.New("unavailable")
		default:
			t.Fatalf("queried unrelated order %s", order.TradeNo)
			return "", nil
		}
	}
	summary, err := runPancakeOrderPoll(context.Background(), now, query)
	require.Error(t, err)
	require.Equal(t, epayPollSummary{Checked: 4, Paid: 1, Expired: 1, Errors: 1}, summary)
	summary, err = runPancakeOrderPoll(context.Background(), now, query)
	require.NoError(t, err)
	require.Zero(t, summary.Checked)
	canceled := model.GetTopUpByTradeNo("canceled")
	require.True(t, canceled.PancakeVerifiedExpiry)
	require.Equal(t, common.TopUpStatusExpired, canceled.Status)
	rows, _, err := model.GetUserTopUps(user.Id, &common.PageInfo{Page: 1, PageSize: 10})
	require.NoError(t, err)
	for _, row := range rows {
		require.Equal(t, row.TradeNo == "missing" || row.TradeNo == "timeout", row.PaymentUnderReview, row.TradeNo)
	}
	done, err := model.RechargeWaffoPancakeWithResult("canceled", "")
	require.NoError(t, err)
	require.False(t, done)
	done, err = model.RechargeWaffoPancakeWithResult("canceled", "")
	require.NoError(t, err)
	require.True(t, done)
	changed, err := model.ExpirePancakeOrder(context.Background(), canceled.Id)
	require.NoError(t, err)
	require.False(t, changed)
	require.NoError(t, db.First(&user, user.Id).Error)
	require.Equal(t, int(20*common.QuotaPerUnit), user.Quota)

	session := &model.TopUp{UserId: user.Id, Amount: 10, Money: 10, TradeNo: "session", PaymentProvider: model.PaymentProviderWaffoPancake, Status: common.TopUpStatusPending, PancakeStoreID: "store"}
	require.NoError(t, session.Insert())
	require.NoError(t, model.SavePancakeSession(session.Id, "cs-123", now.Unix()))
	require.NoError(t, model.ExpirePancakeSession(context.Background(), "another-store", "cs-123"))
	require.Equal(t, common.TopUpStatusPending, model.GetTopUpByTradeNo("session").Status)
	require.NoError(t, model.ExpirePancakeSession(context.Background(), "store", "cs-123"))
	require.Equal(t, common.TopUpStatusExpired, model.GetTopUpByTradeNo("session").Status)
}
