// Package beeper is the sole adapter over the Beeper Desktop SDK. Nothing
// outside this package imports the SDK, so a raw Matrix id or SDK struct cannot
// structurally reach the user above this seam, and any SDK churn (note the /v5)
// is confined here.
package beeper

import (
	"context"

	"bpr/internal/domain"
)

// Client is the capability surface bpr needs, expressed entirely in domain
// types and raw ids. The real adapter and the test fake both implement it.
type Client interface {
	ChatsList(ctx context.Context, q Query) ([]domain.Chat, error)
	ChatsSearch(ctx context.Context, q Query) ([]domain.Chat, error)
	ChatGet(ctx context.Context, rawID string) (domain.Chat, error)
	MessagesList(ctx context.Context, chatRawID string, q Query) ([]domain.Message, error)
	MessagesSearch(ctx context.Context, q Query) ([]domain.Message, error)
	MessageGet(ctx context.Context, rawID string) (domain.Message, error)
	AccountsList(ctx context.Context) ([]domain.Account, error)
	ContactsList(ctx context.Context, accountRawID string, q Query) ([]domain.User, error)
	Info(ctx context.Context) (domain.Health, error)
}

// Query scopes a list or search call. Text is the search string (searches only);
// Account is a raw account id ("" = all accounts); Limit caps rows (<=0 = unbounded).
type Query struct {
	Text    string
	Account string
	Limit   int
}

// Config carries connection settings, sourced from the environment by the caller.
type Config struct {
	Token   string
	BaseURL string
}
