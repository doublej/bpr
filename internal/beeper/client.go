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
	ChatsList(ctx context.Context, limit int) ([]domain.Chat, error)
	ChatGet(ctx context.Context, rawID string) (domain.Chat, error)
	MessagesList(ctx context.Context, chatRawID string, limit int) ([]domain.Message, error)
	MessageGet(ctx context.Context, rawID string) (domain.Message, error)
	AccountsList(ctx context.Context) ([]domain.Account, error)
}

// Config carries connection settings, sourced from the environment by the caller.
type Config struct {
	Token   string
	BaseURL string
}
