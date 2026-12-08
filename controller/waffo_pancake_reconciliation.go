package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
)

type pancakePollHandler struct{}

func (pancakePollHandler) Type() string            { return model.SystemTaskTypePancakePoll }
func (pancakePollHandler) Interval() time.Duration { return time.Minute }
func (pancakePollHandler) NewPayload() any         { return nil }
func (pancakePollHandler) Enabled() bool {
	if !isWaffoPancakeWebhookConfigured() {
		return false
	}
	orders, err := model.DuePancakeTopUps(context.Background(), time.Now().Unix(), 1)
	if err != nil {
		logger.LogWarn(context.Background(), fmt.Sprintf("Waffo Pancake 读取待查订单失败: %v", err))
	}
	return len(orders) > 0
}
func (pancakePollHandler) Run(ctx context.Context, task *model.SystemTask, runnerID string) {
	summary, err := runPancakeOrderPoll(ctx, time.Now(), service.QueryPancakeTopUp)
	status := model.SystemTaskStatusSucceeded
	if err != nil {
		status = model.SystemTaskStatusFailed
	}
	finishSystemTaskHandler(task, runnerID, status, summary, err)
}

func runPancakeOrderPoll(ctx context.Context, now time.Time, query func(context.Context, *model.TopUp) (string, error)) (epayPollSummary, error) {
	var summary epayPollSummary
	orders, err := model.DuePancakeTopUps(ctx, now.Unix(), 16)
	if err != nil {
		return summary, err
	}
	for i := range orders {
		order := &orders[i]
		retry := 5 * time.Minute
		age := now.Sub(time.Unix(order.CreateTime, 0))
		if age >= 24*time.Hour {
			retry = 24 * time.Hour
		} else if age >= time.Hour {
			retry = 30 * time.Minute
		}
		claimed, err := model.SchedulePancakeCheck(ctx, order, now.Add(retry).Unix())
		if err != nil {
			return summary, err
		}
		if !claimed {
			continue
		}
		summary.Checked++
		checkCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		state, err := query(checkCtx, order)
		cancel()
		if err == nil {
			switch state {
			case common.TopUpStatusSuccess:
				var done bool
				done, err = model.RechargeWaffoPancakeWithResult(order.TradeNo, "")
				if err == nil && !done {
					summary.Paid++
					order.Status = common.TopUpStatusSuccess
					service.TryNotifyTopUpSuccess(order, int(model.CalculateTopUpCreditedQuota(order)))
					service.CheckMemberTierUpgradeAfterTopUp(order.UserId)
				}
			case common.TopUpStatusExpired:
				var changed bool
				changed, err = model.ExpirePancakeOrder(ctx, order.Id)
				if changed && err == nil {
					summary.Expired++
				}
			}
		}
		if err != nil {
			summary.Errors++
			logger.LogWarn(ctx, fmt.Sprintf("Waffo Pancake 查单待核验 order_id=%d: %v", order.Id, err))
		}
	}
	if summary.Errors > 0 {
		return summary, fmt.Errorf("%d 笔 Waffo Pancake 订单需要重试", summary.Errors)
	}
	return summary, nil
}
