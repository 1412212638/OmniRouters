package service

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/stretchr/testify/require"
)

type gatedPollAdaptor struct {
	taskPollingFetchAdaptor
	started chan string
	release chan struct{}
}

func (a *gatedPollAdaptor) FetchTask(url, key string, task *model.Task, proxy string) (*http.Response, error) {
	a.started <- task.TaskID
	<-a.release
	return a.taskPollingFetchAdaptor.FetchTask(url, key, task, proxy)
}

func TestChannelPollingConcurrency(t *testing.T) {
	truncate(t)
	ch := &model.Channel{Id: 302, Type: constant.ChannelTypeKling, Name: "poll"}
	ch.SetOtherSettings(dto.ChannelOtherSettings{TaskPollingConcurrency: 2, DisableTaskPollingSleep: true})
	require.NoError(t, model.DB.Create(ch).Error)
	ids := []string{"first", "second", "third", "fourth"}
	tasks := make(map[string]*model.Task)
	for _, id := range ids {
		tasks[id] = seedPollingTask(t, ch.Id, id, id)
	}
	started := make(chan string, len(ids))
	release := make(chan struct{}, len(ids))
	previous := GetTaskAdaptorFunc
	GetTaskAdaptorFunc = func(constant.TaskPlatform) TaskPollingAdaptor {
		return &gatedPollAdaptor{started: started, release: release}
	}
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		done <- UpdateVideoTasks(ctx, "kling", map[int][]string{ch.Id: ids}, tasks)
		close(done)
	}()
	defer func() {
		cancel()
		close(release)
		<-done
		GetTaskAdaptorFunc = previous
	}()
	next := func() string {
		select {
		case id := <-started:
			return id
		case <-time.After(2 * time.Second):
			t.Fatal("polling worker did not start")
			return ""
		}
	}
	require.ElementsMatch(t, ids[:2], []string{next(), next()})
	select {
	case extra := <-started:
		t.Fatalf("unexpected third concurrent query: %s", extra)
	case <-time.After(50 * time.Millisecond):
	}
	release <- struct{}{}
	require.Equal(t, "third", next())
	cancel()
	release <- struct{}{}
	release <- struct{}{}
	require.ErrorIs(t, <-done, context.Canceled)
	require.Empty(t, started)
}

func TestTaskPollingRotatesUnchangedTasksAcrossPasses(t *testing.T) {
	truncate(t)
	require.NoError(t, model.DB.AutoMigrate(&model.TaskCallback{}))
	previous, limit := GetTaskAdaptorFunc, constant.TaskQueryLimit
	t.Cleanup(func() { GetTaskAdaptorFunc, constant.TaskQueryLimit = previous, limit })
	constant.TaskQueryLimit = 1000
	seedTaskPollingChannel(t, 401, true)
	adaptor := &taskPollingFetchAdaptor{}
	GetTaskAdaptorFunc = func(constant.TaskPlatform) TaskPollingAdaptor { return adaptor }
	now := time.Now().Unix() - 60
	tasks := make([]model.Task, 1002)
	for i := range tasks {
		tasks[i] = model.Task{
			ChannelId: 401, Platform: "kling", TaskID: fmt.Sprintf("task_%04d", i),
			CreatedAt: now, SubmitTime: now, UpdatedAt: now, StartTime: now,
			Status: model.TaskStatusInProgress, Progress: "30%",
		}
	}
	require.NoError(t, model.DB.CreateInBatches(&tasks, 40).Error)
	require.Equal(t, 1000, RunTaskPollingOnce(t.Context(), nil).UnfinishedTasks)
	require.Equal(t, 1000, adaptor.fetchCount())
	var first model.Task
	require.NoError(t, model.DB.First(&first, tasks[0].ID).Error)
	require.Positive(t, first.LastPolledAt)
	// A stale status writer must not reset the scheduler timestamp.
	won, err := tasks[0].UpdateWithStatus(model.TaskStatusInProgress)
	require.NoError(t, err)
	require.True(t, won)
	require.NoError(t, model.DB.First(&first, tasks[0].ID).Error)
	require.Positive(t, first.LastPolledAt)
	previousUpdate := first.UpdatedAt
	require.Equal(t, 1000, RunTaskPollingOnce(t.Context(), nil).UnfinishedTasks)
	require.Equal(t, []string{"task_1000", "task_1001", "task_0000"}, adaptor.fetchedTaskIDs()[1000:1003])
	require.NoError(t, model.DB.First(&first, tasks[0].ID).Error)
	require.Equal(t, previousUpdate, first.UpdatedAt)
}
