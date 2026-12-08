package router

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAdminTopUpHistoryUserFilters(t *testing.T) {
	oldDB, oldLogDB := model.DB, model.LOG_DB
	t.Cleanup(func() { model.DB, model.LOG_DB = oldDB, oldLogDB })
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.TopUp{}, &model.Organization{}))
	newUser := func(name, code string, role int) model.User {
		t.Helper()
		token := "history-test-" + code
		user := model.User{Username: name, AffCode: code, AccessToken: &token, Role: role, Status: common.UserStatusEnabled}
		require.NoError(t, model.DB.Create(&user).Error)
		return user
	}
	admin := newUser("history-admin", "admin", common.RoleAdminUser)
	payer := newUser("Fin!%_Test", "payer", common.RoleCommonUser)
	other := newUser("Fin!otherTest", "other", common.RoleCommonUser)
	payerID := strconv.Itoa(payer.Id)
	numeric := newUser(payerID, "numeric", common.RoleCommonUser)
	deleted := newUser("former-payer", "former", common.RoleCommonUser)
	now := common.GetTimestamp()
	orders := []model.TopUp{
		{TradeNo: "old-order", UserId: payer.Id, Status: common.TopUpStatusPending, CreateTime: now - 90*86400},
		{TradeNo: "org-order", UserId: payer.Id, OrganizationId: 72, Status: common.TopUpStatusSuccess, CreateTime: now},
		{TradeNo: "other-order", UserId: other.Id, Status: common.TopUpStatusSuccess, CreateTime: now},
		{TradeNo: "numeric-order", UserId: numeric.Id, Status: common.TopUpStatusPending, CreateTime: now},
		{TradeNo: "deleted-order", UserId: deleted.Id, Status: common.TopUpStatusSuccess, CreateTime: now},
	}
	require.NoError(t, model.DB.Create(&orders).Error)
	require.NoError(t, model.DB.Delete(&deleted).Error)

	engine := gin.New()
	engine.Use(sessions.Sessions("session", cookie.NewStore([]byte("topup-history-test-key"))))
	SetApiRouter(engine)
	const adminPath = "/api/user/topup"
	for _, tc := range []struct {
		name, query string
		total       int
		tradeNos    []string
	}{
		{"all includes former users", "", 5, []string{"deleted-order", "numeric-order", "other-order", "org-order", "old-order"}},
		{"case-insensitive username fragment", "username=IN", 3, []string{"other-order", "org-order", "old-order"}},
		{"literal wildcard characters", "username=" + url.QueryEscape("!%_"), 2, []string{"org-order", "old-order"}},
		{"numeric username", "username=" + payerID, 1, []string{"numeric-order"}},
		{"exact user ID and page total", "user_id=" + payerID + "&p=2&page_size=1", 2, []string{"old-order"}},
		{"former user ID", "user_id=" + strconv.Itoa(deleted.Id), 1, []string{"deleted-order"}},
		{"legacy order search", "keyword=org-order", 1, []string{"org-order"}},
		{"all filters", "user_id=" + payerID + "&username=fin&keyword=" + url.QueryEscape("%old%"), 1, []string{"old-order"}},
		{"conflicting filters", "user_id=" + payerID + "&username=" + payerID, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, status := getTopUpHistory(t, engine, admin, adminPath+"?"+tc.query)
			require.Equal(t, http.StatusOK, status)
			require.True(t, result.Success)
			require.Equal(t, tc.total, result.Data.Total)
			var tradeNos []string
			for _, order := range result.Data.Items {
				tradeNos = append(tradeNos, order.TradeNo)
			}
			require.Equal(t, tc.tradeNos, tradeNos)
		})
	}
	for _, invalid := range []string{"0", "-1", "1x", "999999999999999999999999"} {
		result, status := getTopUpHistory(t, engine, admin, adminPath+"?user_id="+invalid)
		require.Equal(t, http.StatusBadRequest, status)
		require.False(t, result.Success)
	}
	denied, _ := getTopUpHistory(t, engine, other, adminPath+"?user_id="+payerID)
	require.False(t, denied.Success)
	own, status := getTopUpHistory(t, engine, other, adminPath+"/self?user_id="+payerID+"&username=fin")
	require.Equal(t, http.StatusOK, status)
	require.True(t, own.Success)
	require.Equal(t, 1, own.Data.Total)
	require.Len(t, own.Data.Items, 1)
	require.Equal(t, "other-order", own.Data.Items[0].TradeNo)
}

