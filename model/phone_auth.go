package model

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var mainlandPhone = regexp.MustCompile("^1[3-9][0-9]{9}$")
var ErrPhoneCode = errors.New("验证码错误或已失效")
var ErrPhoneLimit = errors.New("短信发送次数已达上限，请稍后重试")

func NormalizePhone(s string) string {
	n := strings.TrimPrefix(strings.TrimSpace(s), "+86")
	if !mainlandPhone.MatchString(n) {
		return ""
	}
	return "+86" + n
}
func MaskPhone(p *string) string {
	if p == nil || NormalizePhone(*p) == "" {
		return ""
	}
	n := strings.TrimPrefix(NormalizePhone(*p), "+86")
	return n[:3] + "****" + n[7:]
}

// Challenges and send budgets share the same expiring, cluster-wide storage.
// Slot and digest are keyed hashes; neither phone numbers nor codes are stored here.
type SMSVerification struct {
	Slot      string `gorm:"primaryKey;size:64"`
	Digest    string `gorm:"size:64"`
	Uses      int
	ExpiresAt int64 `gorm:"index"`
}

type PhoneProof struct{ Purpose, Phone, Scope, Code string }

func (p PhoneProof) slot() string {
	return common.GenerateHMAC("sms/code/" + p.Purpose + "/" + p.Phone + "/" + p.Scope)
}
func (p PhoneProof) digest() string { return common.GenerateHMAC(p.slot() + "/" + p.Code) }

func takeSMSBudget(tx *gorm.DB, key string, max int, expires int64) error {
	slot := common.GenerateHMAC("sms/limit/" + key)
	row := SMSVerification{Slot: slot, ExpiresAt: expires}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return err
	}
	r := tx.Model(&SMSVerification{}).Where("slot = ? AND uses < ?", slot, max).UpdateColumn("uses", gorm.Expr("uses + 1"))
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return ErrPhoneLimit
	}
	return nil
}

func IssuePhoneProof(p PhoneProof, ip string, daily int) (PhoneProof, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return p, err
	}
	p.Code = fmt.Sprintf("%06d", value)
	now := time.Now().Unix()
	// Domestic SMS budgets reset at midnight in China (UTC+8).
	const shift = 8 * 3600
	midnight := ((now+shift)/86400+1)*86400 - shift
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("expires_at <= ?", now).Delete(&SMSVerification{}).Error; err != nil {
			return err
		}
		for _, b := range []struct {
			key     string
			max     int
			expires int64
		}{
			{"site", daily, midnight},
			{"ip/" + ip, 50, midnight},
			{"phone/" + p.Phone, 10, midnight},
			{"cooldown/" + p.Phone, 1, now + 60},
		} {
			if err := takeSMSBudget(tx, b.key, b.max, b.expires); err != nil {
				return err
			}
		}
		row := SMSVerification{Slot: p.slot(), Digest: p.digest(), ExpiresAt: now + 300}
		return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slot"}}, DoUpdates: clause.AssignmentColumns([]string{"digest", "expires_at", "uses"})}).Create(&row).Error
	})
	return p, err
}
func CancelPhoneProof(p PhoneProof) error {
	return DB.Where("slot = ? AND digest = ?", p.slot(), p.digest()).Delete(&SMSVerification{}).Error
}

// Commit failed guesses, but consume valid proofs only if the account action commits.
func UsePhoneProofs(proofs []PhoneProof, apply func(*gorm.DB) error) error {
	if len(proofs) == 0 {
		return ErrPhoneCode
	}
	valid := true
	err := DB.Transaction(func(tx *gorm.DB) error {
		for _, p := range proofs {
			var row SMSVerification
			r := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("slot = ? AND expires_at > ? AND uses < 5", p.slot(), time.Now().Unix()).Limit(1).Find(&row)
			if r.Error != nil {
				return r.Error
			}
			if r.RowsAffected == 0 {
				valid = false
				return nil
			}
			if subtle.ConstantTimeCompare([]byte(p.digest()), []byte(row.Digest)) != 1 {
				valid = false
				return tx.Model(&row).UpdateColumn("uses", gorm.Expr("uses + 1")).Error
			}
		}
		for _, p := range proofs {
			r := tx.Where("slot = ? AND digest = ? AND expires_at > ? AND uses < 5", p.slot(), p.digest(), time.Now().Unix()).Delete(&SMSVerification{})
			if r.Error != nil {
				return r.Error
			}
			if r.RowsAffected != 1 {
				return ErrPhoneCode
			}
		}
		return apply(tx)
	})
	if err != nil {
		return err
	}
	if !valid {
		return ErrPhoneCode
	}
	return nil
}
