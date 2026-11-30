package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func formatNotifyType(channelId int, status int) string {
	return fmt.Sprintf("%s_%d_%d", dto.NotifyTypeChannelUpdate, channelId, status)
}

// disable & notify
func DisableChannel(channelError types.ChannelError, reason string) {
	common.SysLog(fmt.Sprintf("通道「%s」（#%d）发生错误，准备禁用，原因：%s", channelError.ChannelName, channelError.ChannelId, common.LocalLogPreview(reason)))

	// 检查是否启用自动禁用功能
	if !channelError.AutoBan {
		common.SysLog(fmt.Sprintf("通道「%s」（#%d）未启用自动禁用功能，跳过禁用操作", channelError.ChannelName, channelError.ChannelId))
		return
	}

	success := model.UpdateChannelStatus(channelError.ChannelId, channelError.UsingKey, common.ChannelStatusAutoDisabled, reason)
	if success {
		subject := fmt.Sprintf("通道「%s」（#%d）已被禁用", channelError.ChannelName, channelError.ChannelId)
		content := fmt.Sprintf("通道「%s」（#%d）已被禁用，原因：%s", channelError.ChannelName, channelError.ChannelId, reason)
		if common.IsEmailLanguageEnglish() {
			subject = fmt.Sprintf("Channel \"%s\" (#%d) has been disabled", channelError.ChannelName, channelError.ChannelId)
			content = fmt.Sprintf("Channel \"%s\" (#%d) has been disabled. Reason: %s", channelError.ChannelName, channelError.ChannelId, reason)
		}
		NotifyRootUser(formatNotifyType(channelError.ChannelId, common.ChannelStatusAutoDisabled), subject, content)
	}
}

func EnableChannel(channelId int, usingKey string, channelName string) {
	success := model.UpdateChannelStatus(channelId, usingKey, common.ChannelStatusEnabled, "")
	if success {
		subject := fmt.Sprintf("通道「%s」（#%d）已被启用", channelName, channelId)
		content := fmt.Sprintf("通道「%s」（#%d）已被启用", channelName, channelId)
		if common.IsEmailLanguageEnglish() {
			subject = fmt.Sprintf("Channel \"%s\" (#%d) has been enabled", channelName, channelId)
			content = fmt.Sprintf("Channel \"%s\" (#%d) has been enabled", channelName, channelId)
		}
		NotifyRootUser(formatNotifyType(channelId, common.ChannelStatusEnabled), subject, content)
	}
}

func ShouldDisableChannel(err *types.NewAPIError) bool {
	if !common.AutomaticDisableChannelEnabled || err == nil {
		return false
	}
	// Only the channel, its upstream, or the connection to it can provide
	// evidence for a ban. Request conversion errors may contain user input.
	source := channelFailureCause(err)
	if source == nil {
		return false
	}
	if types.IsChannelError(source) {
		return true
	}
	if types.IsSkipRetryError(err) || types.IsSkipRetryError(source) {
		return false
	}
	if operation_setting.ShouldDisableByStatusCode(source.StatusCode) {
		return true
	}

	lowerMessage := strings.ToLower(source.Error())
	search, _ := AcSearch(lowerMessage, operation_setting.AutomaticDisableKeywords, true)
	return search
}

// Adapters can report an upstream response with a gateway error code, and a
// local wrapper can carry the actual upstream failure as its underlying error.
func channelFailureCause(err *types.NewAPIError) *types.NewAPIError {
	for err != nil {
		if types.IsChannelError(err) || err.GetErrorType() != types.ErrorTypeNewAPIError {
			return err
		}
		switch err.GetErrorCode() {
		case types.ErrorCodeDoRequestFailed, types.ErrorCodeReadResponseBodyFailed, types.ErrorCodeBadResponseStatusCode,
			types.ErrorCodeBadResponse, types.ErrorCodeBadResponseBody, types.ErrorCodeEmptyResponse, types.ErrorCodeAwsInvokeError:
			return err
		}
		var inner *types.NewAPIError
		if !errors.As(err.Unwrap(), &inner) || inner == err {
			return nil
		}
		err = inner
	}
	return nil
}

func ShouldEnableChannel(newAPIError *types.NewAPIError, status int) bool {
	if !common.AutomaticEnableChannelEnabled {
		return false
	}
	if newAPIError != nil {
		return false
	}
	if status != common.ChannelStatusAutoDisabled {
		return false
	}
	return true
}
