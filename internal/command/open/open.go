// Package open re-expands a saved @N/@last ref (or a short id) into its full
// record by forwarding to chats get or messages get — no search is re-run.
package open

import (
	"context"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/cli"
)

type command struct{}

// New returns the `open` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "open" }
func (command) Summary() string { return "expand a @ref or short id into its full record" }
func (command) Usage() string   { return "open <@ref|CHT-id|MSG-id>" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	id := args[0]
	if short, ok := d.RefShort(id); ok {
		id = short
	}
	switch {
	case strings.HasPrefix(id, "CHT-"):
		return d.Dispatch(ctx, "chats", "get", id)
	case strings.HasPrefix(id, "MSG-"):
		return d.Dispatch(ctx, "messages", "get", id)
	}
	return usage()
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "open needs a @ref or a CHT-/MSG- id").
		WithHint("open @1 | open @last | open CHT-7Q2X").
		WithSuggestion("bpr chats list")
}
