package controller

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type smsAccountRequest struct {
	Phone    string `json:"phone"`
	Code     string `json:"code"`
	OldCode  string `json:"old_code"`
	Password string `json:"password"`
	AffCode  string `json:"aff_code"`
}

var errSMSAccount = errors.New("此操作无法完成，请检查账号信息后重试")
var errSMSReauth = errors.New("请重新登录后再绑定手机号")
var sendAccountSMS = service.SendTencentSMS

// Resolve the owner and proof scope on both issue and redemption. A password
// reset or phone change invalidates challenges tied to the old account version.
func smsProof(c *gin.Context, tx *gorm.DB, purpose string, r smsAccountRequest, private bool) (model.PhoneProof, model.User, error) {
	p := model.PhoneProof{Purpose: purpose, Phone: model.NormalizePhone(r.Phone), Code: r.Code}
	var u model.User
	if p.Phone == "" {
		return p, u, errSMSAccount
	}
	if private {
		if purpose != "bind" && purpose != "old" {
			return p, u, errSMSAccount
		}
		identity, ok := middleware.GetAuthIdentity(c)
		sid := identity.SessionID
		if !ok || sid == "" || identity.UserID != c.GetInt("id") || c.GetInt("audit_impersonator_id") != 0 {
			return p, u, errSMSReauth
		}
		if err := tx.Where("id = ? AND status = ?", c.GetInt("id"), common.UserStatusEnabled).First(&u).Error; err != nil {
			return p, u, errSMSAccount
		}
		if identity.UserAuthVersion != u.AuthVersion {
			return p, u, errSMSReauth
		}
		if u.Phone == nil {
			session, err := model.GetUserSessionBySID(sid)
			if err != nil || session.UserID != u.Id || session.ImpersonatorID != 0 || time.Now().Unix()-session.CreatedAt > 600 {
				return p, u, errSMSReauth
			}
		}
		p.Scope = fmt.Sprintf("%d/%d/%s/%s", u.Id, u.AuthVersion, sid, p.Phone)
		if u.Phone != nil && *u.Phone == p.Phone {
			return p, u, errSMSAccount
		}
		if purpose == "old" {
			if u.Phone == nil {
				return p, u, errSMSAccount
			}
			p.Phone = *u.Phone
			p.Code = r.OldCode
		}
		return p, u, nil
	}
	switch purpose {
	case "register":
		if !common.RegisterEnabled {
			return p, u, errSMSAccount
		}
		var count int64
		if err := tx.Unscoped().Model(&u).Where("phone = ?", p.Phone).Count(&count).Error; err != nil {
			return p, u, err
		}
		if count != 0 {
			return p, u, errSMSAccount
		}
	case "login", "reset":
		if err := tx.Where("phone = ? AND status = ?", p.Phone, common.UserStatusEnabled).First(&u).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return p, u, errSMSAccount
			}
			return p, u, err
		}
		p.Scope = fmt.Sprintf("%d/%d", u.Id, u.AuthVersion)
	default:
		return p, u, errSMSAccount
	}
	return p, u, nil
}

func PhoneAccountAction(private, send bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		config := common.CurrentSMSSettings()
		purpose := c.Param("purpose")
		if !common.SMSConfigured(config) || (purpose == "register" && !common.RegisterEnabled) {
			common.ApiError(c, errors.New("短信功能未开启"))
			return
		}
		var r smsAccountRequest
		if err := common.DecodeJson(c.Request.Body, &r); err != nil || model.NormalizePhone(r.Phone) == "" {
			common.ApiError(c, errors.New("请输入有效的中国大陆手机号"))
			return
		}
		proof, u, err := smsProof(c, model.DB, purpose, r, private)
		if err != nil {
			if send && !private && errors.Is(err, errSMSAccount) {
				common.ApiSuccess(c, nil)
				return
			}
			if errors.Is(err, errSMSReauth) {
				common.ApiError(c, err)
				return
			}
			common.ApiError(c, errSMSAccount)
			return
		}
		if send {
			issued, err := model.IssuePhoneProof(proof, c.ClientIP(), config.DailyLimit)
			if err != nil {
				if !private && errors.Is(err, model.ErrPhoneLimit) {
					common.ApiSuccess(c, nil)
				} else if errors.Is(err, model.ErrPhoneLimit) {
					common.ApiError(c, err)
				} else {
					common.ApiError(c, errSMSAccount)
				}
				return
			}
			if err = sendAccountSMS(c.Request.Context(), config, issued); err != nil {
				_ = model.CancelPhoneProof(issued)
				common.SysError("account SMS: " + err.Error())
				if private {
					common.ApiError(c, errors.New("短信发送失败，请稍后重试"))
				} else {
					common.ApiSuccess(c, nil)
				}
				return
			}
			common.ApiSuccess(c, nil)
			return
		}
		if purpose == "old" {
			common.ApiError(c, errSMSAccount)
			return
		}
		if (purpose == "register" || purpose == "reset") && (len(r.Password) < 8 || len(r.Password) > 20) {
			common.ApiError(c, errors.New("密码长度须为8至20字节"))
			return
		}
		proofs := []model.PhoneProof{proof}
		if purpose == "bind" && u.Phone != nil {
			old := proof
			old.Phone = *u.Phone
			old.Purpose = "old"
			old.Code = r.OldCode
			proofs = append(proofs, old)
		}
		inviter := 0
		if purpose == "register" {
			inviter, _ = model.GetUserIdByAffCode(r.AffCode)
		}
		err = model.UsePhoneProofs(proofs, func(tx *gorm.DB) error {
			if purpose == "register" {
				name := "u_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
				u = model.User{Username: name, DisplayName: name, Password: r.Password, Phone: &proof.Phone, Role: common.RoleCommonUser, InviterId: inviter}
				return u.InsertWithTx(tx, inviter)
			}
			var current model.User
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ? AND auth_version = ?", u.Id, common.UserStatusEnabled, u.AuthVersion).First(&current).Error; err != nil {
				return errSMSAccount
			}
			if (u.Phone == nil) != (current.Phone == nil) || (u.Phone != nil && *u.Phone != *current.Phone) {
				return errSMSAccount
			}
			switch purpose {
			case "login":
				return nil
			case "reset":
				hash, err := common.Password2Hash(r.Password)
				if err != nil {
					return err
				}
				if err = tx.Model(&current).UpdateColumn("password", hash).Error; err != nil {
					return err
				}
			case "bind":
				// The normal User model only writes phone on create. Explicit binding uses this guarded update.
				if err := tx.Table("users").Where("id = ?", u.Id).UpdateColumn("phone", proof.Phone).Error; err != nil {
					return err
				}
			}
			_, err := model.IncrementUserAuthVersionWithTx(tx, u.Id)
			return err
		})
		if err != nil {
			if errors.Is(err, model.ErrPhoneCode) {
				common.ApiError(c, err)
			} else {
				common.ApiError(c, errSMSAccount)
			}
			return
		}
		switch purpose {
		case "register":
			u.FinishInsert(inviter)
			finishRegistration(c, u)
		case "login":
			finishPrimaryLogin(u, c)
		default:
			if err := model.PublishUserAuthCache(u.Id); err != nil {
				common.SysError(fmt.Sprintf("refresh user auth cache after SMS %s for user %d: %v", purpose, u.Id, err))
			}
			if purpose == "bind" {
				service.ClearRefreshCookie(c)
			}
			_ = recordSecurityEvent(c, &model.AuditLog{UserId: u.Id, Username: u.Username, Category: model.AuditCategorySecurity, Action: "user.sms." + purpose})
			common.ApiSuccess(c, nil)
		}
	}
}
