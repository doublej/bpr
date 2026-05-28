// Package beepertest provides an in-memory beeper.Client so command and render
// logic can be unit-tested without Beeper Desktop running.
package beepertest

import (
	"context"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/domain"
)

// Fake is a scriptable beeper.Client. Set the slices, then drive a command.
type Fake struct {
	Chats     []domain.Chat
	Messages  []domain.Message
	Accounts  []domain.Account
	Contacts  []domain.User
	Health    domain.Health
	Err       error             // when set, every call returns it
	LastQuery beeper.Query      // records the most recent chat/message query for assertions
	LastSend  beeper.SendParams // records the most recent send for assertions
}

var _ beeper.Client = (*Fake)(nil)

func (f *Fake) ChatsList(_ context.Context, q beeper.Query) ([]domain.Chat, error) {
	return f.chats(q)
}

func (f *Fake) ChatsSearch(_ context.Context, q beeper.Query) ([]domain.Chat, error) {
	return f.chats(q)
}

func (f *Fake) chats(q beeper.Query) ([]domain.Chat, error) {
	f.LastQuery = q
	if f.Err != nil {
		return nil, f.Err
	}
	return cap_(f.Chats, q.Limit), nil
}

func (f *Fake) ChatGet(_ context.Context, id string) (domain.Chat, error) {
	if f.Err != nil {
		return domain.Chat{}, f.Err
	}
	for _, c := range f.Chats {
		if c.ID == id {
			return c, nil
		}
	}
	return domain.Chat{}, notFound("chat", id)
}

func (f *Fake) MessagesList(_ context.Context, _ string, q beeper.Query) ([]domain.Message, error) {
	return f.msgs(q)
}

func (f *Fake) MessagesSearch(_ context.Context, q beeper.Query) ([]domain.Message, error) {
	return f.msgs(q)
}

func (f *Fake) msgs(q beeper.Query) ([]domain.Message, error) {
	f.LastQuery = q
	if f.Err != nil {
		return nil, f.Err
	}
	return cap_(f.Messages, q.Limit), nil
}

func (f *Fake) MessageGet(_ context.Context, id string) (domain.Message, error) {
	if f.Err != nil {
		return domain.Message{}, f.Err
	}
	for _, m := range f.Messages {
		if m.ID == id {
			return m, nil
		}
	}
	return domain.Message{}, notFound("message", id)
}

func (f *Fake) MessageSend(_ context.Context, p beeper.SendParams) (domain.Message, error) {
	f.LastSend = p
	if f.Err != nil {
		return domain.Message{}, f.Err
	}
	return domain.Message{ID: "MSG-new", Chat: p.Chat}, nil
}

func (f *Fake) AccountsList(_ context.Context) ([]domain.Account, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return f.Accounts, nil
}

func (f *Fake) ContactsList(_ context.Context, _ string, q beeper.Query) ([]domain.User, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	return cap_(f.Contacts, q.Limit), nil
}

func (f *Fake) Info(_ context.Context) (domain.Health, error) {
	if f.Err != nil {
		return domain.Health{}, f.Err
	}
	return f.Health, nil
}

func cap_[T any](xs []T, limit int) []T {
	if limit > 0 && limit < len(xs) {
		return xs[:limit]
	}
	return xs
}

func notFound(kind, id string) error {
	return apperr.New(apperr.CategoryUser, "NOT_FOUND", "no such "+kind+": "+id).
		WithHint("re-run the matching list to refresh ids")
}
