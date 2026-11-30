package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fullProgressPollingAdaptor struct {
	status string
	polls  int
}

func (*fullProgressPollingAdaptor) Init(*relaycommon.RelayInfo) {}

func (a *fullProgressPollingAdaptor) FetchTask(string, string, *model.Task, string) (*http.Response, error) {
	a.polls++
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
}

func (a *fullProgressPollingAdaptor) ParseTaskResult(task *model.Task, _ *http.Response, _ []byte) (*relaycommon.TaskInfo, error) {
	return &relaycommon.TaskInfo{TaskID: task.GetUpstreamTaskID(), Status: a.status, Progress: "100%"}, nil
}

func (*fullProgressPollingAdaptor) AdjustBillingOnComplete(task *model.Task, _ *relaycommon.TaskInfo) int {
	if task.Status == model.TaskStatusSuccess {
		return task.Quota + 50
	}
	return 0
}

func TestRunTaskPollingOnceAtFullProgress(t *testing.T) {
	oldFactory, oldLimit, oldTimeout := GetTaskAdaptorFunc, constant.TaskQueryLimit, constant.TaskTimeoutMinutes
	oldMemoryCache := common.MemoryCacheEnabled
	t.Cleanup(func() {
		GetTaskAdaptorFunc, constant.TaskQueryLimit, constant.TaskTimeoutMinutes = oldFactory, oldLimit, oldTimeout
		common.MemoryCacheEnabled = oldMemoryCache
	})
	constant.TaskQueryLimit, constant.TaskTimeoutMinutes = 10, 4320
	common.MemoryCacheEnabled = false
	require.NoError(t, model.DB.AutoMigrate(&model.TaskCallback{}))

	const initialBalance, reserved = 10_000, 1_200
	for _, tc := range []struct {
		name       string
		status     string
		expired    bool
		finalQuota int
		balance    int
		polls      int
	}{
		{"success", model.TaskStatusSuccess, false, reserved + 50, initialBalance - 50, 2},
		{"failure", model.TaskStatusFailure, false, 0, initialBalance + reserved, 2},
		{"timeout", model.TaskStatusFailure, true, 0, initialBalance + reserved, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			truncate(t)
			seedUser(t, 405, initialBalance)
			seedChannel(t, 405)
			task := makeTask(405, 405, reserved, 0, BillingSourceWallet, 0)
			task.Platform = "kling"
			task.SubmitTime = time.Now().Unix()
			task.PrivateData.UpstreamTaskID = "upstream_full_progress"
			require.NoError(t, model.DB.Create(task).Error)
			adaptor := &fullProgressPollingAdaptor{status: model.TaskStatusInProgress}
			GetTaskAdaptorFunc = func(constant.TaskPlatform) TaskPollingAdaptor { return adaptor }

			ctx := context.Background()
			require.Equal(t, 1, RunTaskPollingOnce(ctx, nil).UnfinishedTasks)
			var saved model.Task
			require.NoError(t, model.DB.First(&saved, task.ID).Error)
			require.Equal(t, "100%", saved.Progress)
			require.Zero(t, saved.FinishTime)
			require.True(t, model.HasTaskPollingWork())
			require.Equal(t, initialBalance, getUserQuota(t, 405))
			require.Zero(t, countLogs(t))

			if tc.expired {
				require.NoError(t, model.DB.Model(task).Update("submit_time", time.Now().Add(-73*time.Hour).Unix()).Error)
			}
			adaptor.status = tc.status
			RunTaskPollingOnce(ctx, nil)
			require.NoError(t, model.DB.First(&saved, task.ID).Error)
			assert.EqualValues(t, tc.status, saved.Status)
			assert.NotZero(t, saved.FinishTime)
			assert.Equal(t, tc.finalQuota, saved.Quota)
			assert.Equal(t, tc.balance, getUserQuota(t, 405))
			assert.EqualValues(t, 1, countLogs(t))

			assert.False(t, model.HasTaskPollingWork())
			assert.Zero(t, RunTaskPollingOnce(ctx, nil).UnfinishedTasks)
			assert.Equal(t, tc.polls, adaptor.polls)
			assert.Equal(t, tc.balance, getUserQuota(t, 405))
			assert.EqualValues(t, 1, countLogs(t))
		})
	}
}
