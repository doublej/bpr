// Package messages implements the `messages` verb group: list a chat's messages
// and inspect a single message.
package messages

import (
	"context"

	"bpr/internal/apperr"
	"bpr/internal/cli"
	"bpr/internal/domain"
	"bpr/internal/render"
)

type command struct{}

// New returns the `messages` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "messages" }
func (command) Summary() string { return "list and inspect messages" }
func (command) Usage() string   { return "messages list <chat> | messages get <id>" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "list":
		return runList(ctx, d, args[1:])
	case "get":
		return runGet(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown messages subcommand").
		WithHint("messages list <chat> | messages get <id>").WithSuggestion("bpr chats list")
}

func runList(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "messages list needs a chat id").
			WithHint("messages list <chat>").WithSuggestion("bpr chats list")
	}
	msgs, err := d.Client.MessagesList(ctx, d.IDs.Resolve(args[0]), d.Limit)
	if err != nil {
		return err
	}
	d.CapNotice(len(msgs))
	return d.Out.Emit(table(msgs), msgs)
}

func runGet(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "messages get needs an id").
			WithHint("messages get <id>").WithSuggestion("bpr messages list <chat>")
	}
	msg, err := d.Client.MessageGet(ctx, d.IDs.Resolve(args[0]))
	if err != nil {
		return err
	}
	return d.Out.Emit(table([]domain.Message{msg}), msg)
}

func table(msgs []domain.Message) string {
	rows := make([][]string, 0, len(msgs))
	for _, m := range msgs {
		rows = append(rows, []string{m.ID, m.Timestamp.Format("01-02 15:04"),
			render.Trunc(m.Sender, 14), render.Trunc(m.Text, 48)})
	}
	return render.Table([]string{"ID", "TIME", "SENDER", "TEXT"}, rows)
}
