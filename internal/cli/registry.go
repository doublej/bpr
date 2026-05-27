// Package cli is the composition root: it parses global flags, assembles shared
// dependencies, dispatches to a verb-group command, and maps errors to exit
// codes. Command packages import cli; cli imports none of them, so main wires
// the registry without an import cycle.
package cli

import "context"

// Command is one verb-group (chats, messages, …). It performs its own
// second-level dispatch on args[0] (list/get/…).
type Command interface {
	Name() string
	Summary() string
	Usage() string
	Run(ctx context.Context, d *Deps, args []string) error
}

// RawArtifact marks a command whose output is a readable text artifact (like
// prime's contract): it stays Markdown even when piped, emitting JSON only when
// --json is explicit. Future takeout/export commands will implement it too.
type RawArtifact interface {
	RawArtifact() bool
}

func isArtifact(c Command) bool {
	a, ok := c.(RawArtifact)
	return ok && a.RawArtifact()
}

// Registry holds commands in registration order.
type Registry struct {
	m     map[string]Command
	order []string
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{m: map[string]Command{}} }

// Add registers a command under its name.
func (r *Registry) Add(c Command) {
	r.m[c.Name()] = c
	r.order = append(r.order, c.Name())
}

// Get looks up a command by name.
func (r *Registry) Get(name string) (Command, bool) {
	c, ok := r.m[name]
	return c, ok
}

// Commands returns the registered commands in registration order.
func (r *Registry) Commands() []Command {
	out := make([]Command, 0, len(r.order))
	for _, n := range r.order {
		out = append(out, r.m[n])
	}
	return out
}
