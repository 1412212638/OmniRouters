package model

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"gorm.io/gorm"
)

func GetOrganizationTokens(organizationId int) ([]*Token, error) {
	var tokens []*Token
	err := DB.Where("organization_id = ?", organizationId).Order("id desc").Find(&tokens).Error
	return tokens, err
}

func GetOrganizationToken(organizationId, tokenId int) (*Token, error) {
	var token Token
	err := DB.Where("organization_id = ? AND id = ?", organizationId, tokenId).First(&token).Error
	return &token, err
}

func CreateOrganizationToken(organizationId, userId int, name string, requestedGroup ...string) (*Token, error) {
	name = strings.TrimSpace(name)
	if organizationId <= 0 || userId <= 0 || (name == "" || len(name) > 50) {
		return nil, errors.New("invalid organization token arguments")
	}
	key, err := common.GenerateKey()
	if err != nil {
		return nil, err
	}
	token := &Token{UserId: userId, OrganizationId: organizationId, Name: name, Key: key,
		Status: common.TokenStatusEnabled, CreatedTime: common.GetTimestamp(), AccessedTime: 0,
		ExpiredTime: -1, UnlimitedQuota: true, KeyType: TokenKeyTypeGeneral,
		AllowUserQuotaQuery: false}
	if err := DB.Transaction(func(tx *gorm.DB) error {
		organization, err := lockActiveOrganization(tx, organizationId)
		if err != nil {
			return err
		}
		token.Group = organization.Group
		if len(requestedGroup) > 0 && requestedGroup[0] != "" {
			if !organization.AllowsGroup(requestedGroup[0]) {
				return errors.New("group is not available to the organization")
			}
			token.Group = requestedGroup[0]
		}
		var active OrganizationMember
		if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, userId, OrganizationMemberActive).First(&active).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&Token{}).Where("organization_id = ? AND user_id = ?", organizationId, userId).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(operation_setting.GetMaxUserTokens()) {
			return errors.New("organization token count limit reached")
		}
		if err := tx.Create(token).Error; err != nil {
			return err
		}
		return RecordOrganizationActivity(tx, organizationId, userId, "key_created", token.Id, map[string]any{"name": name, "group": token.Group})
	}); err != nil {
		return nil, err
	}
	return token, nil
}

func mutateOrganizationToken(organizationId, tokenId, actorId int, change func(*gorm.DB, *Organization, *Token) error) (*Token, error) {
	var token Token
	err := DB.Transaction(func(tx *gorm.DB) error {
		org, err := lockActiveOrganization(tx, organizationId)
		if err != nil {
			return err
		}
		var actor OrganizationMember
		if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, actorId, OrganizationMemberActive).First(&actor).Error; err != nil {
			return err
		}
		if err := tx.Where("organization_id = ? AND id = ?", organizationId, tokenId).First(&token).Error; err != nil {
			return err
		}
		if token.UserId != actorId && !OrganizationCanManage(actor.Role) {
			return errors.New("organization token permission required")
		}
		if err := invalidateTokenCacheForMutation(token.Key); err != nil {
			return err
		}
		return change(tx, org, &token)
	})
	return &token, err
}

