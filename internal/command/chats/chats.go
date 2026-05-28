// Package chats implements the `chats` verb group: list, search, and inspect chats.
package chats

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `chats` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "chats" }
func (command) Summary() string { return "list, search, and inspect chats" }
func (command) Usage() string {
	return "chats list | chats search <q> | chats get <id> | chats stale [--days N]"
}

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "list":
		return runList(ctx, d)
	case "search":
		return runSearch(ctx, d, args[1:])
	case "get":
		return runGet(ctx, d, args[1:])
	case "stale":
		return runStale(ctx, d, args[1:])
	default:
		return usage()
	}
}

func runList(ctx context.Context, d *cli.Deps) error {
	chats, err := d.Client.ChatsList(ctx, query(d, ""))
	return emit(d, chats, err)
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown chats subcommand").
		WithHint("chats list | chats search <q> | chats get <id> | chats stale [--days N]").
		WithSuggestion("bpr chats list")
}

func runSearch(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "chats search needs a query").
			WithHint("chats search <text>").WithSuggestion("bpr chats search hello")
	}
	chats, err := d.Client.ChatsSearch(ctx, query(d, strings.Join(args, " ")))
	return emit(d, chats, err)
}

func runGet(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "chats get needs an id").
			WithHint("chats get <id>").WithSuggestion("bpr chats list")
	}
	chat, err := d.Client.ChatGet(ctx, d.ResolveRef(args[0]))
	if err != nil {
		return err
	}
	return d.Out.Emit(detail(chat), chat)
}

func query(d *cli.Deps, text string) beeper.Query {
	return beeper.Query{Text: text, Account: d.Account, Limit: d.Limit}
}

func emit(d *cli.Deps, chats []domain.Chat, err error) error {
	if err != nil {
		return err
	}
	d.CapNotice(len(chats))
	d.Remember(chatIDs(chats))
	return d.Out.Emit(table(chats), chats)
}

func chatIDs(chats []domain.Chat) []string {
	out := make([]string, len(chats))
	for i, c := range chats {
		out[i] = c.ID
	}
	return out
}

func table(chats []domain.Chat) string {
	rows := make([][]string, 0, len(chats))
	for _, c := range chats {
		rows = append(rows, []string{c.ID, strconv.FormatInt(c.Unread, 10),
			c.Network, render.Trunc(c.Title, 28), render.Trunc(c.Preview, 36)})
	}
	return render.Table([]string{"ID", "UNRD", "NET", "TITLE", "PREVIEW"}, rows)
}

func detail(c domain.Chat) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", c.ID, c.Title)
	fmt.Fprintf(&b, "network: %s · type: %s · unread: %d\n", c.Network, c.Type, c.Unread)
	fmt.Fprintf(&b, "account: %s · pinned: %t · muted: %t · archived: %t\n",
		c.Account, c.Pinned, c.Muted, c.Archived)
	return b.String()
}
