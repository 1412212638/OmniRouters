package openai

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// Remember the origin before the response ID is exposed, including in response.created.
func observeStoredResponse(c *gin.Context, info *relaycommon.RelayInfo, r *dto.OpenAIResponsesResponse) error {
	if r == nil || info.ChannelMeta == nil || info.UserId == 0 || info.TokenId == 0 || info.ChannelId == 0 {
		return nil
	}
	request, ok := info.Request.(*dto.OpenAIResponsesRequest)
	if !ok || string(request.Store) == "false" || info.ChannelOtherSettings.DisableStore {
		return nil
	}
	if r.ID == "" || !model.ValidResponseID(r.ID) {
		if (request.Background != nil && *request.Background) || string(request.Store) == "true" {
			return fmt.Errorf("provider did not supply a usable response ID")
		}
		return nil
	}
	var status string
	_ = common.Unmarshal(r.Status, &status)

	info.ResponsePending = status == "queued" || status == "in_progress"
	if info.StoredResponseID == r.ID {
		return nil
	}
	if info.StoredResponseID != "" {
		return fmt.Errorf("response ID changed within a stream")
	}
	if !model.SupportsResponseOperation(info.ChannelType, info.ChannelBaseUrl, info.ChannelOtherSettings, "retrieve") {
		if info.ResponsePending && !info.IsStream {
			return fmt.Errorf("provider returned asynchronous response without retrieval support")
		}
		return nil
	}
	row := &model.ResponseOrigin{AccountScope: c.GetString("response_account_scope"), APIVersion: info.ApiVersion, ResponseID: r.ID, UserID: info.UserId, TokenID: info.TokenId, OrganizationID: info.OrganizationId, ChannelID: info.ChannelId, ModelName: info.OriginModelName, Credential: model.ResponseCredential(info.ChannelBaseUrl, info.ApiKey, info.Organization)}
	deferBilling := info.ResponsePending && (!info.IsStream || (request.Background != nil && *request.Background))
	if deferBilling {
		if err := service.PrepareResponseSettlement(row, info); err != nil {
			return err
		}
	}
	if err := model.SaveResponseOrigin(row); err != nil {
		return fmt.Errorf("could not register response origin: %w", err)
	}
	info.ResponseSettlementQueued = deferBilling
	info.StoredResponseID = r.ID
	return nil
}

// Use the creation adaptor's configured base path and Azure API version.
func DoResponseOperation(ctx context.Context, c *gin.Context, info *relaycommon.RelayInfo, method, suffix string, query url.Values, body io.Reader) (*http.Response, error) {
	if info.ChannelType != constant.ChannelTypeOpenAI && info.ChannelType != constant.ChannelTypeAzure {
		return nil, fmt.Errorf("unsupported response operation")
	}
	a := &Adaptor{}
	base, err := a.GetRequestURL(info)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	u.Path = strings.TrimRight(u.Path, "/") + suffix
	q := u.Query()
	for k, vs := range query {
		if !allowedResponseQuery(method, suffix, k) {
			continue
		}
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if err = a.SetupRequestHeader(c, &req.Header, info); err != nil {
		return nil, err
	}
	override, err := channel.ResolveHeaderOverride(info, c)
	if err != nil {
		return nil, err
	}
	for k, v := range override {
		req.Header.Set(k, v)
		if strings.EqualFold(k, "Host") {
			req.Host = v
		}
	}
	if origin, ok := c.Get("previous_response_origin"); ok && origin.(*model.ResponseOrigin).AccountScope != model.ResponseAccountScope(req.Header) {
		return nil, fmt.Errorf("original response account unavailable")
	}
	client, err := service.GetHttpClientWithProxySettings(info.ChannelSetting.Proxy, info.ChannelSetting)
	if err != nil {
		return nil, err
	}
	local := *client
	local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return local.Do(req)
}

func allowedResponseQuery(method, suffix, key string) bool {
	if method != http.MethodGet {
		return false
	}
	if strings.HasSuffix(suffix, "/input_items") {
		switch key {
		case "after", "limit", "order", "include", "include[]":
			return true
		}
		return false
	}
	switch key {
	case "include", "include[]", "include_obfuscation", "starting_after", "stream":
		return true
	}
	return false
}
