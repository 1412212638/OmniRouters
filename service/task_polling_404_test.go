package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

type poll404Adaptor struct {
	sunoFailurePollingAdaptor
	httpStatus int
	status     string
	taskIDs    []string
}

func (a *poll404Adaptor) FetchTask(_ string, _ string, task *model.Task, _ string) (*http.Response, error) {
	a.taskIDs = append(a.taskIDs, task.GetUpstreamTaskID())
	body := `{"status":"running"}`
	if a.httpStatus == http.StatusNotFound {
		body = `{"error":{"code":"TaskNotFound","message":"missing task","token":"private"},"prompt":"private"}`
	}
	return &http.Response{StatusCode: a.httpStatus, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func (a *poll404Adaptor) FetchBatchTasks(baseURL, key string, tasks []*model.Task, proxy string) (*http.Response, error) {
	return a.FetchTask(baseURL, key, tasks[0], proxy)
}

func (a *poll404Adaptor) ParseTaskResult(*model.Task, *http.Response, []byte) (*relaycommon.TaskInfo, error) {
	return &relaycommon.TaskInfo{Status: a.status, Reason: "provider rejected task"}, nil
}

func TestPoll404GraceAndRecovery(t *testing.T) {
	truncate(t)
	const balance, reserved = 10000, 700
	seedUser(t, 501, balance)
	ch := &model.Channel{Id: 501, Type: constant.ChannelTypeDoubaoVideo}
	task := makeTask(501, 501, reserved, 0, BillingSourceWallet, 0)
	task.Platform = "doubao"
	task.SubmitTime = time.Now().Unix() - 4
	task.PrivateData.UpstreamTaskID = "original-id"
	require.NoError(t, task.Insert())
	adaptor := &poll404Adaptor{status: model.TaskStatusInProgress}
	poll := func(status int) *model.Task {
		t.Helper()
		adaptor.httpStatus = status
		var current model.Task
		require.NoError(t, model.DB.First(&current, task.ID).Error)
		require.NoError(t, updateVideoSingleTask(context.Background(), adaptor, ch, "original-id", map[string]*model.Task{"original-id": &current}))
		var stored model.Task
		require.NoError(t, model.DB.First(&stored, task.ID).Error)
		return &stored
	}
	for range 4 {
		saved := poll(404)
		require.Zero(t, saved.PrivateData.Consecutive404)
		require.EqualValues(t, model.TaskStatusInProgress, saved.Status)
		require.Empty(t, saved.FailReason)
		require.JSONEq(t, "{}", string(saved.Data))
	}
	require.NoError(t, model.DB.Model(task).Update("submit_time", time.Now().Unix()-60).Error)
	require.Equal(t, 1, poll(404).PrivateData.Consecutive404)
	require.Zero(t, poll(502).PrivateData.Consecutive404)
	require.Equal(t, 1, poll(404).PrivateData.Consecutive404)
	require.Equal(t, 2, poll(404).PrivateData.Consecutive404)
	require.Zero(t, poll(200).PrivateData.Consecutive404)
	require.Equal(t, 1, poll(404).PrivateData.Consecutive404)
	// An identical in-progress response still has to persist a reset.
	require.Zero(t, poll(200).PrivateData.Consecutive404)
	require.Equal(t, 1, poll(404).PrivateData.Consecutive404)
	adaptor.status = model.TaskStatusSuccess
	saved := poll(200)
	require.EqualValues(t, model.TaskStatusSuccess, saved.Status)
	require.Zero(t, saved.PrivateData.Consecutive404)
	require.Equal(t, 9, saved.PrivateData.Poll404.Count)
	require.Contains(t, saved.PrivateData.Poll404.Response, "TaskNotFound")
	require.NotContains(t, saved.PrivateData.Poll404.Response, "private")
	require.Equal(t, balance, getUserQuota(t, 501))
	require.Equal(t, reserved, saved.Quota)
	require.Zero(t, countLogs(t))
	for _, id := range adaptor.taskIDs {
		require.Equal(t, "original-id", id)
	}
}

func TestPoll404TerminalRefund(t *testing.T) {
	for _, tc := range []struct {
		name       string
		httpStatus int
		attempts   int
		reason     string
	}{
		{"three late misses", 404, 3, "upstream task not found (HTTP 404)"},
		{"gone", 410, 1, "upstream task not found (HTTP 410)"},
		{"explicit failure", 200, 1, "provider rejected task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			truncate(t)
			seedUser(t, 502, 10000)
			seedToken(t, 502, 502, "poll-test", 5000)
			task := makeTask(502, 502, 700, 502, BillingSourceWallet, 0)
			task.Platform = "doubao"
			task.PrivateData.UpstreamTaskID = "original-id"
			task.SubmitTime = time.Now().Unix()
			if tc.attempts > 1 {
				task.SubmitTime -= 90
			}
			require.NoError(t, task.Insert())
			adaptor := &poll404Adaptor{httpStatus: tc.httpStatus, status: model.TaskStatusFailure}
			poll := func(current *model.Task) {
				require.NoError(t, updateVideoSingleTask(context.Background(), adaptor, &model.Channel{Id: 502}, "original-id", map[string]*model.Task{"original-id": current}))
			}
			for i := 1; i <= tc.attempts; i++ {
				var current, stale model.Task
				require.NoError(t, model.DB.First(&current, task.ID).Error)
				require.NoError(t, model.DB.First(&stale, task.ID).Error)
				require.EqualValues(t, model.TaskStatusInProgress, current.Status)
				require.Equal(t, 10000, getUserQuota(t, 502))
				poll(&current)
				if i == tc.attempts {
					poll(&stale)
				}
			}
			var stored model.Task
			require.NoError(t, model.DB.First(&stored, task.ID).Error)
			require.EqualValues(t, model.TaskStatusFailure, stored.Status)
			require.Equal(t, tc.reason, stored.FailReason)
			require.Zero(t, stored.Quota)
			require.Equal(t, 10700, getUserQuota(t, 502))
			require.Equal(t, 5700, getTokenRemainQuota(t, 502))
			require.EqualValues(t, 1, countLogs(t))
		})
	}
}

func TestBatchPoll404UsesEachTaskAge(t *testing.T) {
	truncate(t)
	seedTaskPollingChannel(t, 503, true)
	young := seedPollingTask(t, 503, "young", "up-young")
	old := seedPollingTask(t, 503, "old", "up-old")
	old.SubmitTime = time.Now().UnixMilli()
	old.CreatedAt = time.Now().Unix() - 90
	adaptor := &poll404Adaptor{httpStatus: 404}
	for range 3 {
		require.NoError(t, updateBatchTasks(context.Background(), adaptor, 503, []string{"up-young", "up-old"}, map[string]*model.Task{"up-young": young, "up-old": old}))
	}
	require.EqualValues(t, model.TaskStatusFailure, old.Status)
	require.EqualValues(t, model.TaskStatusInProgress, young.Status)
	require.Zero(t, young.PrivateData.Consecutive404)
	require.Equal(t, 3, young.PrivateData.Poll404.Count)
}

func TestPoll404Diagnostic(t *testing.T) {
	for _, body := range []string{
		`{"error":{"message":"missing Bearer private","api_key":"private","detail":"https://example.org/?token=private"}}`,
		`{"message":"unknown exact-key","data":{"prompt":"private"}}`,
		"missing task\nAuthorization: Bearer private",
		"<html>private</html>",
		`{"message":"private`,
		strings.Repeat("private", maxPoll404BodyBytes),
	} {
		got := poll404Diagnostic(strings.NewReader(body), "exact-key")
		require.NotContains(t, got, "private")
		require.NotContains(t, got, "exact-key")
		require.NotContains(t, got, "\n")
	}
	require.Equal(t, "404 page not found", poll404Diagnostic(strings.NewReader("404 page not found"), ""))
}
