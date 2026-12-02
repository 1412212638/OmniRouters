package model

import (
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A blank pair preserves the credential in the database even if a different
// node has just rotated it and this node hasn't polled for new options yet.
func SaveSMSSettings(raw, id, key string) error {
	cfg, err := common.ParseSMSSettings(raw)
	if err != nil {
		return err
	}
	id, key = strings.TrimSpace(id), strings.TrimSpace(key)
	if (id == "") != (key == "") || len(id) > 256 || len(key) > 256 {
		return errors.New("请同时填写有效的 SecretId 和 SecretKey")
	}
	public, err := common.Marshal(cfg)
	if err != nil {
		return err
	}
	var seed, sealed Option
	err = DB.Transaction(func(tx *gorm.DB) error {
		settings := Option{Key: common.SMSOption}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&settings).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(&Option{Key: common.SMSOption}).First(&settings).Error; err != nil {
			return err
		}
		if err := tx.Where(&Option{Key: common.SMSKeyOption}).Limit(1).Find(&seed).Error; err != nil {
			return err
		}
		if err := tx.Where(&Option{Key: common.SMSCredentialOption}).Limit(1).Find(&sealed).Error; err != nil {
			return err
		}
		if id != "" {
			if seed.Value == "" {
				value, err := common.GenerateRandomKey(48)
				if err != nil {
					return err
				}
				seed = Option{Key: common.SMSKeyOption, Value: value}
				if err := tx.Save(&seed).Error; err != nil {
					return err
				}
			}
			value, err := common.SealSMSCredentials(common.SMSCredentials{ID: id, Key: key}, seed.Value)
			if err != nil {
				return err
			}
			sealed = Option{Key: common.SMSCredentialOption, Value: value}
			if err := tx.Save(&sealed).Error; err != nil {
				return err
			}
		}
		if cfg.Enabled {
			credentials, err := common.ResolveSMSCredentials(sealed.Value, seed.Value)
			if err != nil {
				return err
			}
			if credentials.ID == "" || credentials.Key == "" {
				return errors.New("请先填写腾讯云 SecretId 和 SecretKey")
			}
		}
		settings.Value = string(public)
		return tx.Save(&settings).Error
	})
	if err != nil {
		return err
	}
	common.OptionMapRWMutex.Lock()
	defer common.OptionMapRWMutex.Unlock()
	common.OptionMap[common.SMSOption] = string(public)
	common.OptionMap[common.SMSKeyOption] = seed.Value
	common.OptionMap[common.SMSCredentialOption] = sealed.Value
	return nil
}
