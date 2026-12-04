package model

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"gorm.io/gorm"
)

// ResponseOrigin records routing metadata and any outstanding settlement. The owner and upstream credential
// are immutable so an ID collision cannot transfer access to another caller.
type ResponseOrigin struct {
	ResponseID      string `gorm:"type:varchar(191);primaryKey"`
	UserID          int    `gorm:"not null;index"`
	OrganizationID  int    `gorm:"not null"`
	TokenID         int    `gorm:"not null"`
	ChannelID       int    `gorm:"not null"`
	Credential      string `gorm:"type:varchar(64);not null"`
	AccountScope    string `gorm:"type:varchar(64)"`
	APIVersion      string
	ModelName       string `gorm:"type:text"`
	ReviewReason    string `gorm:"type:varchar(128)"`
	BillingState    string `gorm:"type:varchar(16);index:idx_response_poll"`
	NextPoll        int64  `gorm:"index:idx_response_poll"`
	BillingSnapshot []byte
	CreatedAt       int64 `gorm:"index"`
}

var responseIDPattern = regexp.MustCompile(`^resp_[A-Za-z0-9_-]{1,185}$`)

func ValidResponseID(id string) bool { return responseIDPattern.MatchString(id) }
func ResponseCredential(base, key, org string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(base+"\x00"+org+"\x00"+key)))
}
func SaveResponseOrigin(row *ResponseOrigin) error {
	return DB.Create(row).Error
}
func FindResponseOrigin(id string, user, org, token int) (*ResponseOrigin, error) {
	var row ResponseOrigin
	err := DB.Where("response_id = ? AND user_id = ? AND organization_id = ? AND token_id = ?", id, user, org, token).First(&row).Error
	if err == nil && row.ResponseID != id {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, err
}
func (row *ResponseOrigin) ResolveKey(ch *Channel) (string, int, bool) {
	if row.ChannelID != ch.Id || ch.Status != common.ChannelStatusEnabled {
		return "", 0, false
	}
	lock := GetChannelPollingLock(ch.Id)
	lock.Lock()
	defer lock.Unlock()
	keys := []string{ch.Key}
	if ch.ChannelInfo.IsMultiKey {
		keys = ch.GetKeys()
	}
	org := ""
	if ch.OpenAIOrganization != nil {
		org = *ch.OpenAIOrganization
	}
	for i, k := range keys {
		if status, ok := ch.ChannelInfo.MultiKeyStatusList[i]; ok && status != common.ChannelStatusEnabled {
			continue
		}
		if ResponseCredential(ch.GetBaseURL(), k, org) == row.Credential {
			return k, i, true
		}
	}
	return "", 0, false
}
func (ch *Channel) SupportsResponseOperation(op string) bool {
	return SupportsResponseOperation(ch.Type, ch.GetBaseURL(), ch.GetOtherSettings(), op)
}
func SupportsResponseOperation(channelType int, base string, opt dto.ChannelOtherSettings, op string) bool {
	if op == "" {
		return true
	}
	if channelType != constant.ChannelTypeOpenAI && channelType != constant.ChannelTypeAzure {
		api, _ := common.ChannelType2APIType(channelType)
		return op == "compact" && common.IsResponsesCompactAPIType(api)
	}
	if opt.DisableStore && (op == "retrieve" || op == "background") {
		return false
	}
	if opt.ResponsesOperations != nil {
		return slices.Contains(opt.ResponsesOperations, op)
	}
	u, _ := url.Parse(base)
	host := ""
	if u != nil {
		host = strings.ToLower(u.Hostname())
	}
	official := host == "api.openai.com" || (channelType == constant.ChannelTypeOpenAI && base == "")
	azure := channelType == constant.ChannelTypeAzure && (strings.HasSuffix(host, ".openai.azure.com") || strings.HasSuffix(host, ".cognitiveservices.azure.com"))
	mv := host == "api.modelverse.cn" || host == "api.umodelverse.ai" || (strings.HasPrefix(host, "api-") && strings.HasSuffix(host, ".umodelverse.ai"))
	if !official && !azure && !mv {
		return false
	}
	switch op {
	case "compact", "retrieve", "delete", "cancel", "background", "resume", "input_tokens":
		return true
	case "input_items":
		return !mv
	}
	return false
}

func MarkResponseForReview(row *ResponseOrigin, from, reason string) error {
	r := DB.Model(row).Where("billing_state = ?", from).Updates(map[string]any{"billing_state": "review", "review_reason": reason})
	if r.Error == nil && r.RowsAffected == 1 {
		common.SysError(fmt.Sprintf("Responses settlement requires review: response=%s channel=%d reason=%s", row.ResponseID, row.ChannelID, reason))
	}
	return r.Error
}

// Compare the account selected by the actual outgoing headers after channel overrides.
func ResponseAccountScope(h http.Header) string {
	keys := []string{"Authorization", "api-key", "x-api-key", "OpenAI-Organization", "OpenAI-Project", "Host"}
	sum := sha256.New()
	for _, k := range keys {
		fmt.Fprintf(sum, "%q\x00", h.Values(k))
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}
