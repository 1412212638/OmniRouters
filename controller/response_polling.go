package controller

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/openai"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func StartResponseSettlementPolling(engine *gin.Engine) {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		var nextCleanup time.Time
		for now := range ticker.C {
			pollStoredResponses(engine)
			if now.After(nextCleanup) {
				nextCleanup = now.Add(time.Hour)
				pruneResponseOrigins(now)
			}
		}
	}()
}
func pollStoredResponses(engine *gin.Engine) {
	now := time.Now().Unix()
	var rows []model.ResponseOrigin
	if err := model.DB.Where("billing_state IN ? AND next_poll <= ?", []string{"pending", "settling"}, now).Order("next_poll").Limit(32).Find(&rows).Error; err != nil {
		common.SysError("response settlement scan: " + err.Error())
		return
	}
	var workers sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i := range rows {
		slots <- struct{}{}
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer func() {
				<-slots
				if r := recover(); r != nil {
					common.SysError(fmt.Sprintf("Response settlement worker panic for %s: %v\n%s", rows[i].ResponseID, r, debug.Stack()))
				}
			}()
			row := &rows[i]
			if row.BillingState == "settling" {
				if err := model.MarkResponseForReview(row, "settling", "settlement interrupted"); err != nil {
					common.SysError(err.Error())
				}
				return
			}
			claim := model.DB.Model(row).Where("billing_state = ? AND next_poll <= ?", "pending", now).Update("next_poll", time.Now().Unix()+60)
			if claim.Error != nil || claim.RowsAffected == 0 {
				return
			}

			if err := pollResponse(engine, row); err != nil {
				common.SysError(fmt.Sprintf("response settlement %s: %v", row.ResponseID, err))
			}
		}()
	}
	workers.Wait()
}
func pollResponse(engine *gin.Engine, row *model.ResponseOrigin) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/v1/responses", nil)
	if err != nil {
		return err
	}
	c := gin.CreateTestContextOnly(nil, engine)
	c.Request = req
	if time.Since(time.Unix(row.CreatedAt, 0)) > 24*time.Hour {
		err := service.SettleStoredResponse(c, row, nil)
		if err != nil {
			if auditErr := model.MarkResponseForReview(row, "pending", "unable to release expired reservation"); auditErr != nil {
				common.SysError(auditErr.Error())
			}
		}
		return err
	}
	ch, err := model.GetChannelById(row.ChannelID, true)
	if err != nil {
		return err
	}
	c.Set("previous_response_origin", row)
	if e := middleware.SetupContextForSelectedChannel(c, ch, row.ModelName); e != nil {
		return e
	}
	info := relaycommon.GenRelayInfoResponses(c, &dto.OpenAIResponsesRequest{Model: row.ModelName})
	info.InitChannelMeta(c)
	info.ApiVersion = row.APIVersion
	info.RequestURLPath = "/v1/responses"
	resp, err := openai.DoResponseOperation(ctx, c, info, "GET", "/"+row.ResponseID, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("provider returned HTTP %d", resp.StatusCode)
	}
	var result dto.OpenAIResponsesResponse
	const maxPayload = 128 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPayload+1))
	if err != nil {
		return err
	}
	if len(raw) > maxPayload {
		return fmt.Errorf("response exceeds settlement read limit")
	}
	if err := common.Unmarshal(raw, &result); err != nil {
		return err
	}
	if result.ID != row.ResponseID {
		return fmt.Errorf("provider returned a different response ID")
	}
	status := strings.Trim(string(result.Status), "\"")
	switch status {
	case "completed", "incomplete", "cancelled", "canceled", "failed":
	default:
		return nil
	}
	if result.Usage != nil && !dto.HasOpenAIUsageTokens(result.Usage) {
		counts := gjson.GetManyBytes(raw, "usage.input_tokens", "usage.output_tokens")
		if counts[0].Type != gjson.Number || counts[1].Type != gjson.Number {
			result.Usage = nil
		}
	}
	if result.Usage == nil && (status == "completed" || status == "incomplete") {
		return nil
	}
	return service.SettleStoredResponse(c, row, &result)
}

// Expire routing metadata after the public retrieval window. Unresolved accounts stay available for reconciliation.
func pruneResponseOrigins(now time.Time) {
	var ids []string
	db := model.DB.Model(&model.ResponseOrigin{})
	if err := db.Where("created_at < ? AND billing_state IN ?", now.Add(-30*24*time.Hour).Unix(), []string{"", "settled"}).Limit(500).Pluck("response_id", &ids).Error; err != nil {
		common.SysError(err.Error())
		return
	}
	if len(ids) > 0 {
		if err := model.DB.Where("response_id IN ? AND billing_state IN ?", ids, []string{"", "settled"}).Delete(&model.ResponseOrigin{}).Error; err != nil {
			common.SysError(err.Error())
		}
	}
}
