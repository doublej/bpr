// Package messages implements the `messages` verb group: list a chat's messages,
// search across chats, and inspect a single message.
package messages

import (
	"context"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/query"
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `messages` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "messages" }
func (command) Summary() string { return "list, search, and inspect messages" }
func (command) Usage() string {
	return "messages list <chat> | messages search <q> | messages get <id>"
}

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "list":
		return runList(ctx, d, args[1:])
	case "search":
		return runSearch(ctx, d, args[1:])
	case "get":
		return runGet(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown messages subcommand").
		WithHint("messages list <chat> | messages search <q> | messages get <id>").
		WithSuggestion("bpr chats list")
}

func runList(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "messages list needs a chat id").
			WithHint("messages list <chat>").WithSuggestion("bpr chats list")
	}
	q := beeper.Query{Account: d.Account, Limit: d.Limit}
	msgs, err := d.Client.MessagesList(ctx, d.ResolveRef(args[0]), q)
	return emit(d, msgs, err)
}

func runSearch(ctx context.Context, d *cli.Deps, args []string) error {
	rank, args := pullRank(args)
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "messages search needs a query").
			WithHint("messages search <text> [from:me] [has:media] [after:7d] [--rank]").
			WithSuggestion(`bpr messages search "dinner from:me"`)
	}
	spec, err := query.Parse(args)
	if err != nil {
		return err
	}
	msgs, err := d.Client.MessagesSearch(ctx, d.SearchQuery(spec))
	if err != nil {
		return err
	}
	if rank && spec.Text != "" {
		msgs = reorder(msgs, query.RankOrder(spec.Text, texts(msgs)))
	}
	return emit(d, msgs, nil)
}

// pullRank extracts the --rank flag, returning it and the remaining args.
func pullRank(args []string) (bool, []string) {
	rank := false
	rest := args[:0:0]
	for _, a := range args {
		if a == "--rank" {
			rank = true
			continue
		}
		rest = append(rest, a)
	}
	return rank, rest
}

func reorder(msgs []domain.Message, order []int) []domain.Message {
	out := make([]domain.Message, len(msgs))
	for i, idx := range order {
		out[i] = msgs[idx]
	}
	return out
}

func texts(msgs []domain.Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = m.Text
	}
	return out
}

func runGet(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "messages get needs an id").
			WithHint("messages get <id>").WithSuggestion("bpr messages list <chat>")
	}
	msg, err := d.Client.MessageGet(ctx, d.ResolveRef(args[0]))
	if err != nil {
		return err
	}
	return d.Out.Emit(table([]domain.Message{msg}), msg)
}

func emit(d *cli.Deps, msgs []domain.Message, err error) error {
	if err != nil {
		return err
	}
	d.CapNotice(len(msgs))
	d.Remember(messageIDs(msgs))
	return d.Out.Emit(table(msgs), msgs)
}

func messageIDs(msgs []domain.Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = m.ID
	}
	return out
}

func table(msgs []domain.Message) string {
	rows := make([][]string, 0, len(msgs))
	for _, m := range msgs {
		rows = append(rows, []string{m.ID, m.Timestamp.Format("01-02 15:04"),
			render.Trunc(m.Sender, 14), render.Trunc(m.Text, 48)})
	}
	return render.Table([]string{"ID", "TIME", "SENDER", "TEXT"}, rows)
}
