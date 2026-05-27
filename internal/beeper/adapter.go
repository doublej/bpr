package beeper

import (
	"context"
	"errors"

	beeperdesktopapi "github.com/beeper/desktop-api-go/v5"
	"github.com/beeper/desktop-api-go/v5/option"

	"bpr/internal/apperr"
	"bpr/internal/domain"
	"bpr/internal/ids"
)

type adapter struct {
	sdk beeperdesktopapi.Client
	ids *ids.Store
}

// Open builds the real Beeper-backed client from config.
func Open(cfg Config, store *ids.Store) Client {
	var opts []option.RequestOption
	if cfg.Token != "" {
		opts = append(opts, option.WithAccessToken(cfg.Token))
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &adapter{sdk: beeperdesktopapi.NewClient(opts...), ids: store}
}

func (a *adapter) ChatsList(ctx context.Context, limit int) ([]domain.Chat, error) {
	it := a.sdk.Chats.ListAutoPaging(ctx, beeperdesktopapi.ChatListParams{})
	var out []domain.Chat
	for it.Next() {
		out = append(out, convertChatListItem(a.ids, it.Current()))
		if len(out) >= limit {
			break
		}
	}
	return out, wrap(it.Err())
}

func (a *adapter) ChatGet(ctx context.Context, rawID string) (domain.Chat, error) {
	c, err := a.sdk.Chats.Get(ctx, rawID, beeperdesktopapi.ChatGetParams{})
	if err != nil {
		return domain.Chat{}, wrap(err)
	}
	return convertChat(a.ids, *c), nil
}

func (a *adapter) MessagesList(ctx context.Context, chatRawID string, limit int) ([]domain.Message, error) {
	it := a.sdk.Messages.ListAutoPaging(ctx, chatRawID, beeperdesktopapi.MessageListParams{})
	var out []domain.Message
	for it.Next() {
		out = append(out, convertMessage(a.ids, it.Current()))
		if len(out) >= limit {
			break
		}
	}
	return out, wrap(it.Err())
}

func (a *adapter) MessageGet(ctx context.Context, rawID string) (domain.Message, error) {
	m, err := a.sdk.Messages.Get(ctx, rawID, beeperdesktopapi.MessageGetParams{})
	if err != nil {
		return domain.Message{}, wrap(err)
	}
	return convertMessage(a.ids, *m), nil
}

func (a *adapter) AccountsList(ctx context.Context) ([]domain.Account, error) {
	res, err := a.sdk.Accounts.List(ctx)
	if err != nil {
		return nil, wrap(err)
	}
	out := make([]domain.Account, 0, len(*res))
	for _, acc := range *res {
		out = append(out, convertAccount(a.ids, acc))
	}
	return out, nil
}

// wrap maps SDK and transport errors to actionable apperr codes.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	var apiErr *beeperdesktopapi.Error
	if errors.As(err, &apiErr) {
		return mapStatus(apiErr)
	}
	return apperr.New(apperr.CategoryUpstream, "CONNECT", err.Error()).
		WithHint("is Beeper Desktop running and reachable?").
		WithSuggestion("bpr accounts list")
}

func mapStatus(e *beeperdesktopapi.Error) *apperr.Error {
	switch {
	case e.StatusCode == 401, e.StatusCode == 403:
		return apperr.New(apperr.CategoryUser, "AUTH", "Beeper rejected the access token").
			WithHint("set a valid BEEPER_ACCESS_TOKEN").WithSuggestion("bpr prime")
	case e.StatusCode == 404:
		return apperr.New(apperr.CategoryUser, "NOT_FOUND", "no such resource").
			WithHint("re-run the matching list to refresh ids")
	case e.StatusCode >= 500:
		return apperr.New(apperr.CategoryTransient, "UPSTREAM", e.Error())
	default:
		return apperr.New(apperr.CategoryUpstream, "UPSTREAM", e.Error())
	}
}
