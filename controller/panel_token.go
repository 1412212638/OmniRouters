package controller

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

type panelTokenView struct {
	model.UserAccessToken
	Grant []string `json:"scopes"`
}

func ListPanelTokens(c *gin.Context) {
	identity, ok := requireBrowserSession(c)
	if !ok {
		return
	}
	tokens, err := model.ListUserAccessTokens(identity.UserID)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	user, err := model.GetUserById(identity.UserID, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	items := make([]panelTokenView, 0, len(tokens))
	for _, t := range tokens {
		items = append(items, panelTokenView{t, t.GetScopes()})
	}
	common.ApiSuccess(c, gin.H{"items": items, "legacy_ref": model.AccessTokenFingerprint(user.GetAccessToken())})
}

func SavePanelToken(c *gin.Context) {
	identity, ok := requireBrowserSession(c)
	if !ok {
		return
	}
	var req struct {
		Name      string   `json:"name"`
		Scopes    []string `json:"scopes"`
		ExpiresAt int64    `json:"expires_at"`
	}
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorMsg(c, "Invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 64 || len(req.Scopes) == 0 || len(req.Scopes) > 4 {
		common.ApiErrorMsg(c, "Invalid name or permissions")
		return
	}
	seen := map[string]bool{}
	for _, scope := range req.Scopes {
		if seen[scope] || !service.ValidPanelScope(scope) {
			common.ApiErrorMsg(c, "Invalid permission")
			return
		}
		seen[scope] = true
	}
	c.Set("audit_category", "access_token")
	c.Set("audit_target", req.Name)
	if c.Request.Method == "PATCH" {
		c.Set("audit_action", "panel_token.update")
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			common.ApiError(c, err)
			return
		}
		token, err := model.UpdateScopedAccessToken(identity.UserID, id, req.Name, req.Scopes)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		c.Set("audit_token_ref", token.TokenHash)
		common.ApiSuccess(c, panelTokenView{*token, token.GetScopes()})
		return
	}
	c.Set("audit_action", "panel_token.create")
	if req.ExpiresAt <= common.GetTimestamp() {
		common.ApiErrorMsg(c, "Select a future expiry")
		return
	}
	suffix, err := common.GenerateRandomCharsKey(43)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	raw := model.AccessTokenPrefix + suffix
	token := model.UserAccessToken{Name: req.Name, TokenHash: model.AccessTokenFingerprint(raw), TokenHint: suffix[len(suffix)-6:], ExpiresAt: req.ExpiresAt}
	if err = token.SetScopes(req.Scopes); err != nil {
		common.ApiError(c, err)
		return
	}
	if err = model.CreateUserAccessToken(identity.UserID, &token, 20); err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_token_ref", token.TokenHash)
	common.ApiSuccess(c, gin.H{"token": raw, "item": panelTokenView{token, req.Scopes}})
}

func DeletePanelToken(c *gin.Context) {
	identity, ok := requireBrowserSession(c)
	if !ok {
		return
	}
	c.Set("audit_category", "access_token")
	c.Set("audit_action", "panel_token.revoke")
	if c.Param("id") == "legacy" {
		if err := model.RevokeUserAccessToken(identity.UserID); err != nil {
			common.ApiError(c, err)
			return
		}
		c.Set("audit_independent_recorded", true)
		common.ApiSuccess(c, nil)
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	token, err := model.DeleteUserAccessToken(identity.UserID, id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.Set("audit_target", token.Name)
	c.Set("audit_token_ref", token.TokenHash)
	common.ApiSuccess(c, nil)
}
