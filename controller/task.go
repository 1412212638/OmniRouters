package controller

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay"
	"github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
)

func GetAllTask(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)

	startTimestamp, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	endTimestamp, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	// 解析其他查询参数
	queryParams := model.SyncTaskQueryParams{
		Platform:       constant.TaskPlatform(c.Query("platform")),
		TaskID:         c.Query("task_id"),
		Status:         c.Query("status"),
		Action:         c.Query("action"),
		StartTimestamp: startTimestamp,
		EndTimestamp:   endTimestamp,
		ChannelID:      c.Query("channel_id"),
	}

	items := model.TaskGetAllTasks(pageInfo.GetStartIdx(), pageInfo.GetPageSize(), queryParams)
	total := model.TaskCountAllTasks(queryParams)
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(tasksToDto(items, true))
	common.ApiSuccess(c, pageInfo)
}

func GetUserTask(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)

	userId := c.GetInt("id")

	startTimestamp, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	endTimestamp, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)

	queryParams := model.SyncTaskQueryParams{
		OrganizationID: common.GetContextKeyInt(c, constant.ContextKeyOrganizationId),
		Platform:       constant.TaskPlatform(c.Query("platform")),
		TaskID:         c.Query("task_id"),
		Status:         c.Query("status"),
		Action:         c.Query("action"),
		StartTimestamp: startTimestamp,
		EndTimestamp:   endTimestamp,
	}

	items := model.TaskGetAllUserTask(userId, pageInfo.GetStartIdx(), pageInfo.GetPageSize(), queryParams)
	total := model.TaskCountAllUserTask(userId, queryParams)
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(tasksToDto(items, false))
	common.ApiSuccess(c, pageInfo)
}

func tasksToDto(tasks []*model.Task, isAdmin bool) []*dto.TaskDto {
	var userIdMap map[int]*model.UserBase
	if isAdmin {
		userIdMap = make(map[int]*model.UserBase)
		userIds := types.NewSet[int]()
		for _, task := range tasks {
			userIds.Add(task.UserId)
		}
		for _, userId := range userIds.Items() {
			cacheUser, err := model.GetUserCache(userId)
			if err == nil {
				userIdMap[userId] = cacheUser
			}
		}
	}
	result := make([]*dto.TaskDto, len(tasks))
	for i, task := range tasks {
		if isAdmin {
			if user, ok := userIdMap[task.UserId]; ok {
				task.Username = user.Username
			}
		}
		result[i] = relay.TaskModel2Dto(task)
		if isAdmin {
			if task.PrivateData.Execution != nil {
				result[i].UpstreamRequestID = task.PrivateData.Execution.UpstreamRequestID
			}
			result[i].Poll404 = task.PrivateData.Poll404
			if task.Platform == "doubao" && len(task.PrivateData.PluginState) > 0 {
				var state struct {
					Billing struct {
						Pending bool `json:"reconciliation_pending"`
					} `json:"billing"`
				}
				if common.Unmarshal(task.PrivateData.PluginState, &state) == nil {
					result[i].ReconciliationPending = state.Billing.Pending
				}
			}
		} else {
			properties := task.Properties
			properties.UpstreamModelName = ""
			result[i].Properties = properties
			if task.Platform == "magi" {
				// Native task data contains private artifact paths or signed URLs.
				result[i].Data = nil
				continue
			}
			if task.Properties.UpstreamModelName != "" && task.Properties.UpstreamModelName != task.Properties.OriginModelName {
				result[i].Data = sanitizeUserTaskData(task.Data, task.Properties.UpstreamModelName, task.Properties.OriginModelName)
				result[i].FailReason = strings.ReplaceAll(task.FailReason, task.Properties.UpstreamModelName, task.Properties.OriginModelName)
			}
			result[i].Data = sanitizeUserTaskProviderFields(result[i].Data)
		}
		if string(task.Platform) == "astraflow" && task.Action == "omni_video" {
			result[i].Data = omitOmniTaskMedia(result[i].Data)
		}
	}
	return result
}

func sanitizeUserTaskProviderFields(data json.RawMessage) json.RawMessage {
	if len(data) == 0 || !common.IsValidJSON(data) {
		return data
	}
	var value any
	if err := common.Unmarshal(data, &value); err != nil {
		return data
	}
	changed := false
	var visit func(any)
	visit = func(item any) {
		switch typed := item.(type) {
		case map[string]any:
			for key, child := range typed {
				switch strings.ToLower(strings.TrimSpace(key)) {
				case "u_trace_id", "trace_id", "x_trace_id", "x_oneapi_request_id", "upstream_request_id":
					delete(typed, key)
					changed = true
				default:
					visit(child)
				}
			}
		case []any:
			for _, child := range typed {
				visit(child)
			}
		}
	}
	visit(value)
	if !changed {
		return data
	}
	encoded, err := common.Marshal(value)
	if err != nil {
		return data
	}
	return encoded
}

// Native retrieval keeps the full interaction. Dashboard lists must not carry
// megabytes of Base64 input/output media (for administrators or users).
func omitOmniTaskMedia(data json.RawMessage) json.RawMessage {
	var value any
	if common.Unmarshal(data, &value) != nil {
		return json.RawMessage("null")
	}
	var visit func(any)
	visit = func(item any) {
		switch typed := item.(type) {
		case map[string]any:
			if typed["type"] == "video" || typed["type"] == "image" || typed["type"] == "audio" {
				delete(typed, "data")
			}
			for _, child := range typed {
				visit(child)
			}
		case []any:
			for _, child := range typed {
				visit(child)
			}
		}
	}
	visit(value)
	encoded, err := common.Marshal(value)
	if err != nil {
		return json.RawMessage("null")
	}
	return encoded
}

func sanitizeUserTaskData(data json.RawMessage, upstreamModelName, publicModelName string) json.RawMessage {
	if len(data) == 0 {
		return data
	}
	if !common.IsValidJSON(data) {
		// Do not expose an unparseable provider payload on the user-facing path.
		return json.RawMessage("null")
	}
	return sanitizeTaskDataValue(data, upstreamModelName, publicModelName)
}

func sanitizeTaskDataValue(raw json.RawMessage, upstreamModelName, publicModelName string) json.RawMessage {
	switch common.GetJsonType(raw) {
	case "object":
		var object map[string]json.RawMessage
		if err := common.Unmarshal(raw, &object); err != nil {
			return raw
		}
		for key, value := range object {
			switch strings.ToLower(key) {
			case "upstream_model", "upstream_model_name", "actual_model":
				delete(object, key)
				continue
			case "model", "model_name":
				if common.GetJsonType(value) == "string" {
					if encoded, err := common.Marshal(publicModelName); err == nil {
						object[key] = encoded
						continue
					}
				}
			}
			object[key] = sanitizeTaskDataValue(value, upstreamModelName, publicModelName)
		}
		encoded, err := common.Marshal(object)
		if err == nil {
			return encoded
		}
	case "array":
		var array []json.RawMessage
		if err := common.Unmarshal(raw, &array); err != nil {
			return raw
		}
		for i, value := range array {
			array[i] = sanitizeTaskDataValue(value, upstreamModelName, publicModelName)
		}
		encoded, err := common.Marshal(array)
		if err == nil {
			return encoded
		}
	case "string":
		var value string
		if err := common.Unmarshal(raw, &value); err == nil && upstreamModelName != "" && strings.Contains(value, upstreamModelName) {
			if encoded, marshalErr := common.Marshal(strings.ReplaceAll(value, upstreamModelName, publicModelName)); marshalErr == nil {
				return encoded
			}
		}
	}
	return raw
}
