// Package chats implements the `chats` verb group: list and inspect chats.
package chats

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"bpr/internal/apperr"
	"bpr/internal/cli"
	"bpr/internal/domain"
	"bpr/internal/render"
)

type command struct{}

// New returns the `chats` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "chats" }
func (command) Summary() string { return "list and inspect chats" }
func (command) Usage() string   { return "chats list | chats get <id>" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "list":
		return runList(ctx, d)
	case "get":
		return runGet(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown chats subcommand").
		WithHint("chats list | chats get <id>").WithSuggestion("bpr chats list")
}

func runList(ctx context.Context, d *cli.Deps) error {
	chats, err := d.Client.ChatsList(ctx, d.Limit)
	if err != nil {
		return err
	}
	d.CapNotice(len(chats))
	return d.Out.Emit(table(chats), chats)
}

func runGet(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "chats get needs an id").
			WithHint("chats get <id>").WithSuggestion("bpr chats list")
	}
	chat, err := d.Client.ChatGet(ctx, d.IDs.Resolve(args[0]))
	if err != nil {
		return err
	}
	return d.Out.Emit(detail(chat), chat)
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
