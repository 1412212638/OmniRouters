package common

import (
	"errors"
	"regexp"
	"strings"
)

const SMSOption = "TencentSMSConfig"

type SMSSettings struct {
	Credentials SMSCredentials    `json:"-"`
	Enabled     bool              `json:"enabled"`
	AppID       string            `json:"app_id"`
	Region      string            `json:"region"`
	Sign        string            `json:"sign"`
	Templates   map[string]string `json:"templates"`
	DailyLimit  int               `json:"daily_limit"`
}

var smsID = regexp.MustCompile("^[0-9]{1,20}$")

func ParseSMSSettings(raw string) (SMSSettings, error) {
	var s SMSSettings
	if raw == "" {
		return s, nil
	}
	if err := UnmarshalJsonStr(raw, &s); err != nil {
		return s, err
	}
	if !s.Enabled {
		return s, nil
	}
	if !smsID.MatchString(s.AppID) || strings.TrimSpace(s.Sign) == "" || s.Region == "" || s.DailyLimit < 1 || s.DailyLimit > 1000000 {
		return s, errors.New("请填写短信应用、签名、地域及有效的每日发送上限")
	}
	for _, name := range []string{"register", "login", "reset", "bind", "old"} {
		if !smsID.MatchString(s.Templates[name]) {
			return s, errors.New("请完整填写五个用途的数字模板 ID")
		}
	}
	return s, nil
}
func SMSConfigured(s SMSSettings) bool {
	return s.Enabled && s.Credentials.ID != "" && s.Credentials.Key != ""
}
func SMSSettingsReady(raw string) bool {
	s, err := ParseSMSSettings(raw)
	if err != nil || !s.Enabled {
		return false
	}
	OptionMapRWMutex.RLock()
	sealed, seed := OptionMap[SMSCredentialOption], OptionMap[SMSKeyOption]
	OptionMapRWMutex.RUnlock()
	s.Credentials, err = ResolveSMSCredentials(sealed, seed)
	return err == nil && SMSConfigured(s)
}
func CurrentSMSSettings() SMSSettings {
	OptionMapRWMutex.RLock()
	raw, sealed, seed := OptionMap[SMSOption], OptionMap[SMSCredentialOption], OptionMap[SMSKeyOption]
	OptionMapRWMutex.RUnlock()
	s, err := ParseSMSSettings(raw)
	if err != nil {
		return SMSSettings{}
	}
	s.Credentials, _ = ResolveSMSCredentials(sealed, seed)
	return s
}
