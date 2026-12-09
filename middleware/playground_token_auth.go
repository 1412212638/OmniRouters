package middleware

import (
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const PlaygroundTokenIDHeader = "X-Playground-Token-ID"

// PlaygroundTokenAuth applies an existing API key's limits, group and billing
// context to a dashboard playground request without exposing the key secret.
func PlaygroundTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenID, err := strconv.Atoi(c.GetHeader(PlaygroundTokenIDHeader))
		if err != nil || tokenID <= 0 {
			abortWithOpenAiMessage(c, http.StatusForbidden, "Select an enabled API key to use the Studio.")
			return
		}

		userID := c.GetInt("id")
		organizationID := common.GetContextKeyInt(c, constant.ContextKeyOrganizationId)
		token, err := model.GetTokenByIds(tokenID, userID, organizationID)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				abortWithOpenAiMessage(c, http.StatusInternalServerError, "Unable to validate the selected API key.")
				return
			}
			abortWithOpenAiMessage(c, http.StatusForbidden, "The selected API key is unavailable.")
			return
		}

		validatedToken, err := model.ValidateUserToken(token.Key)
		if err != nil || validatedToken == nil || validatedToken.Id != tokenID ||
			validatedToken.UserId != userID || validatedToken.OrganizationId != organizationID {
			if errors.Is(err, model.ErrDatabase) {
				abortWithOpenAiMessage(c, http.StatusInternalServerError, "Unable to validate the selected API key.")
				return
			}
			abortWithOpenAiMessage(c, http.StatusForbidden, "The selected API key is unavailable.")
			return
		}

		if err := SetupContextForToken(c, validatedToken); err != nil {
			abortWithOpenAiMessage(c, http.StatusForbidden, "The selected API key is unavailable.")
			return
		}
		if allowIPs := validatedToken.GetIpLimits(); len(allowIPs) > 0 {
			ip := net.ParseIP(c.ClientIP())
			if ip == nil || !common.IsIpInCIDRList(ip, allowIPs) {
				abortWithOpenAiMessage(c, http.StatusForbidden, "The selected API key does not allow this IP address.")
				return
			}
		}
		requestedGroup, err := playgroundRequestGroup(c)
		if err != nil {
			abortWithOpenAiMessage(c, http.StatusBadRequest, "Invalid Studio request.")
			return
		}
		if !playgroundTokenAllowsGroup(validatedToken, requestedGroup) {
			abortWithOpenAiMessage(c, http.StatusForbidden, "The selected API key does not allow the requested group.")
			return
		}

		userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
		tokenGroup := validatedToken.Group
		if tokenGroup != "" {
			if tokenGroup != "auto" {
				if _, ok := service.GetUserUsableGroupsForContext(c)[tokenGroup]; !ok {
					abortWithOpenAiMessage(c, http.StatusForbidden, fmt.Sprintf("The selected API key cannot use the %s group.", tokenGroup))
					return
				}
				if !ratio_setting.ContainsGroupRatio(tokenGroup) {
					abortWithOpenAiMessage(c, http.StatusForbidden, fmt.Sprintf("The %s group is no longer available.", tokenGroup))
					return
				}
			}
			userGroup = tokenGroup
		}
		common.SetContextKey(c, constant.ContextKeyUsingGroup, userGroup)
		c.Next()
	}
}

func playgroundRequestGroup(c *gin.Context) (string, error) {
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mediaType == "multipart/form-data" {
		form, err := common.ParseMultipartFormReusable(c)
		if err != nil {
			return "", err
		}
		if groups := form.Value["group"]; len(groups) > 0 {
			return groups[0], nil
		}
		return "", nil
	}
	var request struct {
		Group string `json:"group"`
	}
	if err := common.UnmarshalBodyReusable(c, &request); err != nil {
		return "", err
	}
	return request.Group, nil
}

func playgroundTokenAllowsGroup(token *model.Token, requestedGroup string) bool {
	if requestedGroup == "" {
		return true
	}
	if token.Group != "" && token.Group != "auto" {
		return requestedGroup == token.Group
	}
	if token.Group == "auto" && token.AutoGroups != "" {
		groups, err := token.GetAutoGroups()
		if err != nil {
			return false
		}
		for _, group := range groups {
			if group == requestedGroup {
				return true
			}
		}
		return false
	}
	return true
}
