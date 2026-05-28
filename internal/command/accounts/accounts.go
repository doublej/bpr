// Package accounts implements the `accounts` verb group: list connected accounts.
package accounts

import (
	"context"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

type command struct{}

// New returns the `accounts` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "accounts" }
func (command) Summary() string { return "list connected accounts" }
func (command) Usage() string   { return "accounts list" }

// Run defaults to list, the only useful action for this verb.
func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) > 0 && args[0] != "list" {
		return apperr.New(apperr.CategoryUser, "USAGE", "unknown accounts subcommand").
			WithHint("accounts list").WithSuggestion("bpr accounts list")
	}
	accs, err := d.Client.AccountsList(ctx)
	if err != nil {
		return err
	}
	return d.Out.Emit(table(accs), accs)
}

func table(accs []domain.Account) string {
	rows := make([][]string, 0, len(accs))
	for _, a := range accs {
		rows = append(rows, []string{a.ID, render.Trunc(a.Network, 16),
			a.Status, render.Trunc(a.User.Name, 22)})
	}
	return render.Table([]string{"ID", "NETWORK", "STATUS", "USER"}, rows)
}
