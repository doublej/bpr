// Package agent implements `prime` — bpr's one-shot agent contract, derived
// from the live command registry so it can never drift from the real CLI.
package agent

import (
	"context"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/command/meta"
	"github.com/doublej/bpr/internal/primer"
)

type command struct{}

// New returns the `prime` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "prime" }
func (command) Summary() string { return "print the full agent contract" }
func (command) Usage() string   { return "prime" }

// RawArtifact keeps the contract in Markdown even when piped — it is meant to be
// read; --json still forces the machine form.
func (command) RawArtifact() bool { return true }

func (command) Run(_ context.Context, d *cli.Deps, _ []string) error {
	data := primer.New(meta.Version, commands(d), primer.DetectEnv())
	return d.Out.Emit(data.Markdown(), data)
}

func commands(d *cli.Deps) []primer.Command {
	out := make([]primer.Command, 0, len(d.Reg.Commands()))
	for _, c := range d.Reg.Commands() {
		out = append(out, primer.Command{Name: c.Name(), Summary: c.Summary(), Usage: c.Usage()})
	}
	return out
}
