package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTicketTest(t *testing.T) {
	t.Helper()
	truncate(t)
	require.NoError(t, model.DB.AutoMigrate(&model.Ticket{}, &model.TicketMessage{}))
	t.Cleanup(func() { model.DB.Exec("DELETE FROM ticket_messages"); model.DB.Exec("DELETE FROM tickets") })
}
func seedTicketUser(t *testing.T, id int, username string, role int) {
	t.Helper()
	user := &model.User{
		Id:       id,
		Username: username,
		AffCode:  username + "_aff",
		Role:     role,
		Status:   common.UserStatusEnabled,
	}
	require.NoError(t, model.DB.Create(user).Error)
}

func TestTicketLifecycle(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "ticket_user", common.RoleCommonUser)
	seedTicketUser(t, 2, "ticket_admin", common.RoleAdminUser)

	created, err := CreateTicket(1, dto.TicketCreateRequest{
		Title:    "Channel error",
		Category: "channel",
		Priority: "high",
		Content:  "The upstream channel returns 500.",
	})
	require.NoError(t, err)
	require.Equal(t, model.TicketStatusOpen, created.Ticket.Status)
	assert.Equal(t, 1, created.Ticket.AdminUnreadCount)
	assert.Len(t, created.Messages, 1)

	adminList, err := ListTickets(2, true, nil, "", "", "", "", 0)
	require.NoError(t, err)
	require.Len(t, adminList.Items, 1)
	assert.Equal(t, int64(1), adminList.Total)
	assert.Equal(t, 1, adminList.Items[0].AdminUnreadCount)

	adminDetail, err := GetTicketDetail(2, true, created.Ticket.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, adminDetail.Ticket.AdminUnreadCount)
	require.NoError(t, MarkTicketRead(2, true, created.Ticket.ID, adminDetail.UnreadVersion))

	replied, err := AddTicketMessage(2, true, created.Ticket.ID, dto.TicketMessageRequest{
		Content: "Please retry now.",
	})
	require.NoError(t, err)
	assert.Equal(t, model.TicketStatusAnswered, replied.Ticket.Status)
	assert.Equal(t, 1, replied.Ticket.UserUnreadCount)
	assert.Equal(t, 2, replied.Ticket.AssignedAdminID)
	assert.Greater(t, replied.Ticket.LastAdminReplyAt, int64(0))
	assert.Len(t, replied.Messages, 2)

	userDetail, err := GetTicketDetail(1, false, created.Ticket.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, userDetail.Ticket.UserUnreadCount)
	require.ErrorIs(t, MarkTicketRead(3, false, created.Ticket.ID, userDetail.UnreadVersion), ErrTicketForbidden)
	_, err = AddTicketMessage(2, true, created.Ticket.ID, dto.TicketMessageRequest{Content: "Second reply."})
	require.NoError(t, err)
	require.NoError(t, MarkTicketRead(1, false, created.Ticket.ID, userDetail.UnreadVersion))
	latest, err := GetTicketDetail(1, false, created.Ticket.ID)
	require.NoError(t, err)
	require.Equal(t, 2, latest.Ticket.UserUnreadCount)
	require.NoError(t, MarkTicketRead(1, false, created.Ticket.ID, latest.UnreadVersion))
	stored, err := model.GetTicketByID(created.Ticket.ID)
	require.NoError(t, err)
	require.Zero(t, stored.UserUnreadCount)
}

func TestTicketAccessIsScopedToOwner(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "owner_user", common.RoleCommonUser)
	seedTicketUser(t, 3, "other_user", common.RoleCommonUser)

	created, err := CreateTicket(1, dto.TicketCreateRequest{
		Title:   "Quota question",
		Content: "Why did my quota change?",
	})
	require.NoError(t, err)

	_, err = GetTicketDetail(3, false, created.Ticket.ID)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrTicketForbidden))
}

