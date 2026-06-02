package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/authcache"
	"github.com/doublej/bpr/internal/beeper"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/query"
	"github.com/doublej/bpr/internal/render"
	"github.com/doublej/bpr/internal/session"
	"github.com/doublej/bpr/internal/settings"
)

const defaultLimit = 20

// Deps are the shared services threaded into every command.
type Deps struct {
	Client   beeper.Client
	IDs      *ids.Store
	Session  *session.Store
	Out      *render.Renderer
	Reg      *Registry
	Quiet    bool
	Limit    int
	Account  string // resolved raw account id; "" = all accounts
	Nickname string // agent's chat persona, prepended by send ("" = none)
}

// Main parses globals, merges saved defaults, builds deps, dispatches, and maps
// the returned error to a process exit code.
func Main(args []string, reg *Registry) int {
	g := parseGlobals(args)
	cfg := settings.Load()
	store := ids.Open()
	defer func() { _ = store.Flush() }()

	verb := first(g.Rest)
	cmd, known := reg.Get(verb)
	out := render.New(mode(g.JSON, cfg.Format, render.IsTTY(), known && isArtifact(cmd)))
	out.Fields = g.Fields
	out.OutPath = g.Out

	if verb == "" || isHelp(verb) {
		printHelp(reg, out)
		return 0
	}
	if !known {
		out.Fail(unknownCommand(reg, verb))
		return 2
	}
	return fail(out, cmd.Run(context.Background(), deps(store, out, reg, g, cfg), g.Rest[1:]))
}

func first(xs []string) string {
	if len(xs) > 0 {
		return xs[0]
	}
	return ""
}

func isHelp(s string) bool { return s == "-h" || s == "--help" || s == "help" }

// mode folds a saved format default into the once-only mode resolution: an
// explicit --json (or format "json") forces JSON; "md" (or a raw artifact) forces Human.
func mode(flagJSON bool, format string, isTTY, raw bool) render.Mode {
	return render.ResolveMode(flagJSON || format == "json", isTTY, raw || format == "md")
}

// deps assembles dependencies, letting flags override saved defaults.
func deps(store *ids.Store, out *render.Renderer, reg *Registry, g Globals, cfg settings.Config) *Deps {
	limit := g.Limit
	if limit <= 0 {
		limit = cfg.Limit
	}
	return &Deps{
		Client: beeper.Open(beeperEnv(), store), IDs: store, Session: session.Open(),
		Out: out, Reg: reg, Quiet: g.Quiet,
		Limit: resolveLimit(limit), Account: store.Resolve(orElse(g.Account, cfg.Account)),
		Nickname: cfg.Nickname,
	}
}

func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// beeperEnv sources the token from BEEPER_ACCESS_TOKEN, falling back to the
// per-directory cache when the env var is unset (the env var always wins).
func beeperEnv() beeper.Config {
	token := os.Getenv("BEEPER_ACCESS_TOKEN")
	if token == "" {
		token = authcache.Token()
	}
	return beeper.Config{Token: token, BaseURL: os.Getenv("BEEPER_BASE_URL")}
}

func resolveLimit(l int) int {
	if l <= 0 {
		return defaultLimit
	}
	return l
}

// SearchQuery folds a parsed query Spec into a backend Query, applying the
// resolved account and limit and turning a short-id sender into its raw id.
func (d *Deps) SearchQuery(spec query.Spec) beeper.Query {
	sender := spec.Sender
	if sender != "" && sender != "me" && sender != "others" {
		sender = d.IDs.Resolve(sender)
	}
	return beeper.Query{
		Text: spec.Text, Account: d.Account, Limit: d.Limit, Sender: sender,
		Media: spec.Media, ChatType: spec.ChatType, After: spec.After, Before: spec.Before,
	}
}

// Remember saves the ordered ids of a result set as @1..@N / @last for next time.
func (d *Deps) Remember(ids []string) {
	if d.Session != nil && len(ids) > 0 {
		d.Session.Remember(ids)
	}
}

// ResolveRef turns user input into a raw id, first expanding an @N/@last ref from
// the last result set, then falling back to short- or raw-id resolution.
func (d *Deps) ResolveRef(arg string) string {
	if short, ok := d.RefShort(arg); ok {
		arg = short
	}
	return d.IDs.Resolve(arg)
}

// RefShort expands an @N/@last ref to its short id, if a session is present.
func (d *Deps) RefShort(arg string) (string, bool) {
	if d.Session == nil {
		return "", false
	}
	return d.Session.Ref(arg)
}

// Dispatch runs another verb-group's subcommand, reusing its rendering (used by
// open to forward to chats/messages get).
func (d *Deps) Dispatch(ctx context.Context, verb, sub, arg string) error {
	cmd, ok := d.Reg.Get(verb)
	if !ok {
		return apperr.New(apperr.CategoryInternal, "INTERNAL", "no command "+verb)
	}
	return cmd.Run(ctx, d, []string{sub, arg})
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
