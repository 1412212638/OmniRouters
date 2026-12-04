package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoredResponsePollingSettlesReservationOnce(t *testing.T) {
	redis := common.RedisEnabled
	common.RedisEnabled = false
	t.Cleanup(func() { common.RedisEnabled = redis })
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	oldDB, oldLog := model.DB, model.LOG_DB
	model.DB, model.LOG_DB = db, db
	t.Cleanup(func() { model.DB, model.LOG_DB = oldDB, oldLog; sqlDB.Close() })
	require.NoError(t, db.AutoMigrate(&model.ResponseOrigin{}, &model.Channel{}, &model.User{}, &model.Token{}, &model.Log{}))
	user := model.User{Username: "pollowner", Quota: 999980, Status: common.UserStatusEnabled}
	require.NoError(t, db.Create(&user).Error)
	token := model.Token{UserId: user.Id, Key: "localtest", RemainQuota: 999980, Status: common.TokenStatusEnabled}
	require.NoError(t, db.Create(&token).Error)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/openai/v1/responses/resp_job", r.URL.Path)
		require.Equal(t, "preview", r.URL.Query().Get("api-version"))
		require.Equal(t, "upstream", r.Header.Get("api-key"))
		fmt.Fprint(w, `{"id":"resp_job","status":"completed","usage":{"input_tokens":30,"output_tokens":10,"total_tokens":40}}`)
	}))
	defer server.Close()
	ch := model.Channel{Type: constant.ChannelTypeAzure, Key: "upstream", BaseURL: &server.URL, Status: common.ChannelStatusEnabled}
	require.NoError(t, db.Create(&ch).Error)
	h := http.Header{}
	h.Set("api-key", ch.Key)
	row := model.ResponseOrigin{ResponseID: "resp_job", UserID: user.Id, TokenID: token.Id, ChannelID: ch.Id, ModelName: "sample", Credential: model.ResponseCredential(server.URL, ch.Key, ""), AccountScope: model.ResponseAccountScope(h)}
	info := relaycommon.RelayInfo{StartTime: time.Now(), FirstResponseTime: time.Now(), RequestId: "job_request", ChannelMeta: &relaycommon.ChannelMeta{ChannelId: ch.Id, UpstreamModelName: "sample"}, FinalPreConsumedQuota: 20, BillingSource: service.BillingSourceWallet, PriceData: types.PriceData{ModelRatio: 1, CompletionRatio: 1, GroupRatioInfo: types.GroupRatioInfo{GroupRatio: 1}}}
	require.NoError(t, service.PrepareResponseSettlement(&row, &info))
	row.NextPoll = 0
	require.NoError(t, model.SaveResponseOrigin(&row))
	engine := gin.New()
	pollStoredResponses(engine)
	require.NoError(t, db.First(&row).Error)
	require.Equal(t, "settled", row.BillingState)
	require.Empty(t, row.BillingSnapshot)
	pollStoredResponses(engine)
	quota, err := model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, 999960, quota)
	require.NoError(t, db.First(&token).Error)
	require.Equal(t, 999960, token.RemainQuota)
	row.ResponseID = "resp_expired"
	row.CreatedAt = time.Now().Add(-25 * time.Hour).Unix()
	require.NoError(t, service.PrepareResponseSettlement(&row, &info))
	row.NextPoll = 0
	require.NoError(t, model.SaveResponseOrigin(&row))
	pollStoredResponses(engine)
	require.NoError(t, db.First(&row).Error)
	require.Equal(t, "review", row.BillingState)
	require.Contains(t, row.ReviewReason, "reservation released")
	pollStoredResponses(engine)
	quota, err = model.GetUserQuota(user.Id, true)
	require.NoError(t, err)
	require.Equal(t, 999980, quota)
}
