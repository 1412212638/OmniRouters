package service

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
)

const (
	poll404GraceSeconds = 60
	poll404FailureLimit = 3
	maxPoll404BodyBytes = 16 * 1024
)

// The upstream may acknowledge creation before its query endpoint can find
// the task. Keep polling the existing ID on the normal scheduler cadence.
func recordPoll404(ctx context.Context, adaptor TaskPollingAdaptor, tasks []*model.Task, body io.Reader, key string) error {
	now := time.Now().Unix()
	detail := poll404Diagnostic(body, key)
	var firstErr error
	for _, task := range tasks {
		if task == nil || task.Status == model.TaskStatusSuccess || task.Status == model.TaskStatusFailure {
			continue
		}
		private := &task.PrivateData
		if private.Poll404 == nil {
			private.Poll404 = &dto.TaskPoll404{}
		}
		private.Poll404.LastAt = now
		private.Poll404.Count++
		private.Poll404.Response = detail
		private.PollFailures = 0
		submitted := task.SubmitTime
		// Some batch providers overwrite submit_time with a millisecond value.
		if submitted <= 0 || submitted > now {
			submitted = task.CreatedAt
		}
		if submitted > now-poll404GraceSeconds {
			private.Consecutive404 = 0
		} else {
			private.Consecutive404++
		}
		logger.LogWarn(ctx, fmt.Sprintf("task poll HTTP 404 channel_id=%d task=%s consecutive=%d response=%q",
			task.ChannelId, task.TaskID, private.Consecutive404, detail))

		var err error
		if private.Consecutive404 >= poll404FailureLimit {
			err = failTaskFromPoll(ctx, adaptor, task, task.Status, "upstream task not found (HTTP 404)")
		} else {
			_, err = task.UpdateWithStatus(task.Status)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

var poll404Sensitive = regexp.MustCompile(`(?i)\b(?:authorization|bearer|basic|cookie|api[-_ ]?key|token|secret|password|prompt|signature|data:|https?://|sk-)\S*.*|[\w.+-]+@[\w.-]+|[a-z0-9_+/=-]{32,}`)

// Project just the error fields. Never store a provider's full request echo,
// arbitrary nested objects, HTML error pages or truncated JSON.
func poll404Diagnostic(body io.Reader, key string) string {
	raw, err := io.ReadAll(io.LimitReader(body, maxPoll404BodyBytes+1))
	switch {
	case err != nil:
		return "[unreadable response]"
	case len(raw) > maxPoll404BodyBytes:
		return "[oversized response]"
	case !utf8.Valid(raw):
		return "[binary response]"
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return "[empty response]"
	}
	if strings.HasPrefix(text, "<") {
		return "[HTML/XML response]"
	}
	clean := func(value string) string {
		if key != "" {
			value = strings.ReplaceAll(value, key, "***")
		}
		value = strings.Join(strings.Fields(value), " ")
		value = common.MaskSensitiveInfo(poll404Sensitive.ReplaceAllString(value, "***"))
		if chars := []rune(value); len(chars) > 256 {
			return string(chars[:256]) + "…"
		}
		return value
	}
	if !strings.HasPrefix(text, "{") {
		if strings.ContainsAny(text, "{}[]<>") {
			return "[unstructured response]"
		}
		return clean(text)
	}
	var data map[string]any
	if common.Unmarshal(raw, &data) != nil {
		return "[invalid JSON]"
	}
	if nested, ok := data["error"].(map[string]any); ok {
		data = nested
	}
	fields := make(map[string]any)
	for _, name := range []string{"code", "type", "message", "error", "detail", "msg"} {
		switch value := data[name].(type) {
		case string:
			fields[name] = clean(value)
		case float64:
			fields[name] = value
		}
	}
	return common.GetJsonString(fields)
}
