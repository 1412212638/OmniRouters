package service

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/stretchr/testify/require"
)

func TestShouldDisableChannelUsesChannelFailureCause(t *testing.T) {
	previousAutoDisable := common.AutomaticDisableChannelEnabled
	common.AutomaticDisableChannelEnabled = true
	t.Cleanup(func() { common.AutomaticDisableChannelEnabled = previousAutoDisable })

	upstreamKey := types.WithOpenAIError(types.OpenAIError{Message: "incorrect API key", Type: "invalid_request_error", Code: "invalid_api_key"}, http.StatusUnauthorized)
	upstreamBusy := types.NewOpenAIError(errors.New("temporarily busy"), types.ErrorCodeBadResponseStatusCode, http.StatusServiceUnavailable)
	for _, tc := range []struct {
		name string
		err  *types.NewAPIError
		want bool
	}{
		{name: "nil"},
		{name: "local request status", err: types.NewErrorWithStatusCode(errors.New("bad input"), types.ErrorCodeConvertRequestFailed, http.StatusUnauthorized)},
		{name: "local request contains keyword", err: types.NewError(errors.New("fetch: Permission denied"), types.ErrorCodeConvertRequestFailed)},
		{name: "channel config", err: types.NewError(errors.New("mapping cycle"), types.ErrorCodeChannelModelMappedError, types.ErrOptionWithSkipRetry()), want: true},
		{name: "upstream status", err: upstreamKey, want: true},
		{name: "upstream keyword", err: types.NewOpenAIError(errors.New("Permission denied"), types.ErrorCodeBadResponseStatusCode, http.StatusForbidden), want: true},
		{name: "adaptor parsed upstream failure", err: types.NewError(errors.New("Your credit balance is too low"), types.ErrorCodeBadResponseBody), want: true},
		{name: "transport keyword", err: types.NewError(errors.New("dial: Permission denied"), types.ErrorCodeDoRequestFailed), want: true},
		{name: "transient transport failure", err: types.NewError(errors.New("deadline exceeded"), types.ErrorCodeDoRequestFailed)},
		{name: "upstream skip retry", err: types.NewError(errors.New("Permission denied"), types.ErrorCodeAwsInvokeError, types.ErrOptionWithSkipRetry())},
		{name: "local status wraps upstream credentials", err: types.NewErrorWithStatusCode(fmt.Errorf("conversion: %w", upstreamKey), types.ErrorCodeInvalidRequest, http.StatusBadRequest), want: true},
		{name: "wrapper contributes local keyword and status", err: types.NewErrorWithStatusCode(fmt.Errorf("Permission denied: %w", upstreamBusy), types.ErrorCodeInvalidRequest, http.StatusUnauthorized)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ShouldDisableChannel(tc.err))
		})
	}
}
