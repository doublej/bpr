// Package contacts implements `contacts list`: the address book for one account.
package contacts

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

// New returns the `contacts` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "contacts" }
func (command) Summary() string { return "list contacts for an account" }
func (command) Usage() string   { return "contacts list [query] --account <ACC-id>" }

func (command) Run(ctx context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 || args[0] != "list" {
		return apperr.New(apperr.CategoryUser, "USAGE", "unknown contacts subcommand").
			WithHint("contacts list [query] --account <ACC-id>").WithSuggestion("bpr accounts list")
	}
	if d.Account == "" {
		return apperr.New(apperr.CategoryUser, "USAGE", "contacts needs an account").
			WithHint("pass --account <ACC-id> from `bpr accounts list`").WithSuggestion("bpr accounts list")
	}
	q := beeper.Query{Text: strings.Join(args[1:], " "), Account: d.Account, Limit: d.Limit}
	users, err := d.Client.ContactsList(ctx, d.Account, q)
	if err != nil {
		return err
	}
	d.CapNotice(len(users))
	return d.Out.Emit(table(users), users)
}

func table(users []domain.User) string {
	rows := make([][]string, 0, len(users))
	for _, u := range users {
		rows = append(rows, []string{u.ID, render.Trunc(u.Name, 24), render.Trunc(u.Handle, 20)})
	}
	return render.Table([]string{"ID", "NAME", "HANDLE"}, rows)
}
