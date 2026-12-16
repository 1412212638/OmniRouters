package controller

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay"
	relaychannel "github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func beginMagiSubmission(c *gin.Context, info *relaycommon.RelayInfo) (*model.MagiSubmission, bool) {
	reject := func(status int, message string) (*model.MagiSubmission, bool) {
		respondTaskError(c, service.TaskErrorWrapperLocal(errors.New(message), "magi_submission_error", status))
		return nil, true
	}
	key := c.GetHeader("Idempotency-Key")
	if len(key) > 256 || len(c.Request.Header.Values("Idempotency-Key")) != 1 || strings.TrimSpace(key) == "" {
		return reject(http.StatusBadRequest, "invalid Idempotency-Key")
	}
	request, ok := c.Get("task_request")
	body, err := common.Marshal(request)
	if !ok || err != nil {
		return reject(http.StatusBadRequest, "invalid request body")
	}
	bodyHash := fmt.Sprintf("%x", sha256.Sum256(body))
	claim, created, err := model.ClaimMagiSubmission(info.UserId, info.OrganizationId, key, bodyHash)
	if err != nil {
		return reject(http.StatusInternalServerError, "unable to reserve submission")
	}
	if created {
		info.PublicTaskID = claim.TaskID
		return claim, false
	}
	if claim.BodyHash != bodyHash {
		return reject(http.StatusBadRequest, "Idempotency-Key already used with another request")
	}
	task, exists, err := model.GetByTaskId(info.UserId, claim.TaskID, info.OrganizationId)
	if err != nil {
		return reject(http.StatusInternalServerError, "unable to read submission")
	}
	if !exists || task.Platform != "magi" {
		return reject(http.StatusConflict, "submission pending or outcome unknown")
	}
	presentTaskSubmission(c, &taskSubmissionOutcome{Task: task, RelayInfo: info})
	return nil, true
}

func serveMagiContent(c *gin.Context, task *model.Task) {
	ch, err := model.CacheGetChannel(task.ChannelId)
	if err != nil || ch == nil {
		c.Status(http.StatusBadGateway)
		return
	}
	descriptor, err := magiContentRequest(task, ch)
	if err != nil || descriptor == nil {
		c.Status(http.StatusBadGateway)
		return
	}
	if descriptor.Credentialless {
		proxyTaskArtifact(c, descriptor.URL, descriptor)
		return
	}
	// Only the channel's exact DMC artifact endpoint can receive its key.
	base := strings.TrimRight(ch.GetBaseURL(), "/")
	expected := strings.TrimSuffix(base, "/miga") + "/v1/tasks/" + task.GetUpstreamTaskID() + "/artifacts/video/content"
	if !strings.HasSuffix(base, "/miga") || descriptor.URL != expected {
		c.Status(http.StatusBadGateway)
		return
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, expected, nil)
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	req.Header.Set("Authorization", descriptor.Headers["Authorization"])
	client, err := service.GetHttpClientWithProxySettings(ch.GetSetting().Proxy, ch.GetSetting())
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	direct := *client
	direct.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := direct.Do(req)
	if err != nil {
		c.Status(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 3 {
		location, err := resp.Location()
		if err != nil {
			c.Status(http.StatusBadGateway)
			return
		}
		proxyTaskArtifact(c, location.String(), nil)
		return
	}
	if resp.StatusCode/100 != 2 {
		c.Status(http.StatusBadGateway)
		return
	}
	writeTaskArtifact(c, resp)
}

func magiContentRequest(task *model.Task, ch *model.Channel) (*relaychannel.TaskContentRequest, error) {
	adaptor := relay.GetTaskAdaptor(task.Platform)
	provider, ok := adaptor.(relaychannel.TaskContentRequestProvider)
	if !ok || task.PrivateData.Key == "" {
		return nil, fmt.Errorf("MAGI task credentials unavailable")
	}
	base := strings.TrimRight(ch.GetBaseURL(), "/")
	key := task.PrivateData.Key
	adaptor.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelType: ch.Type, ChannelId: ch.Id, ChannelBaseUrl: base, ApiKey: key, ChannelSetting: ch.GetSetting(),
	}})
	// Official download links expire after an hour. Refresh only the in-memory
	// result on demand, without going through settlement or changing the task.
	if !strings.HasSuffix(base, "/miga") && magiURLExpired(task) {
		resp, err := adaptor.FetchTask(base, key, task, ch.GetSetting().Proxy)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		const maxResponse = 1 << 20
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
		if err != nil || len(body) > maxResponse || resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("MAGI refresh failed")
		}
		result, err := adaptor.ParseTaskResult(task, resp, body)
		if err != nil || result.Status != model.TaskStatusSuccess {
			return nil, fmt.Errorf("MAGI video unavailable")
		}
		refreshed := *task
		refreshed.Data = body
		task = &refreshed
	}
	return provider.BuildContentRequest(task, "video", relaychannel.TaskArtifactClientRequest{Method: http.MethodGet})
}

func magiURLExpired(task *model.Task) bool {
	var data struct {
		Output struct {
			Expires string `json:"urlExpiresAt"`
		} `json:"output"`
	}
	if common.Unmarshal(task.Data, &data) == nil {
		if expiry, err := time.Parse(time.RFC3339, data.Output.Expires); err == nil {
			return time.Until(expiry) < time.Minute
		}
	}
	return time.Since(time.Unix(task.FinishTime, 0)) >= 55*time.Minute
}
