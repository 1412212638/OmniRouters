package controller

import (
	"bytes"
	"context"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPhoneAccountLifecycle(t *testing.T) {
	require.NoError(t, i18n.Init())
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	previousDB, logs, opts, sender, generate, register, redis := model.DB, model.LOG_DB, common.OptionMap, sendAccountSMS, constant.GenerateDefaultToken, common.RegisterEnabled, common.RedisEnabled
	defer func() {
		model.DB, model.LOG_DB, common.OptionMap, sendAccountSMS, constant.GenerateDefaultToken, common.RegisterEnabled, common.RedisEnabled = previousDB, logs, opts, sender, generate, register, redis
		sqlDB.Close()
	}()
	model.DB, model.LOG_DB, constant.GenerateDefaultToken, common.RegisterEnabled, common.RedisEnabled = db, db, false, true, false
	t.Setenv("TENCENTCLOUD_SECRET_ID", "fixture")
	t.Setenv("TENCENTCLOUD_SECRET_KEY", "fixture")
	common.OptionMap = map[string]string{common.SMSOption: `{"enabled":true,"region":"ap-guangzhou","app_id":"123","sign":"test","daily_limit":100,"templates":{"bind":"1","reset":"2","old":"3","login":"4","register":"5"}}`}
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.SMSVerification{}, &model.WalletFundingEntry{}, &model.AuditLog{}, &model.Log{}, &model.UserSession{}, &model.TwoFA{}))
	capture := map[string]model.PhoneProof{}
	sendAccountSMS = func(_ context.Context, _ common.SMSSettings, p model.PhoneProof) error {
		capture[p.Purpose] = p
		return nil
	}
	userID := 0
	engine := gin.New()
	engine.Use(sessions.Sessions("test", cookie.NewStore([]byte("fixture-cookie-secret"))))
	for _, private := range []bool{false, true} {
		group := engine.Group("/public")
		if private {
			group = engine.Group("/private")
			group.Use(func(c *gin.Context) {
				c.Set("id", userID)
				var actor model.User
				require.NoError(t, db.First(&actor, userID).Error)
				c.Set("auth_identity", service.AuthIdentity{UserID: userID, SessionID: "fixture-sid", UserAuthVersion: actor.AuthVersion})
			})
		}
		group.POST("/:purpose/code", PhoneAccountAction(private, true))
		group.POST("/:purpose", PhoneAccountAction(private, false))
	}
	post := func(path string, r smsAccountRequest, ok bool) string {
		b, err := common.Marshal(r)
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest("POST", path, bytes.NewReader(b)))
		var result struct {
			Success bool
			Message string
		}
		require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &result))
		require.Equal(t, ok, result.Success, path+" "+result.Message)
		return rec.Body.String()
	}
	// Move only cooldown deadlines into the past between independent actions.
	cooldown := func(phone string) {
		slot := common.GenerateHMAC("sms/limit/cooldown/" + model.NormalizePhone(phone))
		require.NoError(t, db.Where("slot = ?", slot).Delete(&model.SMSVerification{}).Error)
	}
	r := smsAccountRequest{Phone: "13800000001", Password: "fixture-password"}
	common.RegisterEnabled = false
	post("/public/register/code", r, false)
	common.RegisterEnabled = true
	post("/public/register/code", r, true)
	r.Code = capture["register"].Code
	post("/public/register/code", r, true)
	require.Equal(t, r.Code, capture["register"].Code)
	post("/public/register", r, true)
	post("/public/register", r, false)
	var user model.User
	require.NoError(t, db.Where("phone = ?", model.NormalizePhone(r.Phone)).First(&user).Error)
	require.NotContains(t, user.Username, r.Phone)
	require.NoError(t, db.Create(&model.TwoFA{UserId: user.Id, Secret: "test", IsEnabled: true}).Error)
	cooldown(r.Phone)
	post("/public/login/code", r, true)
	r.Code = capture["login"].Code
	post("/public/reset", r, false)
	require.Contains(t, post("/public/login", r, true), "require_2fa")
	post("/public/login", r, false)
	cooldown(r.Phone)
	post("/public/reset/code", r, true)
	r.Code = capture["reset"].Code
	r.Password = "new-test-password"
	post("/public/reset", r, true)
	post("/public/reset", r, false)
	var after model.User
	require.NoError(t, db.First(&after, user.Id).Error)
	require.Greater(t, after.AuthVersion, user.AuthVersion)
	require.True(t, common.ValidatePasswordAndHash(r.Password, after.Password))
	legacy := model.User{Username: "legacy", Password: "placeholder", Status: common.UserStatusEnabled}
	require.NoError(t, db.Create(&legacy).Error)
	userID = legacy.Id
	r = smsAccountRequest{Phone: "13800000002"}
	post("/private/bind/code", r, false)
	require.NoError(t, db.Create(&model.UserSession{SID: "fixture-sid", UserID: userID, CreatedAt: time.Now().Unix()}).Error)
	post("/private/bind/code", r, true)
	r.Code = capture["bind"].Code
	post("/private/bind", r, true)
	old := r.Phone
	cooldown(old)
	r.Phone = "13800000003"
	post("/private/old/code", r, true)
	require.Equal(t, model.NormalizePhone(old), capture["old"].Phone)
	post("/private/bind/code", r, true)
	r.Code = capture["bind"].Code
	post("/private/bind", r, false)
	r.OldCode = capture["old"].Code
	post("/private/bind", r, true)
	post("/private/bind", r, false)
	require.NoError(t, db.First(&after, "username = ?", user.Username).Error)
	var bound model.User
	require.NoError(t, db.First(&bound, userID).Error)
	require.Equal(t, "138****0003", model.MaskPhone(bound.Phone))
	// Existing numeric usernames continue to work alongside an explicit phone login.
	numeric := model.User{Username: r.Phone, Password: "legacy-password", Status: common.UserStatusEnabled}
	require.NoError(t, numeric.Insert(0))
	typed := model.User{Username: r.Phone, Password: "legacy-password"}
	require.NoError(t, typed.ValidateAndFill())
	require.Equal(t, numeric.Id, typed.Id)
	hash, err := common.Password2Hash("mobile-password")
	require.NoError(t, err)
	require.NoError(t, db.Model(&bound).UpdateColumn("password", hash).Error)
	typed = model.User{Username: r.Phone, Password: "mobile-password"}
	require.NoError(t, typed.ValidateLogin(true))
	require.Equal(t, bound.Id, typed.Id)
	p := model.PhoneProof{Purpose: "login", Phone: "+8613800000004", Scope: "fixture"}
	issued, err := model.IssuePhoneProof(p, "fixture-ip", 100)
	require.NoError(t, err)
	noOp := func(*gorm.DB) error { return nil }
	bad := issued
	bad.Code = "invalid"
	for range 5 {
		require.ErrorIs(t, model.UsePhoneProofs([]model.PhoneProof{bad}, noOp), model.ErrPhoneCode)
	}
	require.ErrorIs(t, model.UsePhoneProofs([]model.PhoneProof{issued}, noOp), model.ErrPhoneCode)
	p.Phone = "+8613800000005"
	issued, err = model.IssuePhoneProof(p, "fixture-ip", 100)
	require.NoError(t, err)
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- model.UsePhoneProofs([]model.PhoneProof{issued}, noOp) }()
	}
	first, second := <-results, <-results
	require.NotEqual(t, first == nil, second == nil)
	p.Phone = "+8613800000006"
	_, err = model.IssuePhoneProof(p, "fixture-ip", 1)
	require.ErrorIs(t, err, model.ErrPhoneLimit)
}