func TestTicketCreateOpenLimit(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "limited_user", common.RoleCommonUser)

	oldLimit := common.TicketMaxOpenPerUser
	common.TicketMaxOpenPerUser = 1
	t.Cleanup(func() {
		common.TicketMaxOpenPerUser = oldLimit
	})

	_, err := CreateTicket(1, dto.TicketCreateRequest{
		Title:   "First issue",
		Content: "Please help.",
	})
	require.NoError(t, err)

	_, err = CreateTicket(1, dto.TicketCreateRequest{
		Title:   "Second issue",
		Content: "Please help again.",
	})
	require.Error(t, err)
	var ticketErr *TicketI18nError
	require.True(t, errors.As(err, &ticketErr))
	assert.Equal(t, i18n.MsgTicketOpenLimitReached, ticketErr.Key)
}

func TestTicketAdminCloseReopenWindow(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "window_user", common.RoleCommonUser)
	seedTicketUser(t, 2, "window_admin", common.RoleAdminUser)

	oldWindow := common.TicketReopenWindowHours
	common.TicketReopenWindowHours = 24
	t.Cleanup(func() {
		common.TicketReopenWindowHours = oldWindow
	})

	created, err := CreateTicket(1, dto.TicketCreateRequest{
		Title:   "Close window",
		Content: "Please close later.",
	})
	require.NoError(t, err)

	closed, err := CloseTicket(2, true, created.Ticket.ID)
	require.NoError(t, err)
	require.Equal(t, model.TicketStatusClosed, closed.Ticket.Status)
	assert.Equal(t, model.TicketSenderAdmin, closed.Ticket.ClosedByRole)
	assert.Greater(t, closed.Ticket.ReopenUntil, closed.Ticket.ClosedAt)

	require.NoError(t, model.DB.Model(&model.Ticket{}).
		Where("id = ?", created.Ticket.ID).
		Update("reopen_until", time.Now().Unix()-1).Error)

	_, err = ReopenTicket(1, created.Ticket.ID)
	require.Error(t, err)
	var ticketErr *TicketI18nError
	require.True(t, errors.As(err, &ticketErr))
	assert.Equal(t, i18n.MsgTicketReopenWindowExpired, ticketErr.Key)

	require.NoError(t, model.DB.Model(&model.Ticket{}).
		Where("id = ?", created.Ticket.ID).
		Update("reopen_until", time.Now().Unix()+3600).Error)

	reopened, err := ReopenTicket(1, created.Ticket.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TicketStatusOpen, reopened.Ticket.Status)
	assert.Equal(t, int64(0), reopened.Ticket.ReopenUntil)
	assert.Equal(t, "", reopened.Ticket.ClosedByRole)
}

func TestCloseIdleAnsweredTickets(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "idle_user", common.RoleCommonUser)
	seedTicketUser(t, 2, "idle_admin", common.RoleAdminUser)

	created, err := CreateTicket(1, dto.TicketCreateRequest{
		Title:   "Idle ticket",
		Content: "Waiting for support.",
	})
	require.NoError(t, err)
	_, err = AddTicketMessage(2, true, created.Ticket.ID, dto.TicketMessageRequest{
		Content: "Please confirm.",
	})
	require.NoError(t, err)

	now := time.Now().Unix()
	oldReplyAt := now - 25*3600
	require.NoError(t, model.DB.Model(&model.Ticket{}).
		Where("id = ?", created.Ticket.ID).
		Updates(map[string]interface{}{
			"last_reply_at":       oldReplyAt,
			"last_user_reply_at":  oldReplyAt - 1,
			"last_admin_reply_at": oldReplyAt,
		}).Error)

	closedCount, err := model.CloseIdleAnsweredTickets(now-24*3600, now, now+24*3600, 100)
	require.NoError(t, err)
	assert.Equal(t, 1, closedCount)

	ticket, err := model.GetTicketByID(created.Ticket.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TicketStatusClosed, ticket.Status)
	assert.Equal(t, model.TicketSenderSystem, ticket.ClosedByRole)
	assert.Equal(t, model.TicketCloseReasonUserIdleTimeout, ticket.CloseReason)
	assert.Greater(t, ticket.ReopenUntil, now)
}

