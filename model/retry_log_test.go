package model

import (
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRetryLogVisibility(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failures int
		success  bool
	}{
		{"first attempt succeeds", 0, true},
		{"retry succeeds", 2, true},
		{"no more channels", 1, false},
		{"all attempts fail", 6, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Set(common.RequestIdKey, "one-request")
			ctx.Set("username", "buyer")
			var pending PendingErrorLog
			for i := 1; i <= tc.failures; i++ {
				pending.BeginAttempt(ctx)
				ctx.Set(common.UpstreamRequestIdKey, strconv.Itoa(i))
				pending.Capture(ctx, 1, i, "example", "key", "upstream failed", 11, 1, false, "default", NewLogOther())
			}
			ctx.Set(common.UpstreamRequestIdKey, "next")
			wantType, wantAttempts := LogTypeError, tc.failures
			if tc.success {
				pending.BeginAttempt(ctx)
				require.Empty(t, ctx.GetString(common.UpstreamRequestIdKey))
				ctx.Set(common.UpstreamRequestIdKey, "success-id")
				RecordConsumeLog(ctx, 1, RecordConsumeLogParams{TokenId: 11, ModelName: "example", Quota: 20})
				wantType = LogTypeConsume
				wantAttempts++
			}
			pending.Finish(ctx)

			user, total, err := GetUserLogs(1, LogTypeUnknown, 0, 0, "", "", 0, 1, "", "one-request", "")
			require.NoError(t, err)
			require.EqualValues(t, 1, total)
			require.Len(t, user, 1)
			require.Equal(t, wantType, user[0].Type)
			require.Equal(t, "one-request", user[0].RequestId)
			require.Empty(t, user[0].UpstreamRequestId)
			if !tc.success {
				require.Equal(t, tc.failures, user[0].ChannelId)
			}
			key, err := GetLogByTokenId(11)
			require.NoError(t, err)
			require.Len(t, key, 1)
			require.Equal(t, wantType, key[0].Type)
			require.Equal(t, "one-request", key[0].RequestId)
			require.Empty(t, key[0].UpstreamRequestId)
			stat, err := SumUsedQuota(LogTypeUnknown, 0, 0, "", "buyer", "", 0, "", 0)
			require.NoError(t, err)
			require.Equal(t, 1, stat.Rpm)
			require.Equal(t, user[0].Quota, stat.Quota)
			errorStat, err := SumUsedQuota(LogTypeError, 0, 0, "", "buyer", "", 0, "", 0)
			require.NoError(t, err)
			if tc.success {
				require.Zero(t, errorStat.Rpm)
			} else {
				require.Equal(t, 1, errorStat.Rpm)
			}
			adminStat, err := SumUsedQuota(LogTypeError, 0, 0, "", "buyer", "", 0, "")
			require.NoError(t, err)
			require.Equal(t, tc.failures, adminStat.Rpm)

			admin, total, err := GetAllLogs(LogTypeUnknown, 0, 0, "", "", "", 0, 10, 0, "", "one-request", "")
			require.NoError(t, err)
			require.EqualValues(t, wantAttempts, total)
			require.Len(t, admin, wantAttempts)
			if tc.success {
				require.Equal(t, "success-id", admin[0].UpstreamRequestId)
			}
			errors, total, err := GetAllLogs(LogTypeError, 0, 0, "", "", "", 0, 10, 0, "", "one-request", "")
			require.NoError(t, err)
			require.EqualValues(t, tc.failures, total)
			require.Len(t, errors, tc.failures)
			for i, row := range errors {
				require.Equal(t, LogTypeError, row.Type)
				require.Equal(t, strconv.Itoa(tc.failures-i), row.UpstreamRequestId)
			}
		})
	}
}

func TestRetryLogFiltersBeforePagination(t *testing.T) {
	truncateTables(t)
	for _, kind := range []int{LogTypeError, logTypeRetryError, LogTypeConsume, logTypeRetryError} {
		require.NoError(t, createLog(&Log{UserId: 1, OrganizationId: 7, TokenId: 11, Type: kind}))
	}
	for _, userID := range []int{0, 1} {
		rows, total, err := GetOrganizationLogs(7, userID, LogTypeUnknown, 0, 0, "", "", 1, 1, 11)
		require.NoError(t, err)
		require.EqualValues(t, 2, total)
		require.Len(t, rows, 1)
		require.Equal(t, LogTypeError, rows[0].Type)
	}
	rows, total, err := GetPlatformOrganizationLogs(7, 0, 10)
	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Equal(t, LogTypeError, rows[0].Type)
	for _, kind := range []int{LogTypeError, logTypeRetryError} {
		_, total, err = GetUserLogs(1, kind, 0, 0, "", "", 0, 10, "", "", "", 7)
		require.NoError(t, err)
		if kind == LogTypeError {
			require.EqualValues(t, 1, total)
		} else {
			require.Zero(t, total)
		}
	}
}
