package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetStatusReturnsEffectiveOIDCDisplayName(t *testing.T) {
	settings := system_setting.GetOIDCSettings()
	originalDisplayName := settings.DisplayName
	originalOptionMap := common.OptionMap
	t.Cleanup(func() {
		settings.DisplayName = originalDisplayName
		common.OptionMap = originalOptionMap
	})
	common.OptionMap = map[string]string{}

	tests := []struct {
		name        string
		displayName string
		want        string
	}{
		{
			name:        "custom name is trimmed",
			displayName: "  Acme SSO  ",
			want:        "Acme SSO",
		},
		{
			name:        "whitespace-only name falls back",
			displayName: "   ",
			want:        "OIDC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings.DisplayName = tt.displayName
			response := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(response)
			context.Request = httptest.NewRequest(http.MethodGet, "/api/status", nil)

			GetStatus(context)

			var payload struct {
				Success bool           `json:"success"`
				Data    map[string]any `json:"data"`
			}
			require.NoError(t, common.Unmarshal(response.Body.Bytes(), &payload))
			require.True(t, payload.Success)
			assert.Equal(t, tt.want, payload.Data["oidc_display_name"])
		})
	}
}

func TestGetStatusOmitsSensitiveSettingsForCommonUser(t *testing.T) {
	common.OptionMapRWMutex.Lock()
	previous := common.OptionMap
	common.OptionMap = map[string]string{
		"SidebarModulesAdmin": `{"chat":{"enabled":true,"image":false}}`,
		"HeaderNavModules":    "{\"pricing\":{\"enabled\":true}}",
	}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = previous
		common.OptionMapRWMutex.Unlock()
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("session", cookie.NewStore([]byte("status-test"))))
	router.GET("/login", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("id", 1)
		session.Set("role", common.RoleCommonUser)
		session.Set("status", common.UserStatusEnabled)
		require.NoError(t, session.Save())
		c.Status(http.StatusNoContent)
	})
	router.GET("/api/status", middleware.TryUserAuth(), GetStatus)

	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, httptest.NewRequest(http.MethodGet, "/login", nil))
	require.Equal(t, http.StatusNoContent, loginResponse.Code)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	for _, cookie := range loginResponse.Result().Cookies() {
		request.AddCookie(cookie)
	}
	router.ServeHTTP(response, request)

	var payload struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(response.Body.Bytes(), &payload))
	require.True(t, payload.Success)
	assert.Equal(t, `{"chat":{"enabled":true,"image":false}}`, payload.Data["SidebarModulesAdmin"])
	assert.Contains(t, payload.Data, "chats")
	assert.Contains(t, payload.Data, "server_address")
	assert.NotContains(t, payload.Data, "version")
	assert.Equal(t, "{\"pricing\":{\"enabled\":true}}", payload.Data["HeaderNavModules"])
}

func TestGetStatusOmitsSensitiveAnonymousSettings(t *testing.T) {
	common.OptionMapRWMutex.Lock()
	previous := common.OptionMap
	common.OptionMap = map[string]string{
		"SidebarModulesAdmin": `{"chat":{"enabled":true,"image":false}}`,
		"HeaderNavModules":    "{\"pricing\":{\"enabled\":true}}",
	}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = previous
		common.OptionMapRWMutex.Unlock()
	})

	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/status", nil)

	GetStatus(context)

	var payload struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(response.Body.Bytes(), &payload))
	require.True(t, payload.Success)
	assert.Equal(t, `{"chat":{"enabled":true,"image":false}}`, payload.Data["SidebarModulesAdmin"])
	assert.NotContains(t, payload.Data, "version")
	assert.NotContains(t, payload.Data, "start_time")
	assert.NotContains(t, payload.Data, "server_address")
	assert.NotContains(t, payload.Data, "chats")
	assert.NotContains(t, payload.Data, "stripe_unit_price")
	assert.NotContains(t, payload.Data, "passkey_origins")
	assert.Equal(t, "{\"pricing\":{\"enabled\":true}}", payload.Data["HeaderNavModules"])
}

func TestGetStatusDashboardChatPresets(t *testing.T) {
	originalChats, originalAddress := setting.Chats, system_setting.ServerAddress
	t.Cleanup(func() {
		setting.Chats, system_setting.ServerAddress = originalChats, originalAddress
	})
	setting.Chats = []map[string]string{{"Studio": "https://studio.example/#url={address}&key={key}"}}
	system_setting.ServerAddress = "https://gateway.example"

	for _, tc := range []struct {
		name                   string
		id, role, status       int
		wantPresets, wantAdmin bool
	}{
		{"authenticated dashboard", 1, common.RoleCommonUser, 0, true, false},
		{"disabled", 1, common.RoleCommonUser, common.UserStatusDisabled, false, false},
		{"id alone", 1, 0, 0, false, false},
		{"admin", 2, common.RoleAdminUser, common.UserStatusEnabled, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(response)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/api/status", nil)
			ctx.Set("id", tc.id)
			ctx.Set("role", tc.role)
			if tc.status != 0 {
				ctx.Set("status", tc.status)
			}
			GetStatus(ctx)
			var payload struct {
				Data map[string]any `json:"data"`
			}
			require.NoError(t, common.Unmarshal(response.Body.Bytes(), &payload))
			assert.Equal(t, "private, no-store", response.Header().Get("Cache-Control"))
			_, hasVersion := payload.Data["version"]
			assert.Equal(t, tc.wantAdmin, hasVersion)
			if tc.wantPresets {
				assert.Equal(t, system_setting.ServerAddress, payload.Data["server_address"])
				assert.Equal(t, []any{map[string]any{"Studio": setting.Chats[0]["Studio"]}}, payload.Data["chats"])
			} else {
				assert.NotContains(t, payload.Data, "chats")
				assert.NotContains(t, payload.Data, "server_address")
			}
		})
	}
}

func TestSidebarPermissions(t *testing.T) {
	assert.Equal(t, false, calculateUserPermissions(common.RoleCommonUser)["sidebar_settings"])
	assert.Equal(t, true, calculateUserPermissions(common.RoleAdminUser)["sidebar_settings"])
	assert.Equal(t, false, calculateUserPermissions(common.RoleRootUser)["sidebar_settings"])
}