func UpdateOrganizationToken(organizationId, tokenId, actorId int, name *string, status *int, requestedGroup ...*string) (*Token, error) {
	return mutateOrganizationToken(organizationId, tokenId, actorId, func(tx *gorm.DB, org *Organization, token *Token) error {
		oldGroup := token.Group
		if len(requestedGroup) > 0 && requestedGroup[0] != nil {
			group := *requestedGroup[0]
			if group == "" {
				group = org.Group
			}
			if !org.AllowsGroup(group) {
				return errors.New("group is not available to the organization")
			}
			token.Group = group
		}
		oldName, oldStatus := token.Name, token.Status
		if name != nil {
			token.Name = strings.TrimSpace(*name)
			if token.Name == "" || len(token.Name) > 50 {
				return errors.New("invalid token name")
			}
		}
		if status != nil {
			if *status != common.TokenStatusEnabled && *status != common.TokenStatusDisabled {
				return errors.New("invalid token status")
			}
			if *status == common.TokenStatusEnabled {
				var active OrganizationMember
				if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, token.UserId, OrganizationMemberActive).First(&active).Error; err != nil {
					return errors.New("token creator is no longer an active organization member")
				}
			}
			token.Status = *status
		}
		if oldName == token.Name && oldStatus == token.Status && oldGroup == token.Group {
			return nil
		}
		if err := tx.Model(token).Select("name", "status", "group").Updates(token).Error; err != nil {
			return err
		}
		return RecordOrganizationActivity(tx, organizationId, actorId, "key_updated", tokenId, map[string]any{"old_group": oldGroup, "group": token.Group, "old_name": oldName, "name": token.Name, "old_status": oldStatus, "status": token.Status})
	})
}

func DeleteOrganizationToken(organizationId, tokenId, actorId int) error {
	_, err := mutateOrganizationToken(organizationId, tokenId, actorId, func(tx *gorm.DB, _ *Organization, token *Token) error {
		if err := tx.Delete(token).Error; err != nil {
			return err
		}
		return RecordOrganizationActivity(tx, organizationId, actorId, "key_deleted", tokenId, map[string]any{"name": token.Name})
	})
	return err
}

func RemoveOrganizationMembership(organizationId, actorUserId, userId int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if _, err := lockActiveOrganization(tx, organizationId); err != nil {
			return err
		}
		var actor OrganizationMember
		if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, actorUserId, OrganizationMemberActive).First(&actor).Error; err != nil {
			return err
		}
		var member OrganizationMember
		if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, userId, OrganizationMemberActive).First(&member).Error; err != nil {
			return err
		}
		if member.Role == OrganizationMemberOwner {
			return errors.New("organization owner cannot be removed")
		}
		if actorUserId != userId && (!OrganizationCanManage(actor.Role) || (member.Role == OrganizationMemberAdmin && actor.Role != OrganizationMemberOwner)) {
			return errors.New("organization member management permission required")
		}
		var tokens []Token
		if err := tx.Where("organization_id = ? AND user_id = ?", organizationId, userId).Find(&tokens).Error; err != nil {
			return err
		}
		if err := invalidateTokensCache(tokens); err != nil {
			return err
		}
		if err := tx.Model(&member).Updates(map[string]interface{}{"status": OrganizationMemberRemoved, "updated_at": common.GetTimestamp()}).Error; err != nil {
			return err
		}
		if err := tx.Model(&Token{}).Where("organization_id = ? AND user_id = ?", organizationId, userId).Update("status", common.TokenStatusDisabled).Error; err != nil {
			return err
		}
		action := "member_removed"
		if actorUserId == userId {
			action = "member_left"
		}
		return RecordOrganizationActivity(tx, organizationId, actorUserId, action, userId, nil)
	})
}

func TransferUserQuotaToOrganization(organizationId, userId, quota int) error {
	return TransferOrganizationQuotaOnce(organizationId, userId, quota, "")
}

