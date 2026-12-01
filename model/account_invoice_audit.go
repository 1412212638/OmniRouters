package model

import (
	"maps"
	"slices"

	"gorm.io/gorm"
)

const (
	accountInvoiceActorSelf      = "self"
	accountInvoiceActorAdmin     = "admin"
	accountInvoiceActorDelegated = "delegated"
	accountInvoiceActorSystem    = "system"
	accountInvoiceActorAccount   = "account"
	accountInvoiceActorUnknown   = "unknown"
)

type accountInvoiceActor struct {
	id   int
	kind string
}

func accountInvoiceCustomerActor(ownerID, impersonatorID int) accountInvoiceActor {
	if impersonatorID > 0 {
		return accountInvoiceActor{id: impersonatorID, kind: accountInvoiceActorDelegated}
	}
	return accountInvoiceActor{id: ownerID, kind: accountInvoiceActorSelf}
}

func accountInvoiceAdminActor(id int) accountInvoiceActor {
	return accountInvoiceActor{id: id, kind: accountInvoiceActorAdmin}
}

// The source of the actor is the authenticated request or the worker. Invoice
// ownership and the session used for authorizing a write are independent of it.
func recordAccountInvoiceAction(tx *gorm.DB, actor accountInvoiceActor, action *AccountInvoiceAction) error {
	action.ActorKind = actor.kind
	action.ActorID = actor.id
	if actor.kind != accountInvoiceActorSystem {
		var user User
		if err := tx.Select("username", "display_name", "role").Where("id = ?", actor.id).Take(&user).Error; err != nil {
			return err
		}
		action.ActorName = user.Username
		action.ActorDisplayName = user.DisplayName
		action.ActorRole = user.Role
	}
	return tx.Create(action).Error
}

func (action *AccountInvoiceAction) AfterFind(*gorm.DB) error {
	action.resolveLegacyActor()
	return nil
}

// Historical account-side actions identify the effective account; the person
// controlling that session could have been its owner or a delegated administrator.
func (action *AccountInvoiceAction) resolveLegacyActor() {
	if action.ActorKind != "" {
		return
	}
	action.legacyActor = true
	if action.ActorID <= 0 {
		action.ActorKind = accountInvoiceActorUnknown
		return
	}
	switch action.Action {
	case AccountInvoiceActionStartProcessing, AccountInvoiceActionRequestInfo, AccountInvoiceActionReject, AccountInvoiceActionIssue,
		"verify_payment", "record_refund", "register_historical", "red_letter":
		action.ActorKind = accountInvoiceActorAdmin
	default:
		action.ActorKind = accountInvoiceActorAccount
	}
}

// EnrichAccountInvoiceActionActors resolves the current username of an existing
// historical actor for an authorized administrator. Snapshot fields stay separate.
func EnrichAccountInvoiceActionActors(tx *gorm.DB, actions []AccountInvoiceAction) error {
	indices := make(map[int][]int)
	for i := range actions {
		action := &actions[i]
		action.resolveLegacyActor()
		if action.legacyActor && action.ActorID > 0 {
			action.ActorCurrentUsername = ""
			indices[action.ActorID] = append(indices[action.ActorID], i)
		}
	}
	for batch := range slices.Chunk(slices.Collect(maps.Keys(indices)), 500) {
		var users []User
		if err := tx.Select("id", "username").Where("id IN ?", batch).Find(&users).Error; err != nil {
			return err
		}
		for _, user := range users {
			for _, i := range indices[user.Id] {
				actions[i].ActorCurrentUsername = user.Username
			}
		}
	}
	return nil
}

// AccountInvoicePublicAction is the complete customer-visible shape. Internal
// identifiers, evidence references, administrative notes and delivery diagnostics
// are intentionally unavailable to callers of the public invoice API.
type AccountInvoicePublicAction struct {
	ID         int64  `json:"id"`
	Action     string `json:"action"`
	ActorKind  string `json:"actor_kind"`
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
	AmountFen  int64  `json:"amount_fen,omitempty"`
	Note       string `json:"note,omitempty"`
	CreatedAt  int64  `json:"created_at"`
}

func listAccountInvoicePublicActions(tx *gorm.DB, invoiceID int64, ownerID int) ([]AccountInvoicePublicAction, error) {
	if invoiceID <= 0 || ownerID <= 0 {
		return nil, ErrAccountInvoiceInvalid
	}
	var rows []AccountInvoiceAction
	err := tx.Select("id", "action", "actor_id", "actor_kind", "from_status", "to_status", "amount_fen", "note", "created_at").
		Where("invoice_id = ? AND user_id = ? AND action IN ?", invoiceID, ownerID, []string{
			"create", AccountInvoiceActionCancel, AccountInvoiceActionResubmit, AccountInvoiceActionStartProcessing,
			AccountInvoiceActionRequestInfo, AccountInvoiceActionReject, AccountInvoiceActionIssue, "register_historical", "red_letter",
		}).Order("id ASC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	events := make([]AccountInvoicePublicAction, 0, len(rows))
	for _, row := range rows {
		event := AccountInvoicePublicAction{ID: row.ID, Action: row.Action, ActorKind: row.ActorKind,
			FromStatus: row.FromStatus, ToStatus: row.ToStatus, CreatedAt: row.CreatedAt, AmountFen: row.AmountFen}
		switch row.Action {
		case AccountInvoiceActionRequestInfo, AccountInvoiceActionReject, AccountInvoiceActionResubmit:
			event.Note = row.Note
		}
		events = append(events, event)
	}
	return events, nil
}
