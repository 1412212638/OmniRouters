package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// Changes contains only explicitly selected display fields. Never serialize a Token here.
type OrganizationActivity struct {
	Id             int    `json:"id"`
	OrganizationId int    `json:"organization_id" gorm:"index;not null"`
	ActorId        int    `json:"actor_id"`
	Action         string `json:"action" gorm:"size:40"`
	TargetId       int    `json:"target_id"`
	Changes        string `json:"changes" gorm:"type:text"`
	CreatedAt      int64  `json:"created_at" gorm:"bigint"`
}

func RecordOrganizationActivity(tx *gorm.DB, org, actor int, action string, target int, changes map[string]any) error {
	detail, err := common.Marshal(changes)
	if err != nil {
		return err
	}
	return tx.Create(&OrganizationActivity{OrganizationId: org, ActorId: actor, Action: action, TargetId: target, Changes: string(detail), CreatedAt: common.GetTimestamp()}).Error
}
