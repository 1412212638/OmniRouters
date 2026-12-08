package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"gorm.io/gorm"
)

// OrganizationModelRatios stores negotiated model factors by routing group.
type OrganizationModelRatios map[string]map[string]float64

func (r OrganizationModelRatios) Value() (driver.Value, error) {
	if len(r) == 0 {
		return nil, nil
	}
	b, err := common.Marshal(r)
	return string(b), err
}
func (r *OrganizationModelRatios) Scan(v any) error {
	*r = nil
	switch b := v.(type) {
	case nil:
		return nil
	case string:
		if b == "" {
			return nil
		}
		return common.UnmarshalJsonStr(b, r)
	case []byte:
		if len(b) == 0 {
			return nil
		}
		return common.Unmarshal(b, r)
	default:
		return fmt.Errorf("invalid organization model pricing data %T", v)
	}
}

func (org *Organization) AllowsGroup(group string) bool {
	return group != "" && (group == org.Group || slices.Contains(org.ExtraGroups, group))
}

type OrganizationRouting struct {
	Group       string                  `json:"group"`
	ExtraGroups StringList              `json:"extra_groups"`
	ModelRatios OrganizationModelRatios `json:"model_ratios"`
	Revision    *int64                  `json:"routing_revision"`
}

func (p *OrganizationRouting) validate() error {
	if p.Revision == nil || *p.Revision < 0 {
		return errors.New("reload organization settings before saving")
	}
	validGroup := func(g string) bool {
		return g != "" && g != "auto" && len(g) <= 64 && ratio_setting.ContainsGroupRatio(g)
	}
	if !validGroup(p.Group) {
		return fmt.Errorf("invalid default group: %s", p.Group)
	}
	p.ExtraGroups = normalizeStringList(p.ExtraGroups)
	for _, g := range p.ExtraGroups {
		if !validGroup(g) || g == p.Group {
			return fmt.Errorf("invalid extra group: %s", g)
		}
	}
	for g, models := range p.ModelRatios {
		if g != p.Group && !slices.Contains(p.ExtraGroups, g) {
			return fmt.Errorf("unauthorized pricing group: %s", g)
		}
		for name, factor := range models {
			if strings.TrimSpace(name) != name || name == "" || len(name) > 255 || factor < 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
				return fmt.Errorf("invalid model multiplier for %s/%s", g, name)
			}
		}
	}
	return nil
}

func SetOrganizationRouting(id, actor int, policy OrganizationRouting) error {
	if err := policy.validate(); err != nil {
		return err
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		org, err := lockOrganization(tx, id)
		if err != nil {
			return err
		}
		if org.RoutingRevision != *policy.Revision {
			return errors.New("organization settings changed; reload and try again")
		}
		if org.Group != policy.Group {
			oldKeys := tx.Model(&Token{}).Where("organization_id = ?", id).Where(map[string]any{"group": org.Group})
			var keys []Token
			if err := oldKeys.Session(&gorm.Session{}).Select(commonKeyCol).Find(&keys).Error; err != nil {
				return err
			}
			if err := invalidateTokensCache(keys); err != nil {
				return err
			}
			if err := oldKeys.Update("group", policy.Group).Error; err != nil {
				return err
			}
		}
		oldGroup, oldExtras, oldRatios := org.Group, org.ExtraGroups, org.ModelRatios
		change := tx.Model(&Organization{}).Where("id = ?", id).Where("COALESCE(routing_revision, 0) = ?", *policy.Revision).Updates(map[string]any{"group": policy.Group, "extra_groups": policy.ExtraGroups, "model_ratios": policy.ModelRatios, "routing_revision": org.RoutingRevision + 1, "updated_at": common.GetTimestamp()})
		if change.Error != nil {
			return change.Error
		}
		if change.RowsAffected != 1 {
			return errors.New("organization settings changed; reload and try again")
		}
		return RecordOrganizationActivity(tx, id, actor, "organization_routing_updated", id, map[string]any{"old_group": oldGroup, "old_extra_groups": oldExtras, "old_model_ratios": oldRatios, "model_ratios": policy.ModelRatios, "group": policy.Group, "extra_groups": policy.ExtraGroups, "routing_revision": *policy.Revision + 1})
	})
}

// OrganizationGroupModels returns only enabled capabilities without exposing channel identities.
func OrganizationGroupModels(groups []string) (map[string][]string, error) {
	var rows []Ability
	err := DB.Model(&Ability{}).Distinct(commonGroupCol, "model").Where(map[string]any{"group": groups, "enabled": true}).Order("model").Find(&rows).Error
	result := make(map[string][]string, len(groups))
	for _, row := range rows {
		result[row.Group] = append(result[row.Group], row.Model)
	}
	return result, err
}
