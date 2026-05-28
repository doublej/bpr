package beeper

import (
	beeperdesktopapi "github.com/beeper/desktop-api-go/v5"
	"github.com/beeper/desktop-api-go/v5/shared"

	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
)

func convertChat(s *ids.Store, c beeperdesktopapi.Chat) domain.Chat {
	return domain.Chat{
		ID:       s.Register(ids.Chat, c.ID),
		Account:  s.Register(ids.Account, c.AccountID),
		Network:  c.Network,
		Title:    c.Title,
		Type:     string(c.Type),
		Unread:   c.UnreadCount,
		Muted:    c.IsMuted,
		Pinned:   c.IsPinned,
		Archived: c.IsArchived,
		Activity: c.LastActivity,
	}
}

func convertChatListItem(s *ids.Store, item beeperdesktopapi.ChatListResponse) domain.Chat {
	d := convertChat(s, item.Chat)
	d.Preview = item.Preview.Text
	return d
}

// convertMessage normalizes the one place Beeper leaks a fully-qualified Matrix
// id: SenderID becomes a readable display name or stripped handle.
func convertMessage(s *ids.Store, m shared.Message) domain.Message {
	sender := m.SenderName
	if sender == "" {
		sender = ids.StripMatrix(m.SenderID)
	}
	return domain.Message{
		ID:        s.Register(ids.Message, m.ID),
		Chat:      s.Register(ids.Chat, m.ChatID),
		Sender:    sender,
		Text:      m.Text,
		Type:      string(m.Type),
		Timestamp: m.Timestamp,
		IsSender:  m.IsSender,
		Unread:    m.IsUnread,
	}
}

// convertSent maps the send response (only ids — the body is pending) to a
// minimal Message so the caller can print the new short id.
func convertSent(s *ids.Store, r beeperdesktopapi.MessageSendResponse) domain.Message {
	return domain.Message{
		ID:   s.Register(ids.Message, r.PendingMessageID),
		Chat: s.Register(ids.Chat, r.ChatID),
	}
}

func convertAccount(s *ids.Store, a beeperdesktopapi.Account) domain.Account {
	return domain.Account{
		ID:      s.Register(ids.Account, a.AccountID),
		Network: a.Network,
		Status:  string(a.Status),
		User:    convertUser(s, a.User),
	}
}

func convertHealth(r beeperdesktopapi.InfoGetResponse) domain.Health {
	return domain.Health{
		AppName:      r.App.Name,
		AppVersion:   r.App.Version,
		ServerStatus: r.Server.Status,
		Port:         r.Server.Port,
		McpEnabled:   r.Server.McpEnabled,
	}
}

func convertUser(s *ids.Store, u shared.User) domain.User {
	name := u.FullName
	if name == "" {
		name = u.Username
	}
	if name == "" {
		name = ids.StripMatrix(u.ID)
	}
	return domain.User{
		ID:     s.Register(ids.User, u.ID),
		Name:   name,
		Handle: u.Username,
		IsSelf: u.IsSelf,
	}
}
