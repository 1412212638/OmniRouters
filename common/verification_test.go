package common

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestConsumeCodeWithKeyIsAtomic(t *testing.T) {
	key := t.Name()
	const code = "issued-code"
	RegisterVerificationCodeWithKey(key, code, PasswordResetPurpose)
	t.Cleanup(func() { DeleteKey(key, PasswordResetPurpose) })
	require.False(t, ConsumeCodeWithKey(key, "different-code", PasswordResetPurpose))
	require.True(t, VerifyCodeWithKey(key, code, PasswordResetPurpose))

	const count = 8
	start := make(chan struct{})
	results := make(chan bool, count)
	for range count {
		go func() {
			<-start
			results <- ConsumeCodeWithKey(key, code, PasswordResetPurpose)
		}()
	}
	close(start)
	consumed := 0
	for range count {
		if <-results {
			consumed++
		}
	}
	require.Equal(t, 1, consumed)
	require.False(t, VerifyCodeWithKey(key, code, PasswordResetPurpose))
}

func TestConsumeCodeWithKeyRejectsExpiredCode(t *testing.T) {
	key := t.Name()
	const code = "issued-code"
	verificationMutex.Lock()
	verificationMap[PasswordResetPurpose+key] = verificationValue{
		code: code,
		time: time.Now().Add(-time.Duration(VerificationValidMinutes) * time.Minute),
	}
	verificationMutex.Unlock()
	t.Cleanup(func() { DeleteKey(key, PasswordResetPurpose) })
	require.False(t, ConsumeCodeWithKey(key, code, PasswordResetPurpose))
	require.False(t, VerifyCodeWithKey(key, code, PasswordResetPurpose))
}