func TransferOrganizationQuotaOnce(organizationId, userId, quota int, requestId string) error {
	if len(requestId) > 64 {
		return errors.New("invalid transfer request ID")
	}
	var key *string
	if requestId != "" {
		v := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%s", organizationId, userId, requestId))))
		key = &v
	}
	if quota <= 0 {
		return errors.New("quota must be positive")
	}
	if err := common.ValidateWalletQuota(quota); err != nil {
		return err
	}
	member, err := GetOrganizationMember(organizationId, userId)
	if err != nil || member.Status != OrganizationMemberActive || !OrganizationCanManage(member.Role) {
		return errors.New("organization manager permission required")
	}
	// Reserve only the live cache balance here. The durable debit belongs to
	// the same transaction as the organization credit and its wallet ledger;
	// TryReserveUserQuota would persist/enqueue the debit before that transaction.
	var cacheReserved bool
	err = DB.Transaction(func(tx *gorm.DB) error {
		if _, err := lockActiveOrganization(tx, organizationId); err != nil {
			return err
		}
		var activeMember OrganizationMember
		if err := tx.Where("organization_id = ? AND user_id = ? AND status = ?", organizationId, userId, OrganizationMemberActive).First(&activeMember).Error; err != nil {
			return err
		}
		if !OrganizationCanManage(activeMember.Role) {
			return errors.New("organization manager permission required")
		}
		if key != nil {
			var existing OrganizationWalletTransaction
			lookup := tx.Where("request_key = ?", *key).Take(&existing).Error
			if lookup == nil {
				if existing.Amount != quota {
					return errors.New("transfer request amount changed")
				}
				return nil
			}
			if !errors.Is(lookup, gorm.ErrRecordNotFound) {
				return lookup
			}
		}
		var reserveErr error
		cacheReserved, reserveErr = reserveOrganizationTransferCache(tx, userId, quota)
		if reserveErr != nil {
			return reserveErr
		}
		personalDebit := tx.Model(&User{}).Where("id = ? AND quota >= ?", userId, quota).
			Update("quota", gorm.Expr("quota - ?", quota))
		if personalDebit.Error != nil {
			return personalDebit.Error
		}
		if personalDebit.RowsAffected != 1 {
			return errors.New("personal quota is insufficient")
		}
		result := tx.Model(&Organization{}).Where("id = ? AND quota <= ?", organizationId, common.MaxWalletQuota-quota).Updates(map[string]interface{}{"quota": gorm.Expr("quota + ?", quota), "updated_at": common.GetTimestamp()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("organization balance limit reached")
		}
		var organization Organization
		if err := tx.First(&organization, organizationId).Error; err != nil {
			return err
		}
		entry := OrganizationWalletTransaction{OrganizationId: organizationId, UserId: userId, Amount: quota, BalanceAfter: organization.Quota, Type: "transfer_in", Description: "Personal wallet transfer", CreatedAt: common.GetTimestamp(), RequestKey: key}
		if err := tx.Create(&entry).Error; err != nil {
			return err
		}
		return RecordOrganizationActivity(tx, organizationId, userId, "wallet_transfer", entry.Id, map[string]any{"amount": quota})
	})
	if err != nil && cacheReserved {
		result, refundErr := cacheApplyUserQuotaDelta(userId, int64(quota))
		if refundErr != nil || result != cacheQuotaOK {
			common.SysError(fmt.Sprintf("organization transfer cache release failed: user=%d result=%d error=%v", userId, result, refundErr))
		}
	}
	return err
}

// reserveOrganizationTransferCache never falls back to a stale database
// balance when Redis is configured. Pending request batches may already have
// consumed that balance even though their database deltas have not flushed.
func reserveOrganizationTransferCache(tx *gorm.DB, userId, quota int) (bool, error) {
	if !common.RedisEnabled {
		return false, nil
	}
	result, err := cacheTryReserveUserQuota(userId, int64(quota))
	if err != nil {
		return false, errors.New("personal balance is temporarily unavailable; please retry")
	}
	if result == cacheQuotaMiss {
		// A missing cache cannot be safely rebuilt from DB during batching:
		// another process may hold unflushed debits. Require a live balance.
		if common.BatchUpdateEnabled {
			return false, errors.New("personal balance is temporarily unavailable; please refresh and retry")
		}
		var user User
		loadErr := tx.First(&user, userId).Error
		if loadErr != nil {
			return false, loadErr
		}
		if err = writeUserCache(user.ToBaseUser(), true); err != nil {
			return false, errors.New("personal balance is temporarily unavailable; please retry")
		}
		result, err = cacheTryReserveUserQuota(userId, int64(quota))
	}
	if err != nil || result == cacheQuotaMiss {
		return false, errors.New("personal balance is temporarily unavailable; please retry")
	}
	if result != cacheQuotaOK {
		return false, errors.New("personal quota is insufficient")
	}
	return true, nil
}
