package model

import (
	"crypto/sha256"
	"fmt"

	"gorm.io/gorm/clause"
)

// MagiSubmission reserves a public ID before sending a non-idempotent create.
// Only the request digest is stored, never the prompt, URLs or client key.
type MagiSubmission struct {
	KeyHash   string `gorm:"size:64;primaryKey"`
	BodyHash  string `gorm:"size:64;not null"`
	TaskID    string `gorm:"size:64;not null"`
	CreatedAt int64
}

func ClaimMagiSubmission(userID, orgID int, key, bodyHash string) (*MagiSubmission, bool, error) {
	scope := fmt.Sprintf("%d/%d/%s", userID, orgID, key)
	claim := &MagiSubmission{
		KeyHash:  fmt.Sprintf("%x", sha256.Sum256([]byte(scope))),
		BodyHash: bodyHash,
		TaskID:   GenerateTaskID(),
	}
	// A unique insert arbitrates concurrent submits across gateway nodes.
	// MySQL may report a matched row on a no-op upsert, so avoid RowsAffected.
	newID := claim.TaskID
	if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(claim).Error; err != nil {
		return nil, false, err
	}
	var stored MagiSubmission
	if err := DB.Where("key_hash = ?", claim.KeyHash).Take(&stored).Error; err != nil {
		return nil, false, err
	}
	return &stored, stored.TaskID == newID, nil
}

func (s *MagiSubmission) Release() error {
	return DB.Where("key_hash = ? AND task_id = ?", s.KeyHash, s.TaskID).Delete(&MagiSubmission{}).Error
}