func TestTicketAutoCloseRechecksAfterSelection(t *testing.T) {
	setupTicketTest(t)
	row := model.Ticket{UserID: 1, Title: "race", Status: model.TicketStatusAnswered, LastAdminReplyAt: 100, LastUserReplyAt: 90, LastReplyAt: 100}
	require.NoError(t, model.DB.Create(&row).Error)
	// Interleave a user reply after the scanner selected its candidates.
	const hook = "test:ticket-reply-after-idle-selection"
	require.NoError(t, model.DB.Callback().Query().After("gorm:query").Register(hook, func(tx *gorm.DB) {
		if tx.Statement.Table == "tickets" && strings.Contains(tx.Statement.SQL.String(), "last_admin_reply_at") {
			tx.AddError(model.DB.Exec("UPDATE tickets SET status = ?,last_user_reply_at = ?,last_reply_at = ? WHERE id = ?", model.TicketStatusOpen, 210, 210, row.ID).Error)
		}
	}))
	defer model.DB.Callback().Query().Remove(hook)
	n, err := model.CloseIdleAnsweredTickets(150, 220, 500, 20)
	require.NoError(t, err)
	require.Zero(t, n)
	stored, err := model.GetTicketByID(row.ID)
	require.NoError(t, err)
	require.Equal(t, model.TicketStatusOpen, stored.Status)
}

func TestTicketReplyDeliveryAndReplay(t *testing.T) {
	setupTicketTest(t)
	seedTicketUser(t, 1, "ticket_customer", common.RoleCommonUser)
	seedTicketUser(t, 2, "ticket_operator", common.RoleAdminUser)
	require.NoError(t, model.DB.Model(&model.User{}).Where("id = ?", 1).Update("email", "buyer@example.test").Error)
	oldOptions := common.OptionMap
	common.OptionMap = map[string]string{"ServerAddress": "https://console.example.test/site"}
	t.Cleanup(func() { common.OptionMap = oldOptions })
	detail, err := CreateTicket(1, dto.TicketCreateRequest{Title: "private title", Content: "private body"})
	require.NoError(t, err)
	id := detail.Ticket.ID
	for _, input := range []struct {
		actor           int
		admin, internal bool
		key             string
	}{{2, true, true, "note"}, {1, false, false, "user"}, {2, true, false, "public"}, {2, true, false, "public"}} {
		_, err := AddTicketMessage(input.actor, input.admin, id, dto.TicketMessageRequest{Content: "private " + input.key, Internal: input.internal, RequestID: input.key})
		require.NoError(t, err)
	}
	detail, err = GetTicketDetail(1, false, id)
	require.NoError(t, err)
	require.Len(t, detail.Messages, 3)
	require.Equal(t, 1, detail.Ticket.UserUnreadCount)
	var mail model.TicketMessage
	require.NoError(t, model.DB.Where("email_due_at > 0").Take(&mail).Error)
	ctx := context.Background()
	require.True(t, processTicketReplyEmail(ctx, func(context.Context, string, string, string) error { return errors.New("simulated transport outage") }))
	var after model.TicketMessage
	require.NoError(t, model.DB.First(&after, mail.ID).Error)
	require.Equal(t, 1, after.EmailAttempts)
	require.Greater(t, after.EmailDueAt, time.Now().Unix())
	require.NoError(t, model.DB.Model(&after).Update("email_due_at", 1).Error)
	count := 0
	send := func(_ context.Context, subject, email, body string) error {
		count++
		require.Equal(t, "buyer@example.test", email)
		require.Contains(t, body, "https://console.example.test/site/tickets?ticket="+strconv.Itoa(id))
		require.NotContains(t, subject+body, "private")
		return nil
	}
	require.True(t, processTicketReplyEmail(ctx, send))
	require.False(t, processTicketReplyEmail(ctx, send))
	require.Equal(t, 1, count)
	require.NoError(t, model.DB.Model(&model.User{}).Where("id = ?", 1).Update("email", "").Error)
	_, err = AddTicketMessage(2, true, id, dto.TicketMessageRequest{Content: "one more"})
	require.NoError(t, err)
	require.True(t, processTicketReplyEmail(ctx, send))
	require.Equal(t, 1, count)
}
