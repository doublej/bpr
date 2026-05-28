// Package count reports how many messages or chats match a query, emitting only
// the number — no bodies — so an agent can gauge volume cheaply before fetching.
package count

import (
	"context"
	"strconv"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/query"
)

type command struct{}

// New returns the `count` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "count" }
func (command) Summary() string { return "count matching messages or chats (number only, no bodies)" }
func (command) Usage() string   { return "count messages <query> | count chats <query>" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "messages":
		return runMessages(ctx, d, args[1:])
	case "chats":
		return runChats(ctx, d, args[1:])
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown count subcommand").
		WithHint("count messages <query> | count chats <query>").
		WithSuggestion(`bpr count messages "from:me after:7d"`)
}

func runMessages(ctx context.Context, d *cli.Deps, args []string) error {
	q, err := total(d, args)
	if err != nil {
		return err
	}
	msgs, err := d.Client.MessagesSearch(ctx, q)
	if err != nil {
		return err
	}
	return d.Out.Scalar(strconv.Itoa(len(msgs)))
}

func runChats(ctx context.Context, d *cli.Deps, args []string) error {
	q, err := total(d, args)
	if err != nil {
		return err
	}
	chats, err := d.Client.ChatsSearch(ctx, q)
	if err != nil {
		return err
	}
	return d.Out.Scalar(strconv.Itoa(len(chats)))
}

// total builds an unbounded query (a count is every match) and requires at least
// one term or filter so a bare count can't walk the entire history.
func total(d *cli.Deps, args []string) (beeper.Query, error) {
	if len(args) == 0 {
		return beeper.Query{}, apperr.New(apperr.CategoryUser, "USAGE", "count needs a query or filter").
			WithHint(`narrow with a term or filter, e.g. count messages "from:me after:7d"`)
	}
	spec, err := query.Parse(args)
	if err != nil {
		return beeper.Query{}, err
	}
	q := d.SearchQuery(spec)
	q.Limit = 0
	return q, nil
}
