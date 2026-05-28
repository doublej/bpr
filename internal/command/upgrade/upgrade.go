// Package upgrade reports how to update bpr. bpr is built from source, so updating
// means rebuilding; the risky in-place binary self-replacement is intentionally
// deferred (see the plan's gated decisions), keeping this command safe to run.
package upgrade

import (
	"context"

	"github.com/doublej/bpr/internal/cli"
)

type command struct{}

// New returns the `upgrade` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "upgrade" }
func (command) Summary() string { return "show how to update bpr (built from source)" }
func (command) Usage() string   { return "upgrade" }

func (command) Run(_ context.Context, d *cli.Deps, _ []string) error {
	human := "bpr is built from source. Update with:\n" +
		"  go install .          # if installed via go install\n" +
		"  just build-release    # stripped binary into bin/\n" +
		"In-place self-upgrade is intentionally disabled."
	machine := map[string]string{
		"method":  "source",
		"command": "go install .",
		"note":    "in-place self-upgrade is intentionally disabled",
	}
	return d.Out.Emit(human+"\n", machine)
}
