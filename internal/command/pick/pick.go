// Package pick lists chats or messages as selectable id lines: through fzf when
// run interactively and fzf is installed, otherwise it just emits the candidate
// ids (and saves them as @-refs) for an agent to choose from. No TUI dependency.
package pick

import (
	"context"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `pick` command.
func New() cli.Command { return command{} }

func (command) Name() string { return "pick" }
func (command) Summary() string {
	return "choose a chat/message id (fzf when interactive, else list ids)"
}
func (command) Usage() string { return "pick chats [query] | pick messages <chat>" }

// Choice is one selectable candidate; Label is shown, ID is what gets returned.
type Choice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "chats":
		return runChats(ctx, d, args[1:])
	case "messages":
		return runMessages(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown pick subcommand").
		WithHint("pick chats [query] | pick messages <chat>").WithSuggestion("bpr pick chats")
}

func runChats(ctx context.Context, d *cli.Deps, args []string) error {
	chats, err := fetchChats(ctx, d, strings.Join(args, " "))
	if err != nil {
		return err
	}
	return choose(d, chatChoices(chats))
}

func fetchChats(ctx context.Context, d *cli.Deps, text string) ([]domain.Chat, error) {
	q := beeper.Query{Text: text, Account: d.Account, Limit: d.Limit}
	if text == "" {
		return d.Client.ChatsList(ctx, q)
	}
	return d.Client.ChatsSearch(ctx, q)
}

func runMessages(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return apperr.New(apperr.CategoryUser, "USAGE", "pick messages needs a chat").
			WithHint("pick messages <chat>").WithSuggestion("bpr pick chats")
	}
	msgs, err := d.Client.MessagesList(ctx, d.ResolveRef(args[0]), beeper.Query{Account: d.Account, Limit: d.Limit})
	if err != nil {
		return err
	}
	return choose(d, msgChoices(msgs))
}

// choose runs fzf when interactive and installed, else emits the candidate ids.
func choose(d *cli.Deps, cs []Choice) error {
	if render.IsTTY() && fzfAvailable() {
		return pickWithFzf(d, cs)
	}
	d.Remember(choiceIDs(cs))
	return d.Out.Emit(lines(cs)+"\n", cs)
}

func chatChoices(chats []domain.Chat) []Choice {
	out := make([]Choice, len(chats))
	for i, c := range chats {
		out[i] = Choice{ID: c.ID, Label: render.Trunc(c.Title, 48)}
	}
	return out
}

func msgChoices(msgs []domain.Message) []Choice {
	out := make([]Choice, len(msgs))
	for i, m := range msgs {
		out[i] = Choice{ID: m.ID, Label: m.Sender + ": " + render.Trunc(m.Text, 48)}
	}
	return out
}

func choiceIDs(cs []Choice) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

func lines(cs []Choice) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.ID + "\t" + c.Label + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