func TestPhoneSettingsWithoutEnvironment(t *testing.T) {
	for _, name := range []string{"TENCENTCLOUD_SECRET_ID", "TENCENTCLOUD_SECRET_KEY", "TENCENTCLOUD_SESSION_TOKEN", "CRYPTO_SECRET", "SESSION_SECRET"} {
		t.Setenv(name, "")
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	conn, err := db.DB()
	require.NoError(t, err)
	conn.SetMaxOpenConns(1)
	defer conn.Close()
	priorDB, priorLogDB, priorOptions, priorCrypto := model.DB, model.LOG_DB, common.OptionMap, common.CryptoSecret
	priorRedis := common.RedisEnabled
	common.RedisEnabled = false
	defer func() { common.RedisEnabled = priorRedis }()
	defer func() {
		model.DB, model.LOG_DB, common.OptionMap, common.CryptoSecret = priorDB, priorLogDB, priorOptions, priorCrypto
	}()
	model.DB, model.LOG_DB, common.OptionMap = db, db, map[string]string{}
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.AuditLog{}, &model.User{}, &model.Log{}))
	actor := model.User{Username: "sms-admin", Role: common.RoleRootUser}
	require.NoError(t, db.Create(&actor).Error)
	cfg := common.SMSSettings{Enabled: true, AppID: "123", Sign: "test", Region: "ap-guangzhou", DailyLimit: 50, Templates: map[string]string{"login": "1", "register": "2", "reset": "3", "old": "4", "bind": "5"}}
	raw, err := common.Marshal(cfg)
	require.NoError(t, err)
	request := func(id, key string, ok bool) {
		req := OptionUpdateRequest{Key: common.SMSOption, Value: string(raw), SMSSecretID: id, SMSSecretKey: key}
		payload, err := common.Marshal(req)
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest("PUT", "/api/option/", bytes.NewReader(payload))
		c.Set("id", actor.Id)
		UpdateOption(c)
		var result struct{ Success bool }
		require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &result))
		require.Equal(t, ok, result.Success)
	}
	request("", "", false)
	request("partial", "", false)
	request("fixture-private-id", "fixture-private-key", true)
	require.True(t, common.SMSSettingsReady(common.OptionMap[common.SMSOption]))
	settings := common.CurrentSMSSettings()
	require.Equal(t, "fixture-private-key", settings.Credentials.Key)
	require.Equal(t, "fixture-private-id", settings.Credentials.ID)
	proofDigest := common.SMSProofHMAC("example code")
	common.CryptoSecret = "different-process-random-secret"
	common.OptionMap = map[string]string{}
	// Fresh-process option initialization reloads only shared persisted data.
	model.InitOptionMap()
	require.Equal(t, proofDigest, common.SMSProofHMAC("example code"))
	require.Equal(t, settings.Credentials, common.CurrentSMSSettings().Credentials)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/api/option/", nil)
	GetOptions(c)
	for _, hidden := range []string{"fixture-private", common.SMSKeyOption, common.SMSCredentialOption, common.OptionMap[common.SMSKeyOption], common.OptionMap[common.SMSCredentialOption]} {
		require.NotContains(t, rec.Body.String(), hidden)
	}
	require.Contains(t, rec.Body.String(), common.SMSConfiguredOption)
	request("rotated-id", "rotated-key", true)
	cfg.Enabled = false
	raw, err = common.Marshal(cfg)
	require.NoError(t, err)
	request("", "", true)
	require.False(t, common.CurrentSMSSettings().Enabled)
	require.Equal(t, "rotated-key", common.CurrentSMSSettings().Credentials.Key)
	cfg.Enabled = true
	raw, err = common.Marshal(cfg)
	require.NoError(t, err)
	request("", "", true)
	require.True(t, common.SMSConfigured(common.CurrentSMSSettings()))
}
