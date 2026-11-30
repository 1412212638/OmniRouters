package controller

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type passwordResetResponse struct {
	Success bool   `json:"success"`
	Data    string `json:"data"`
}

type resetMailTransport func(*http.Request) (*http.Response, error)

func (f resetMailTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPasswordResetUsesStoredEmailAndSingleUseToken(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, db.AutoMigrate(&model.User{}))
	const address = "reader+tag@example.test"
	previousDB, previousRedis := model.DB, common.RedisEnabled
	previousTransport, previousServer := http.DefaultTransport, system_setting.ServerAddress
	previousTemplate := common.PasswordResetContentTemplate
	model.DB, common.RedisEnabled = db, false
	system_setting.ServerAddress, common.PasswordResetContentTemplate = "https://gateway.example/", "{{link}}"
	common.OptionMapRWMutex.Lock()
	previousOptions := common.OptionMap
	common.OptionMap = map[string]string{"EmailProvider": "resend", "ResendApiKey": "test-key", "ResendFrom": "sender@example.test"}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		model.DB, common.RedisEnabled = previousDB, previousRedis
		http.DefaultTransport, system_setting.ServerAddress = previousTransport, previousServer
		common.PasswordResetContentTemplate = previousTemplate
		common.OptionMapRWMutex.Lock()
		common.OptionMap = previousOptions
		common.OptionMapRWMutex.Unlock()
		common.DeleteKey(address, common.PasswordResetPurpose)
	})

	user := model.User{Username: "reader", Password: "old", Email: "Reader+Tag@Example.Test", Status: common.UserStatusEnabled, AuthVersion: 1, AffCode: "reader"}
	require.NoError(t, db.Create(&user).Error)
	var deliveries int
	var issuedToken, replacement string
	var failDelivery bool
	http.DefaultTransport = resetMailTransport(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		var mail struct {
			To   []string `json:"to"`
			HTML string   `json:"html"`
		}
		require.NoError(t, common.DecodeJson(r.Body, &mail))
		require.Equal(t, []string{user.Email}, mail.To)
		link, err := url.Parse(mail.HTML)
		require.NoError(t, err)
		require.Equal(t, "/user/reset", link.Path)
		require.Equal(t, address, link.Query().Get("email"))
		issuedToken = link.Query().Get("token")
		require.NotEmpty(t, issuedToken)
		deliveries++
		if replacement != "" {
			common.RegisterVerificationCodeWithKey(address, replacement, common.PasswordResetPurpose)
		}
		if failDelivery {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"id":"test-delivery"}`))}, nil
	})

	router := gin.New()
	router.GET("/api/reset_password", SendPasswordResetEmail)
	router.POST("/api/user/reset", ResetPassword)
	requestLink := func(email string) string {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/reset_password?email="+url.QueryEscape(email), nil))
		require.Equal(t, http.StatusOK, w.Code)
		var response passwordResetResponse
		require.NoError(t, common.Unmarshal(w.Body.Bytes(), &response))
		require.True(t, response.Success)
		return w.Body.String()
	}
	redeem := func(email, token string) passwordResetResponse {
		t.Helper()
		body, err := common.Marshal(PasswordResetRequest{Email: email, Token: token})
		require.NoError(t, err)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/user/reset", bytes.NewReader(body)))
		require.Equal(t, http.StatusOK, w.Code)
		var response passwordResetResponse
		require.NoError(t, common.Unmarshal(w.Body.Bytes(), &response))
		return response
	}

	genericResponse := requestLink("unregistered@example.test")
	require.Zero(t, deliveries)
	require.Equal(t, genericResponse, requestLink(strings.ToUpper(address)))
	require.Equal(t, 1, deliveries)
	require.False(t, redeem("other@example.test", issuedToken).Success)
	result := redeem(user.Email, issuedToken)
	require.True(t, result.Success)
	var updated model.User
	require.NoError(t, db.First(&updated, user.Id).Error)
	require.True(t, common.ValidatePasswordAndHash(result.Data, updated.Password))
	require.Equal(t, int64(2), updated.AuthVersion)
	require.False(t, redeem(address, issuedToken).Success)

	failDelivery = true
	require.Equal(t, genericResponse, requestLink(address))
	require.Equal(t, 2, deliveries)
	require.False(t, common.VerifyCodeWithKey(address, issuedToken, common.PasswordResetPurpose))
	replacement = common.GenerateVerificationCode(0)
	require.Equal(t, genericResponse, requestLink(address))
	require.Equal(t, 3, deliveries)
	require.True(t, common.VerifyCodeWithKey(address, replacement, common.PasswordResetPurpose))

	require.NoError(t, db.Create(&model.User{Username: "another-reader", Email: address, AffCode: "other"}).Error)
	require.Equal(t, genericResponse, requestLink(address))
	require.Equal(t, 3, deliveries)
	require.False(t, redeem(address, replacement).Success)
}
