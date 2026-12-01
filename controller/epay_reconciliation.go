package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

const (
	epayInitialDelay = 2 * time.Minute
	epayUnpaidExpiry = 24 * time.Hour
	epayPollBatch    = 32
)

type epayPollHandler struct{}

func (epayPollHandler) Type() string            { return model.SystemTaskTypeEpayPoll }
func (epayPollHandler) Interval() time.Duration { return time.Minute }
func (epayPollHandler) NewPayload() any         { return nil }
func (epayPollHandler) Enabled() bool {
	if !common.GetEnvOrDefaultBool("EPAY_ORDER_POLL_ENABLED", true) || !isEpayWebhookConfigured() {
		return false
	}
	now := time.Now()
	orders, err := model.DueEpayOrders(context.Background(), now.Unix(), now.Add(-epayInitialDelay).Unix(), 1)
	if err != nil {
		logger.LogWarn(context.Background(), fmt.Sprintf("易支付查单读取待查订单失败: %v", err))
		return false
	}
	return len(orders) > 0
}
func (epayPollHandler) Run(ctx context.Context, task *model.SystemTask, runnerID string) {
	client := GetEpayClient()
	if client == nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, errors.New("易支付商户配置不可用"))
		return
	}
	summary, err := runEpayOrderPoll(ctx, client, epayQueryHTTP, time.Now())
	status := model.SystemTaskStatusSucceeded
	if err != nil {
		status = model.SystemTaskStatusFailed
	}
	finishSystemTaskHandler(task, runnerID, status, summary, err)
}

type epayPollSummary struct {
	Checked int `json:"checked"`
	Paid    int `json:"paid"`
	Expired int `json:"expired"`
	Errors  int `json:"errors"`
}

func runEpayOrderPoll(ctx context.Context, client *epay.Client, httpClient *http.Client, now time.Time) (epayPollSummary, error) {
	var summary epayPollSummary
	orders, err := model.DueEpayOrders(ctx, now.Unix(), now.Add(-epayInitialDelay).Unix(), epayPollBatch)
	if err != nil {
		return summary, err
	}
	for i := range orders {
		if err := ctx.Err(); err != nil {
			return summary, err
		}
		order := &orders[i]
		retry := 5 * time.Minute
		age := now.Sub(time.Unix(order.CreateTime, 0))
		if age >= time.Hour {
			retry = 30 * time.Minute
		}
		if order.Status == common.TopUpStatusExpired {
			retry = 24 * time.Hour
		}
		next := now.Add(retry).Unix()
		claimed, err := model.ScheduleEpayCheck(ctx, order, next)
		if err != nil {
			return summary, err
		}
		if !claimed {
			continue
		}
		summary.Checked++
		state, err := reconcileEpayOrder(ctx, client, httpClient, order, now, next)
		if err != nil {
			summary.Errors++
			logger.LogWarn(ctx, fmt.Sprintf("易支付查单待重试 order_id=%d: %v", order.Id, err))
			continue
		}
		switch state {
		case common.TopUpStatusSuccess:
			summary.Paid++
		case common.TopUpStatusExpired:
			summary.Expired++
		}
	}
	if summary.Errors > 0 {
		return summary, fmt.Errorf("%d 笔易支付查单需要重试", summary.Errors)
	}
	return summary, nil
}

func reconcileEpayOrder(ctx context.Context, client *epay.Client, httpClient *http.Client, order *model.TopUp, now time.Time, next int64) (string, error) {
	if order.Status == common.TopUpStatusSuccess {
		return "", model.FinishEpayPollEvidence(ctx, order)
	}
	fields, err := queryEpayOrder(ctx, client, order.TradeNo, httpClient)
	missing := errors.Is(err, errEpayOrderMissing)
	if err != nil && !missing {
		return "", err
	}
	paidFen := parseEpayPaidFen(fields["money"])
	if !missing && (paidFen <= 0 || paidFen != model.EpayCheckoutFen(order)) {
		return "", errors.New("易支付订单金额与下单金额不一致")
	}
	if missing || fields["status"] == "0" {
		unpaidTooLong := order.CreateTime > 0 && order.CreateTime <= now.Add(-epayUnpaidExpiry).Unix()
		if order.Status == common.TopUpStatusPending && (missing || unpaidTooLong) {
			expired, err := model.ExpireUnpaidEpayOrder(ctx, order, next, now.Add(24*time.Hour).Unix())
			if err != nil || !expired {
				return "", err
			}
			return common.TopUpStatusExpired, nil
		}
		if order.Status == common.TopUpStatusExpired && order.CreateTime <= now.Add(-7*24*time.Hour).Unix() {
			// A negative due time stops routine queries and keeps late callbacks eligible.
			checked := *order
			checked.EpayNextCheckAt = next
			_, err = model.ScheduleEpayCheck(ctx, &checked, -1)
			return "", err
		}
		return "", nil
	}
	if fields["status"] != "1" {
		return "", errors.New("易支付订单状态需要核对")
	}
	// Reject even partially refunded orders when the provider reports a refund
	// alongside status 1. Never infer the payable balance from the nominal price.
	if refund := fields["refundmoney"]; refund != "" && !isZeroEpayAmount(refund) {
		return "", errors.New("易支付订单含退款信息，需要核对")
	}
	LockOrder(order.TradeNo)
	defer UnlockOrder(order.TradeNo)
	confirmation := model.EpayConfirmation{PaidFen: paidFen, Receipt: fields["trade_no"], FromQuery: true, SaveEvidence: operation_setting.IsAccountInvoicingAdminEnabled()}
	done, err := model.ConfirmEpayPayment(order.TradeNo, fields["type"], "", confirmation)
	if err != nil {
		return "", err
	}
	if !done {
		notifyEpaySettlement(order.TradeNo)
	}
	if confirmation.SaveEvidence && order.InvoiceCheckoutFen > 0 && order.OrganizationId == 0 {
		if err = model.FinishEpayPollEvidence(ctx, order); err != nil {
			return "", err
		}
	}
	if done {
		return "", nil
	}
	return common.TopUpStatusSuccess, nil
}

func isZeroEpayAmount(value string) bool { return value == "0" || value == "0.0" || value == "0.00" }
func notifyEpaySettlement(tradeNo string) {
	if topUp := model.GetTopUpByTradeNo(tradeNo); topUp != nil {
		service.TryNotifyTopUpSuccess(topUp, int(model.CalculateTopUpCreditedQuota(topUp)))
		service.CheckMemberTierUpgradeAfterTopUp(topUp.UserId)
	}
}
