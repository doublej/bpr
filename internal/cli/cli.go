package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"bpr/internal/apperr"
	"bpr/internal/beeper"
	"bpr/internal/ids"
	"bpr/internal/render"
)

const defaultLimit = 20

// Deps are the shared services threaded into every command.
type Deps struct {
	Client  beeper.Client
	IDs     *ids.Store
	Out     *render.Renderer
	Reg     *Registry
	Quiet   bool
	Limit   int
	Account string // resolved raw account id; "" = all accounts
}

// Main parses globals, builds deps, dispatches to a command, and maps the
// returned error to a process exit code.
func Main(args []string, reg *Registry) int {
	g := parseGlobals(args)
	store := ids.Open()
	defer func() { _ = store.Flush() }()

	verb := ""
	if len(g.Rest) > 0 {
		verb = g.Rest[0]
	}
	cmd, known := reg.Get(verb)
	out := render.New(render.ResolveMode(g.JSON, render.IsTTY(), known && isArtifact(cmd)))
	out.Fields = g.Fields

	if verb == "" || isHelp(verb) {
		printHelp(reg, out)
		return 0
	}
	if !known {
		out.Fail(unknownCommand(reg, verb))
		return 2
	}
	d := &Deps{
		Client: beeper.Open(loadConfig(), store),
		IDs:    store, Out: out, Reg: reg, Quiet: g.Quiet,
		Limit: resolveLimit(g.Limit), Account: store.Resolve(g.Account),
	}
	return fail(out, cmd.Run(context.Background(), d, g.Rest[1:]))
}

func isHelp(s string) bool { return s == "-h" || s == "--help" || s == "help" }

func loadConfig() beeper.Config {
	return beeper.Config{Token: os.Getenv("BEEPER_ACCESS_TOKEN"), BaseURL: os.Getenv("BEEPER_BASE_URL")}
}

func resolveLimit(l int) int {
	if l <= 0 {
		return defaultLimit
	}
	return l
}

// CapNotice warns on stderr when a result set was likely truncated at the limit,
// so the agent knows output was capped and how to widen it.
func (d *Deps) CapNotice(n int) {
	if !d.Quiet && d.Limit > 0 && n >= d.Limit {
		d.Out.Notice("showing first %d (use --limit to widen)", n)
	}
}

// ExitError signals a specific exit code when the command has already produced
// its own output (e.g. doctor printing an unhealthy report); fail does not
// render an error envelope for it.
type ExitError struct{ Code int }

func (e ExitError) Error() string { return fmt.Sprintf("exit %d", e.Code) }

// fail maps an error to an exit code, rendering structured errors as-is and
// wrapping anything unexpected as an internal error.
func fail(out *render.Renderer, err error) int {
	if err == nil {
		return 0
	}
	var ee ExitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		ae = apperr.New(apperr.CategoryInternal, "INTERNAL", err.Error())
	}
	out.Fail(ae)
	return ae.ExitCode()
}
