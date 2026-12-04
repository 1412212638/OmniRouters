package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	hosttypes "github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

// Freeze only the original accounting context. Request-dependent expressions can
// read arbitrary paths or headers, so their frozen inputs must be sealed at rest.
type responseBillingSnapshot struct {
	Price                   hosttypes.PriceData
	Ratios                  map[string]float64
	Tier                    *billingexpr.BillingSnapshot
	Input                   *billingexpr.RequestInput `json:",omitempty"`
	Group                   string
	UserGroup               string
	Source                  string
	Period                  string
	KeyType                 string
	SubscriptionMode        string
	RequestID               string
	UpstreamModel           string
	SubscriptionID          int
	Reserved                int
	Start                   time.Time
	Stream                  bool
	Tools                   *relaycommon.ResponsesUsageInfo
	FirstResponse           time.Time
	SubscriptionPreConsumed int64
	SubscriptionAmountTotal int64
	SubscriptionUsed        int64
	PlanID                  int
	PlanTitle               string
}

func responseBillingCipher() (cipher.AEAD, error) {
	key := sha256.Sum256([]byte("responses-billing-v1\x00" + common.CryptoSecret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func PrepareResponseSettlement(row *model.ResponseOrigin, info *relaycommon.RelayInfo) error {
	snap := responseBillingSnapshot{
		Price:                   info.PriceData,
		Ratios:                  info.PriceData.OtherRatios(),
		Tier:                    info.TieredBillingSnapshot,
		Group:                   info.UsingGroup,
		UserGroup:               info.UserGroup,
		Source:                  info.BillingSource,
		Period:                  info.OrganizationUsagePeriod,
		KeyType:                 info.TokenKeyType,
		SubscriptionMode:        info.SubscriptionBillingMode,
		RequestID:               info.RequestId,
		UpstreamModel:           info.UpstreamModelName,
		SubscriptionID:          info.SubscriptionId,
		Reserved:                info.FinalPreConsumedQuota,
		Start:                   info.StartTime,
		FirstResponse:           info.FirstResponseTime,
		SubscriptionPreConsumed: info.SubscriptionPreConsumed,
		SubscriptionAmountTotal: info.SubscriptionAmountTotal,
		SubscriptionUsed:        info.SubscriptionAmountUsedAfterPreConsume,
		PlanID:                  info.SubscriptionPlanId,
		PlanTitle:               info.SubscriptionPlanTitle,
		Stream:                  info.IsStream,
		Tools:                   info.ResponsesUsageInfo,
	}
	if snap.Tier != nil && info.BillingRequestInput != nil && (strings.Contains(snap.Tier.ExprString, "param") || strings.Contains(snap.Tier.ExprString, "header")) {
		snap.Input = info.BillingRequestInput
	}
	raw, err := common.Marshal(snap)
	if err != nil {
		return err
	}
	aead, err := responseBillingCipher()
	if err != nil {
		return err
	}
	ciphertext := aead.Seal(nil, nil, raw, []byte(row.ResponseID))
	row.BillingSnapshot = ciphertext
	row.BillingState = "pending"
	row.NextPoll = time.Now().Unix() + 5
	return nil
}

func QueueResponseSettlement(info *relaycommon.RelayInfo) error {
	row := model.ResponseOrigin{ResponseID: info.StoredResponseID}
	if err := PrepareResponseSettlement(&row, info); err != nil {
		return err
	}
	result := model.DB.Model(&row).Where("billing_state = ?", "").Updates(map[string]any{"billing_snapshot": row.BillingSnapshot, "next_poll": row.NextPoll, "billing_state": "pending"})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("response unavailable for settlement")
	}
	return nil
}
func SettleStoredResponse(c *gin.Context, row *model.ResponseOrigin, resp *dto.OpenAIResponsesResponse) error {
	aead, err := responseBillingCipher()
	if err != nil {
		return err
	}
	raw, err := aead.Open(nil, nil, row.BillingSnapshot, []byte(row.ResponseID))
	if err != nil {
		return err
	}
	var s responseBillingSnapshot
	if err = common.Unmarshal(raw, &s); err != nil {
		return err
	}
	user, err := model.GetUserCache(row.UserID)
	if err != nil {
		return err
	}
	user.WriteContext(c)
	token, err := model.GetTokenById(row.TokenID)
	if err != nil {
		return err
	}
	info := &relaycommon.RelayInfo{
		UserId:                  row.UserID,
		OrganizationId:          row.OrganizationID,
		TokenId:                 row.TokenID,
		TokenKey:                token.Key,
		UserGroup:               s.UserGroup,
		UsingGroup:              s.Group,
		BillingSource:           s.Source,
		OrganizationUsagePeriod: s.Period,
		TokenKeyType:            s.KeyType,
		SubscriptionBillingMode: s.SubscriptionMode,
		SubscriptionId:          s.SubscriptionID,
		IsStream:                s.Stream,
		StreamStatus:            relaycommon.NewStreamStatus(),
		RequestId:               s.RequestID,
		OriginModelName:         row.ModelName,
		ChannelMeta: &relaycommon.ChannelMeta{ChannelId: row.ChannelID,
			UpstreamModelName: s.UpstreamModel},
		StartTime:                             s.Start,
		FirstResponseTime:                     s.FirstResponse,
		UserQuota:                             user.Quota,
		UserEmail:                             user.Email,
		UserSetting:                           user.GetSetting(),
		TokenUnlimited:                        token.UnlimitedQuota,
		SubscriptionPreConsumed:               s.SubscriptionPreConsumed,
		SubscriptionAmountTotal:               s.SubscriptionAmountTotal,
		SubscriptionAmountUsedAfterPreConsume: s.SubscriptionUsed,
		SubscriptionPlanId:                    s.PlanID,
		SubscriptionPlanTitle:                 s.PlanTitle,
		PriceData:                             s.Price,
		TieredBillingSnapshot:                 s.Tier,
		BillingRequestInput:                   s.Input,
		FinalPreConsumedQuota:                 s.Reserved,
		RelayFormat:                           types.RelayFormatOpenAIResponses,
		ResponsesUsageInfo:                    s.Tools,
	}
	for k, v := range s.Ratios {
		info.PriceData.AddOtherRatio(k, v)
	}
	var funding FundingSource = &WalletFunding{userId: row.UserID}
	session := &BillingSession{relayInfo: info, preConsumedQuota: s.Reserved}
	switch s.Source {
	case BillingSourceOrganization:
		funding = &OrganizationFunding{organizationId: row.OrganizationID, userId: row.UserID, period: s.Period}
	case BillingSourceSubscription:
		sub := &SubscriptionFunding{subscriptionId: s.SubscriptionID, preConsumed: s.SubscriptionPreConsumed}
		funding = sub
		if IsTokenSubscriptionRequest(info) {
			session.tokenSubscription = true
			session.tokenFunding = sub
		}
	}
	session.funding = funding
	info.Billing = session
	c.Set(common.RequestIdKey, s.RequestID)
	c.Set("token_name", token.Name)
	c.Set("token_id", row.TokenID)
	c.Set("id", row.UserID)
	c.Set("organization_id", row.OrganizationID)
	if info.ResponsesUsageInfo != nil {
		for _, tool := range info.ResponsesUsageInfo.BuiltInTools {
			tool.CallCount = 0
		}
	}
	expired := resp == nil
	if expired {
		resp = &dto.OpenAIResponsesResponse{}
	}
	for _, item := range resp.Output {
		info.CountBillableToolCall(item.Type, item.Name)
	}
	images := relaycommon.ImageGenerationCallCounter{}
	if !relaycommon.IsNonBillableResponsesStatus(resp.Status) {
		for i := range resp.Output {
			images.Observe(&resp.Output[i], &i)
		}
	}
	images.Commit(info)
	usage := &dto.Usage{}
	if r := resp.Usage; r != nil {
		usage.PromptTokens = r.InputTokens
		usage.CompletionTokens = r.OutputTokens
		usage.TotalTokens = r.TotalTokens
		if r.InputTokensDetails != nil {
			usage.PromptTokensDetails = r.InputTokensDetails.Clone()
		}
		if r.OutputTokensDetails != nil {
			usage.CompletionTokenDetails = *r.OutputTokensDetails
		}
	}
	// Claim before touching financial state. An interrupted settlement is held for
	// reconciliation; another cluster node must never automatically charge it again.
	claim := model.DB.Model(row).Where("billing_state = ?", "pending").Updates(map[string]any{"billing_state": "settling", "next_poll": time.Now().Add(15 * time.Minute).Unix()})
	if claim.Error != nil || claim.RowsAffected == 0 {
		return claim.Error
	}
	ObserveResponsesOutcome(info, &dto.ResponsesStreamResponse{Response: resp})
	if expired || resp.Usage == nil && (info.StreamStatus.ResponseOutcome() == "failed" || info.StreamStatus.ResponseOutcome() == "cancelled") {
		info.PriceData = hosttypes.PriceData{}
		info.TieredBillingSnapshot = nil
		info.ResponsesUsageInfo = nil
	}
	note := "Responses 后台结算"
	if expired {
		note = "Responses 24 小时未取得实报，释放预扣，待核对"
	}
	if strings.HasPrefix(row.ModelName, "gpt-4o-audio") {
		PostAudioConsumeQuota(c, info, usage, note)
	} else {
		PostTextConsumeQuota(c, info, usage, []string{note})
	}
	if !info.StreamStatus.BillingSettled {
		return model.MarkResponseForReview(row, "settling", "financial settlement incomplete")
	}
	if expired {
		return model.MarkResponseForReview(row, "settling", "no verifiable usage within 24 hours; reservation released")
	}
	return model.DB.Model(row).Where("billing_state = ?", "settling").Updates(map[string]any{"billing_state": "settled", "billing_snapshot": nil}).Error
}
