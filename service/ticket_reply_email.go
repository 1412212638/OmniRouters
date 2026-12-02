package service

import (
	"context"
	"errors"
	"fmt"
	"html"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"gorm.io/gorm"
)

const ticketMailMaxAttempts = 3

var ticketMailWake = make(chan struct{}, 1)

func wakeTicketReplyMail() {
	select {
	case ticketMailWake <- struct{}{}:
	default:
	}
}

func StartTicketReplyEmailWorker(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		poll := time.NewTicker(time.Minute)
		defer poll.Stop()
		for ctx.Err() == nil {
			if processTicketReplyEmail(ctx, common.SendEmailContext) {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case <-poll.C:
			case <-ticketMailWake:
			}
		}
	}()
	return done
}

// A positive due time makes a committed public reply eligible for delivery.
// Claims use a lease so a restart can recover work, including across replicas.
func processTicketReplyEmail(ctx context.Context, send func(context.Context, string, string, string) error) bool {
	now := time.Now()
	db := model.DB.WithContext(ctx)
	var msg model.TicketMessage
	lookup := db.Select("id", "ticket_id", "email_attempts", "email_due_at").
		Where("email_due_at > 0 AND email_due_at <= ? AND sender_role = ? AND internal = ?", now.Unix(), model.TicketSenderAdmin, false).
		Order("email_due_at ASC, id ASC").Limit(1).Find(&msg)
	if lookup.Error != nil {
		if ctx.Err() == nil {
			common.SysError("could not load pending ticket email")
		}
		return false
	}
	if lookup.RowsAffected == 0 {
		return false
	}
	lease := now.Add(2 * time.Minute).Unix()
	claim := db.Model(&model.TicketMessage{}).Where("id = ? AND email_due_at = ? AND email_attempts = ?", msg.ID, msg.EmailDueAt, msg.EmailAttempts).
		Updates(map[string]any{"email_due_at": lease, "email_attempts": msg.EmailAttempts + 1})
	if claim.Error != nil {
		common.SysError("could not claim pending ticket email")
		return false
	}
	if claim.RowsAffected != 1 {
		return false
	}
	attemptCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 40*time.Second)
	defer cancel()
	var err error
	next := int64(0)
	if msg.EmailAttempts >= ticketMailMaxAttempts {
		err = common.ErrEmailDeliveryUncertain
	} else {
		err = sendTicketReplyEmail(attemptCtx, msg.TicketID, send)
	}
	if err != nil {
		common.SysError(fmt.Sprintf("ticket reply email failed: ticket_id=%d message_id=%d attempt=%d", msg.TicketID, msg.ID, msg.EmailAttempts+1))
		next = -1
		if msg.EmailAttempts+1 < ticketMailMaxAttempts && !errors.Is(err, common.ErrEmailDeliveryUncertain) {
			next = now.Add(time.Duration(msg.EmailAttempts+1) * time.Minute).Unix()
		}
	}
	finishCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if err := model.DB.WithContext(finishCtx).Model(&model.TicketMessage{}).Where("id = ? AND email_due_at = ? AND email_attempts = ?", msg.ID, lease, msg.EmailAttempts+1).UpdateColumn("email_due_at", next).Error; err != nil {
		common.SysError(fmt.Sprintf("could not record ticket email result: message_id=%d", msg.ID))
	}
	return true
}

func sendTicketReplyEmail(ctx context.Context, ticketID int, send func(context.Context, string, string, string) error) error {
	var owner model.User
	err := model.DB.WithContext(ctx).Model(&model.User{}).Select("users.email").Joins("JOIN tickets ON tickets.user_id = users.id").Where("tickets.id = ?", ticketID).Take(&owner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	email := model.NormalizeEmail(owner.Email)
	if !common.IsPlainEmailAddress(email) {
		return nil
	}
	common.OptionMapRWMutex.RLock()
	link := notificationDetailLink(common.OptionMap["ServerAddress"], "tickets", "ticket", int64(ticketID))
	english := common.IsEmailLanguageEnglish()
	common.OptionMapRWMutex.RUnlock()
	if link == "" {
		return errors.New("invalid ticket site URL")
	}
	link = html.EscapeString(link)
	if english {
		return send(ctx, fmt.Sprintf("Support replied to ticket #%d", ticketID), email, fmt.Sprintf(`<p>Support has replied to ticket #%d.</p><p><a href="%s">Sign in to view the reply</a></p>`, ticketID, link))
	}
	return send(ctx, fmt.Sprintf("工单 #%d 有新回复", ticketID), email, fmt.Sprintf(`<p>客服已回复您的工单 #%d。</p><p><a href="%s">登录查看回复</a></p>`, ticketID, link))
}
