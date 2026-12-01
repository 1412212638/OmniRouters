package controller

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
)

var epayQueryHTTP = &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// The legacy API authenticates using the key in the query string and returns
// unsigned JSON. Only use the configured HTTPS origin and never log the URL.
func queryEpayOrder(ctx context.Context, client *epay.Client, tradeNo string, transport *http.Client) (map[string]string, error) {
	if client.BaseUrl.Scheme != "https" || client.BaseUrl.Host == "" || client.BaseUrl.User != nil {
		return nil, errors.New("易支付查单需要 HTTPS 商户网关地址")
	}
	endpoint := *client.BaseUrl
	endpoint.RawQuery, endpoint.Fragment = "", ""
	var req *http.Request
	var err error
	rsaMode := client.Config.SignType == epay.SignTypeRSA
	if rsaMode {
		fields, err := client.SignParams(map[string]string{"out_trade_no": tradeNo})
		if err != nil {
			return nil, errors.New("易支付查单请求签名失败")
		}
		form := url.Values{}
		for k, v := range fields {
			form.Set(k, v)
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, endpoint.JoinPath("api/pay/query").String(), strings.NewReader(form.Encode()))
		if err != nil {
			return nil, errors.New("易支付查单地址无效")
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		endpoint = *endpoint.JoinPath("api.php")
		endpoint.RawQuery = url.Values{"act": {"order"}, "pid": {client.Config.PartnerID}, "key": {client.Config.Key}, "out_trade_no": {tradeNo}}.Encode()
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			return nil, errors.New("易支付查单地址无效")
		}
	}
	resp, err := transport.Do(req)
	if err != nil {
		return nil, errors.New("易支付查单连接失败或超时")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("易支付查单 HTTP 响应异常")
	}
	const maxReply = 64 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil || len(body) > maxReply {
		return nil, errors.New("易支付查单响应无效")
	}
	var raw map[string]common.JSONRawMessage
	if err = common.Unmarshal(body, &raw); err != nil {
		return nil, errors.New("易支付查单响应不是 JSON 对象")
	}
	fields := make(map[string]string, len(raw))
	for key, value := range raw {
		if len(value) == 0 {
			continue
		}
		if value[0] == '"' {
			var text string
			if err = common.Unmarshal(value, &text); err != nil {
				return nil, err
			}
			fields[key] = text
		} else if value[0] >= '0' && value[0] <= '9' || value[0] == '-' {
			fields[key] = string(value)
		}
	}
	// Both API versions may return this specific unsigned business error over TLS.
	// It can only expire a local display state. It can never authorize a credit.
	if fields["code"] == "-1" && (fields["msg"] == "订单号不存在" || fields["msg"] == "订单不存在") {
		return nil, errEpayOrderMissing
	}
	if rsaMode {
		fields, err = client.VerifyResponse(body)
		if err != nil {
			return nil, errors.New("易支付查单失败或响应验签失败")
		}
	} else if fields["code"] != "1" {
		return nil, errors.New("易支付商户查单未成功")
	}
	if fields["pid"] != client.Config.PartnerID || fields["out_trade_no"] != tradeNo || strings.TrimSpace(fields["trade_no"]) == "" {
		return nil, errors.New("易支付查单商户号或订单号不匹配")
	}
	return fields, nil
}

var errEpayOrderMissing = errors.New("易支付未找到该订单")
