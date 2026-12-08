package router

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPlatformOrganizationModeration(t *testing.T) {
	oldSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = true
	t.Cleanup(func() { operation_setting.SelfUseModeEnabled = oldSelfUse })
	oldDB, oldLogDB := model.DB, model.LOG_DB
	t.Cleanup(func() { model.DB, model.LOG_DB = oldDB, oldLogDB })
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Organization{}, &model.OrganizationMember{}, &model.OrganizationMemberUsage{}, &model.OrganizationActivity{}, &model.OrganizationWalletTransaction{}, &model.Log{}))
	makeUser := func(id, role int, name string) model.User {
		token := "test-access-" + name
		user := model.User{Id: id, Username: name, Role: role, Status: common.UserStatusEnabled, AccessToken: &token, AffCode: strconv.Itoa(id)}
		require.NoError(t, model.DB.Create(&user).Error)
		return user
	}
	root := makeUser(100, common.RoleRootUser, "moderator")
	admin := makeUser(101, common.RoleAdminUser, "admin")
	owner := makeUser(102, common.RoleCommonUser, "owner")
	other := makeUser(103, common.RoleCommonUser, "peer")
	makeOrg := func(id int, name string, owner model.User) {
		require.NoError(t, model.DB.Create(&model.Organization{Id: id, Name: name, OwnerUserId: owner.Id, Quota: 100}).Error)
		require.NoError(t, model.DB.Create(&model.OrganizationMember{OrganizationId: id, UserId: owner.Id, Role: model.OrganizationMemberOwner, Status: model.OrganizationMemberActive}).Error)
	}
	makeOrg(7, "Example", owner)
	makeOrg(8, "Separate", other)
	makeKey := func(org, user, status int, name string) model.Token {
		token := model.Token{UserId: user, OrganizationId: org, Key: "testsecret" + strings.ReplaceAll(name, "-", ""), Name: name, Status: status, UnlimitedQuota: true, ExpiredTime: -1}
		require.NoError(t, model.DB.Create(&token).Error)
		return token
	}
	key := makeKey(7, owner.Id, common.TokenStatusEnabled, "active-key")
	disabled := makeKey(7, owner.Id, common.TokenStatusDisabled, "disabled-key")
	personal := makeKey(0, owner.Id, common.TokenStatusEnabled, "personal-key")
	peer := makeKey(8, other.Id, common.TokenStatusEnabled, "unrelated-key")
	engine := gin.New()
	engine.Use(sessions.Sessions("session", cookie.NewStore([]byte("organization-test-secret"))))
	SetApiRouter(engine)
	SetRelayRouter(engine)
	checkAPIKey := func(path string, token model.Token, allowed bool) {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+token.Key)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if allowed {
			require.Equal(t, 200, rec.Code, rec.Body.String())
			require.NotContains(t, rec.Body.String(), `"success":false`)
		} else {
			require.GreaterOrEqual(t, rec.Code, 400, rec.Body.String())
		}
	}
	call := func(actor model.User, method, path, body string, success bool) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/admin/organizations"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+actor.GetAccessToken())
		req.Header.Set("New-Api-User", strconv.Itoa(actor.Id))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		var resp struct{ Success bool }
		require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &resp), rec.Body.String())
		require.Equal(t, success, resp.Success, rec.Body.String())
		return rec.Body.String()
	}
	// A personal or ordinary administrator credential cannot grant organization prices.
	const policy = `{"group":"vip","extra_groups":["svip"],"model_ratios":{"svip":{"org-contract-model":0.15}},"routing_revision":0}`
	call(admin, "PATCH", "/7/routing", policy, false)
	call(owner, "PATCH", "/7/routing", policy, false)
	inherited, err := model.CreateOrganizationToken(7, owner.Id, "inherited")
	require.NoError(t, err)
	call(root, "PATCH", "/7/routing", policy, true)
	call(root, "PATCH", "/7/routing", policy, false)
	migrated, err := model.GetOrganizationToken(7, inherited.Id)
	require.NoError(t, err)
	require.Equal(t, "vip", migrated.Group)
	selected, err := model.CreateOrganizationToken(7, owner.Id, "contract", "svip")
	require.NoError(t, err)
	_, err = model.CreateOrganizationToken(7, owner.Id, "unauthorized", "default")
	require.Error(t, err)
	checkAPIKey("/v1/models", *selected, true)
	require.NoError(t, model.DB.Create(&model.Ability{Group: "svip", Model: "org-contract-model", ChannelId: 5, Enabled: true}).Error)
	req := httptest.NewRequest("GET", "/api/organizations/7/pricing", nil)
	req.Header.Set("Authorization", "Bearer "+owner.GetAccessToken())
	req.Header.Set("New-Api-User", strconv.Itoa(owner.Id))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	require.Contains(t, rec.Body.String(), `"factor":0.15`)
	require.Contains(t, rec.Body.String(), `"exclusive":true`)
	req.Header.Set("Authorization", "Bearer "+other.GetAccessToken())
	req.Header.Set("New-Api-User", strconv.Itoa(other.Id))
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	require.NotContains(t, rec.Body.String(), "org-contract-model")
	call(root, "PATCH", "/7/routing", `{"group":"vip","extra_groups":[],"model_ratios":{},"routing_revision":1}`, true)
	checkAPIKey("/v1/models", *selected, false)
	checkAPIKey("/api/usage/token/", *selected, false)
	replacement := "vip"
	_, err = model.UpdateOrganizationToken(7, selected.Id, owner.Id, nil, nil, &replacement)
	require.NoError(t, err)
	checkAPIKey("/v1/models", *selected, true)
	const ban = `{"suspended":true,"reason":"abuse report"}`
	call(admin, "GET", "", "", false)
	call(admin, "PATCH", "/7/status", ban, false)
	call(owner, "PATCH", "/7/status", ban, false)
	for _, word := range []string{"Example", "7", "owner", "102"} {
		data := call(root, "GET", "?search="+word, "", true)
		require.Contains(t, data, "Example")
		require.NotContains(t, data, "Separate")
	}
	for _, path := range []string{"/7/keys", "/user-keys?user_id=102"} {
		data := call(root, "GET", path, "", true)
		require.Contains(t, data, "active-key")
		require.NotContains(t, data, "testsecret")
		require.NotContains(t, data, "personal-key")
		require.NotContains(t, data, "unrelated-key")
	}
	require.Contains(t, call(root, "GET", "?user_id=102", "", true), `"member_role":"owner"`)
	require.Contains(t, call(root, "GET", "/7/members", "", true), `"username":"owner"`)
	require.Contains(t, call(root, "GET", "/7/wallet", "", true), `"total":0`)
	require.NoError(t, model.DB.Create(&model.Log{OrganizationId: 7, UserId: owner.Id, ModelName: "org-model", Type: model.LogTypeConsume}).Error)
	require.NoError(t, model.DB.Create(&model.Log{OrganizationId: 8, UserId: other.Id, ModelName: "peer-model", Type: model.LogTypeConsume}).Error)
	logs := call(root, "GET", "/7/logs", "", true)
	require.Contains(t, logs, "org-model")
	require.NotContains(t, logs, "peer-model")
	ok, err := model.TryReserveOrganizationQuota(7, owner.Id, 30, "2026-12")
	require.NoError(t, err)
	require.True(t, ok)
	for _, path := range []string{"/v1/models", "/api/usage/token/"} {
		checkAPIKey(path, key, true)
	}
	call(root, "PATCH", "/7/status", `{"suspended":true,"reason":" "}`, false)
	call(root, "PATCH", "/7/status", ban, true)
	call(root, "PATCH", "/7/status", ban, true)
	data := call(root, "GET", "/7/activity", "", true)
	require.Contains(t, data, "abuse report")
	require.Contains(t, data, `"actor_name":"moderator"`)
	require.Equal(t, 1, strings.Count(data, "organization_suspended"))
	for _, path := range []string{"/v1/models", "/api/usage/token/"} {
		checkAPIKey(path, key, false)
	}
	_, err = model.ValidateUserToken(key.Key)
	require.Error(t, err)
	ok, err = model.TryReserveOrganizationQuota(7, owner.Id, 1, "2026-12")
	require.ErrorIs(t, err, model.ErrOrganizationSuspended)
	require.False(t, ok)
	for _, allowed := range []model.Token{personal, peer} {
		_, err = model.ValidateUserToken(allowed.Key)
		require.NoError(t, err)
	}
	require.NoError(t, model.AdjustOrganizationQuota(7, owner.Id, -10, "2026-12"))
	require.NoError(t, model.AdjustOrganizationQuota(7, owner.Id, 5, "2026-12"))
	org, err := model.GetOrganizationById(7)
	require.NoError(t, err)
	require.Equal(t, 75, org.Quota)
	call(root, "PATCH", "/7/status", `{"suspended":false,"reason":"review complete"}`, true)
	checkAPIKey("/v1/models", key, true)
	_, err = model.ValidateUserToken(key.Key)
	require.NoError(t, err)
	_, err = model.ValidateUserToken(disabled.Key)
	require.Error(t, err)
}