type topUpHistoryResponse struct {
	Success bool
	Data    struct {
		Total int
		Items []model.TopUp
	}
}

func getTopUpHistory(t *testing.T, engine *gin.Engine, user model.User, path string) (topUpHistoryResponse, int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+user.GetAccessToken())
	req.Header.Set("New-Api-User", strconv.Itoa(user.Id))
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, req)
	var result topUpHistoryResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &result), recorder.Body.String())
	return result, recorder.Code
}

func TestPersonalTopUpHistoryAllDates(t *testing.T) {
	oldDB, oldLogDB := model.DB, model.LOG_DB
	t.Cleanup(func() { model.DB, model.LOG_DB = oldDB, oldLogDB })
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.TopUp{}, &model.Organization{}))
	token := "history-test-personal"
	payer := model.User{Username: "history-payer", AffCode: "payer", AccessToken: &token, Role: common.RoleCommonUser, Status: common.UserStatusEnabled}
	other := model.User{Username: "history-other", AffCode: "other", Role: common.RoleCommonUser, Status: common.UserStatusEnabled}
	require.NoError(t, model.DB.Create(&payer).Error)
	require.NoError(t, model.DB.Create(&other).Error)
	now := common.GetTimestamp()
	orders := []model.TopUp{
		{TradeNo: "archive-paid", UserId: payer.Id, Status: common.TopUpStatusSuccess, CreateTime: now - 400*86400},
		{TradeNo: "archive-pending", UserId: payer.Id, Status: common.TopUpStatusPending, CreateTime: now - 31*86400},
		{TradeNo: "archive-other", UserId: other.Id, Status: common.TopUpStatusSuccess, CreateTime: now - 90*86400},
		{TradeNo: "archive-organization", UserId: payer.Id, OrganizationId: 72, Status: common.TopUpStatusSuccess, CreateTime: now - 90*86400},
		{TradeNo: "recent-paid", UserId: payer.Id, Status: common.TopUpStatusSuccess, CreateTime: now},
	}
	require.NoError(t, model.DB.Create(&orders).Error)
	// Older personal orders can have a NULL organization_id.
	legacy := model.DB.Model(&model.TopUp{}).Where("trade_no IN ?", []string{"archive-paid", "archive-other"}).UpdateColumn("organization_id", nil)
	require.NoError(t, legacy.Error)
	require.EqualValues(t, 2, legacy.RowsAffected)

	engine := gin.New()
	engine.Use(sessions.Sessions("session", cookie.NewStore([]byte("topup-history-test-key"))))
	SetApiRouter(engine)

	for _, tc := range []struct {
		name, query string
		total       int
		tradeNos    []string
	}{
		{"list", "p=1&page_size=2", 4, []string{"recent-paid", "archive-organization"}},
		{"older page", "p=2&page_size=2", 4, []string{"archive-pending", "archive-paid"}},
		{"full order number", "keyword=archive-paid", 1, []string{"archive-paid"}},
		{"search across dates", "keyword=" + url.QueryEscape("archive%") + "&p=2&page_size=1", 3, []string{"archive-pending"}},
		{"other user order", "keyword=archive-other", 0, nil},
		{"organization order", "keyword=archive-organization", 1, []string{"archive-organization"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, status := getTopUpHistory(t, engine, payer, "/api/user/topup/self?"+tc.query)
			require.Equal(t, http.StatusOK, status)
			require.True(t, result.Success)
			require.Equal(t, tc.total, result.Data.Total)
			var tradeNos []string
			for _, order := range result.Data.Items {
				tradeNos = append(tradeNos, order.TradeNo)
			}
			require.Equal(t, tc.tradeNos, tradeNos)
		})
	}
}
