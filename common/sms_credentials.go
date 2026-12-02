package common

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
	"strings"
)

const SMSCredentialOption = "TencentSMSCredentialSecret"
const SMSKeyOption = "TencentSMSStorageSecret"
const SMSConfiguredOption = "TencentSMSCredentialsConfigured"

type SMSCredentials struct {
	ID    string
	Key   string
	Token string `json:"-"`
}

func smsCipher(seed string) (cipher.AEAD, error) {
	if seed == "" {
		return nil, errors.New("短信凭据密钥不可用")
	}
	key := sha256.Sum256([]byte("TencentSMS/credential/" + seed))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func SealSMSCredentials(c SMSCredentials, seed string) (string, error) {
	prefix := ""
	if stable := smsSiteSecret(); stable != "" {
		seed, prefix = stable, "site."
	}
	box, err := smsCipher(seed)
	if err != nil {
		return "", err
	}
	raw, err := Marshal(c)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, box.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := append(nonce, box.Seal(nil, nonce, raw, nil)...)
	return prefix + base64.RawStdEncoding.EncodeToString(sealed), nil
}

func ResolveSMSCredentials(sealed, seed string) (SMSCredentials, error) {
	if sealed == "" {
		return SMSCredentials{ID: os.Getenv("TENCENTCLOUD_SECRET_ID"), Key: os.Getenv("TENCENTCLOUD_SECRET_KEY"), Token: os.Getenv("TENCENTCLOUD_SESSION_TOKEN")}, nil
	}
	if strings.HasPrefix(sealed, "site.") {
		seed = smsSiteSecret()
		sealed = strings.TrimPrefix(sealed, "site.")
	}
	box, err := smsCipher(seed)
	if err != nil {
		return SMSCredentials{}, err
	}
	raw, err := base64.RawStdEncoding.DecodeString(sealed)
	if err == nil {
		if len(raw) < box.NonceSize() {
			err = errors.New("invalid encrypted secret")
		} else {
			raw, err = box.Open(nil, raw[:box.NonceSize()], raw[box.NonceSize():], nil)
		}
	}
	var c SMSCredentials
	if err != nil || Unmarshal(raw, &c) != nil || c.ID == "" || c.Key == "" {
		return SMSCredentials{}, errors.New("无法读取已保存的短信凭据，请重新保存")
	}
	return c, nil
}

// The database seed survives process restarts for sites without a fixed site secret.
// Existing deployments continue using their configured site key for verification codes.
func smsSiteSecret() string {
	if key := os.Getenv("CRYPTO_SECRET"); key != "" {
		return key
	}
	return os.Getenv("SESSION_SECRET")
}

func SMSProofHMAC(value string) string {
	if smsSiteSecret() == "" {
		OptionMapRWMutex.RLock()
		seed := OptionMap[SMSKeyOption]
		OptionMapRWMutex.RUnlock()
		if seed != "" {
			return GenerateHMACWithKey([]byte(seed), "sms/proof/"+value)
		}
	}
	return GenerateHMAC(value)
}
