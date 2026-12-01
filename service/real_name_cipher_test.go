package service

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRealNameCipherAuthenticatesStoredIdentity(t *testing.T) {
	t.Setenv("REAL_NAME_ENCRYPTION_KEY", "unit-test-secret")
	const name = "开票测试公司"
	ciphertext, err := EncryptRealName(name)
	require.NoError(t, err)
	plaintext, err := DecryptRealName(ciphertext)
	require.NoError(t, err)
	require.Equal(t, name, plaintext)

	decoded, err := base64.RawURLEncoding.DecodeString(ciphertext)
	require.NoError(t, err)
	decoded[len(decoded)-1] ^= 1
	plaintext, err = DecryptRealName(base64.RawURLEncoding.EncodeToString(decoded))
	require.Error(t, err)
	require.Empty(t, plaintext)

	t.Setenv("REAL_NAME_ENCRYPTION_KEY", "other-unit-test-secret")
	plaintext, err = DecryptRealName(ciphertext)
	require.Error(t, err)
	require.Empty(t, plaintext)
}
