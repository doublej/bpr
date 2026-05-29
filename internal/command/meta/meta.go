// Package meta holds bpr's own metadata commands.
package meta

import (
	"context"

	"github.com/doublej/bpr/internal/cli"
)

// Version is bpr's release version.
const Version = "0.2.0"

type command struct{}

// New returns the `version` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "version" }
func (command) Summary() string { return "print the bpr version" }
func (command) Usage() string   { return "version" }

// Run prints the bare version string in both modes so it pipes cleanly.
func (command) Run(_ context.Context, d *cli.Deps, _ []string) error {
	return d.Out.Scalar(Version)
}
