package beeper

import (
	"context"
	"errors"

	beeperdesktopapi "github.com/beeper/desktop-api-go/v5"
	"github.com/beeper/desktop-api-go/v5/option"
	"github.com/beeper/desktop-api-go/v5/shared"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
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

func (a *adapter) ChatsList(ctx context.Context, q Query) ([]domain.Chat, error) {
	it := a.sdk.Chats.ListAutoPaging(ctx, beeperdesktopapi.ChatListParams{AccountIDs: accs(q.Account)})
	return drain(it, q.Limit, func(c beeperdesktopapi.ChatListResponse) domain.Chat {
		return convertChatListItem(a.ids, c)
	})
}

func (a *adapter) ChatsSearch(ctx context.Context, q Query) ([]domain.Chat, error) {
	it := a.sdk.Chats.SearchAutoPaging(ctx, chatParams(q))
	return drain(it, q.Limit, func(c beeperdesktopapi.Chat) domain.Chat { return convertChat(a.ids, c) })
}

// chatParams maps a bpr Query onto the SDK's chat-search filters (server-side).
func chatParams(q Query) beeperdesktopapi.ChatSearchParams {
	p := beeperdesktopapi.ChatSearchParams{AccountIDs: accs(q.Account)}
	if q.Text != "" {
		p.Query = beeperdesktopapi.String(q.Text)
	}
	if q.ChatType != "" {
		p.Type = beeperdesktopapi.ChatSearchParamsType(q.ChatType)
	}
	if !q.After.IsZero() {
		p.LastActivityAfter = beeperdesktopapi.Time(q.After)
	}
	if !q.Before.IsZero() {
		p.LastActivityBefore = beeperdesktopapi.Time(q.Before)
	}
	return p
}

func (a *adapter) ChatGet(ctx context.Context, rawID string) (domain.Chat, error) {
	c, err := a.sdk.Chats.Get(ctx, rawID, beeperdesktopapi.ChatGetParams{})
	if err != nil {
		return domain.Chat{}, wrap(err)
	}
	return convertChat(a.ids, *c), nil
}

func (a *adapter) MessagesList(ctx context.Context, chatRawID string, q Query) ([]domain.Message, error) {
	it := a.sdk.Messages.ListAutoPaging(ctx, chatRawID, beeperdesktopapi.MessageListParams{})
	return drain(it, q.Limit, func(m shared.Message) domain.Message { return convertMessage(a.ids, m) })
}

func (a *adapter) MessagesSearch(ctx context.Context, q Query) ([]domain.Message, error) {
	it := a.sdk.Messages.SearchAutoPaging(ctx, messageParams(q))
	return drain(it, q.Limit, func(m shared.Message) domain.Message { return convertMessage(a.ids, m) })
}

// messageParams maps a bpr Query onto the SDK's message-search filters (server-side).
func messageParams(q Query) beeperdesktopapi.MessageSearchParams {
	p := beeperdesktopapi.MessageSearchParams{AccountIDs: accs(q.Account)}
	if q.Text != "" {
		p.Query = beeperdesktopapi.String(q.Text)
	}
	if q.Sender != "" {
		p.Sender = beeperdesktopapi.String(q.Sender)
	}
	if len(q.Media) > 0 {
		p.MediaTypes = q.Media
	}
	if q.ChatType != "" {
		p.ChatType = beeperdesktopapi.MessageSearchParamsChatType(q.ChatType)
	}
	if !q.After.IsZero() {
		p.DateAfter = beeperdesktopapi.Time(q.After)
	}
	if !q.Before.IsZero() {
		p.DateBefore = beeperdesktopapi.Time(q.Before)
	}
	return p
}

func (a *adapter) MessageGet(ctx context.Context, rawID string) (domain.Message, error) {
	m, err := a.sdk.Messages.Get(ctx, rawID, beeperdesktopapi.MessageGetParams{})
	if err != nil {
		return domain.Message{}, wrap(err)
	}
	return convertMessage(a.ids, *m), nil
}

func (a *adapter) MessageSend(ctx context.Context, p SendParams) (domain.Message, error) {
	body := beeperdesktopapi.MessageSendParams{Text: beeperdesktopapi.String(p.Text)}
	if p.ReplyTo != "" {
		body.ReplyToMessageID = beeperdesktopapi.String(p.ReplyTo)
	}
	res, err := a.sdk.Messages.Send(ctx, p.Chat, body)
	if err != nil {
		return domain.Message{}, wrap(err)
	}
	return convertSent(a.ids, *res), nil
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

func (a *adapter) ContactsList(ctx context.Context, accountRawID string, q Query) ([]domain.User, error) {
	params := beeperdesktopapi.AccountContactListParams{}
	if q.Text != "" {
		params.Query = beeperdesktopapi.String(q.Text)
	}
	it := a.sdk.Accounts.Contacts.ListAutoPaging(ctx, accountRawID, params)
	return drain(it, q.Limit, func(u shared.User) domain.User { return convertUser(a.ids, u) })
}

func (a *adapter) Info(ctx context.Context) (domain.Health, error) {
	r, err := a.sdk.Info.Get(ctx)
	if err != nil {
		return domain.Health{}, wrap(err)
	}
	return convertHealth(*r), nil
}

// pager is the common shape of the SDK's auto-pagers.
type pager[T any] interface {
	Next() bool
	Current() T
	Err() error
}

// drain converts items from a pager into domain values, stopping at limit.
func drain[T, D any](p pager[T], limit int, conv func(T) D) ([]D, error) {
	var out []D
	for p.Next() {
		out = append(out, conv(p.Current()))
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, wrap(p.Err())
}

func accs(account string) []string {
	if account == "" {
		return nil
	}
	return []string{account}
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
