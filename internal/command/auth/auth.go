// Package auth implements the `auth` verb group: cache the Beeper access token in
// the macOS Keychain, scoped to the current directory and bounded by a TTL, so a
// command works without BEEPER_ACCESS_TOKEN set on every call. The env var always
// wins; the cache is a fallback. The store lives in internal/authcache.
package auth

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/authcache"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/settings"
)

const defaultTTL = "12h"

type command struct{}

// New returns the `auth` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "auth" }
func (command) Summary() string { return "cache the access token for this directory (Keychain, TTL)" }
func (command) Usage() string   { return "auth login [--ttl 12h] | auth status | auth logout" }

func (command) Run(_ context.Context, d *cli.Deps, args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "login":
		return runLogin(d, args[1:])
	case "status":
		return emitStatus(d)
	case "logout":
		return runLogout(d)
	default:
		return usage()
	}
}

func usage() error {
	return apperr.New(apperr.CategoryUser, "USAGE", "unknown auth subcommand").
		WithHint("auth login [--ttl 12h] | auth status | auth logout").
		WithSuggestion("bpr auth status")
}

func runLogin(d *cli.Deps, args []string) error {
	if !authcache.Available() {
		return apperr.New(apperr.CategoryUser, "UNSUPPORTED", "auth cache needs the macOS Keychain").
			WithHint("set BEEPER_ACCESS_TOKEN in the environment instead")
	}
	token := os.Getenv("BEEPER_ACCESS_TOKEN")
	if token == "" {
		return apperr.New(apperr.CategoryUser, "AUTH", "BEEPER_ACCESS_TOKEN is not set").
			WithHint("export BEEPER_ACCESS_TOKEN, then run bpr auth login")
	}
	ttl, err := resolveTTL(args)
	if err != nil {
		return err
	}
	if err := authcache.Store(token, ttl); err != nil {
		return apperr.New(apperr.CategoryInternal, "AUTH_WRITE", err.Error())
	}
	return emitStatus(d)
}

func runLogout(d *cli.Deps) error {
	if err := authcache.Clear(); err != nil {
		return apperr.New(apperr.CategoryInternal, "AUTH_WRITE", err.Error())
	}
	return d.Out.Scalar("logged out for " + cwd())
}

func emitStatus(d *cli.Deps) error {
	info := authcache.Status()
	return d.Out.Emit(statusText(info), info)
}

// resolveTTL takes --ttl, else the config default, else the built-in 12h.
func resolveTTL(args []string) (time.Duration, error) {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ttl := fs.String("ttl", "", "cache lifetime, e.g. 12h or 30m")
	if err := fs.Parse(args); err != nil {
		return 0, apperr.New(apperr.CategoryUser, "USAGE", "bad login flags: "+err.Error()).
			WithHint("auth login --ttl 12h")
	}
	return parseTTL(orElse(*ttl, orElse(settings.Load().AuthTTL, defaultTTL)))
}

func parseTTL(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, apperr.New(apperr.CategoryUser, "BAD_VALUE", "invalid ttl: "+s).
			WithHint("use a Go duration like 12h, 30m, or 2h30m")
	}
	return d, nil
}

func statusText(info authcache.Info) string {
	var b strings.Builder
	fmt.Fprintf(&b, "dir:   %s\n", info.Dir)
	fmt.Fprintf(&b, "cache: %s\n", cacheLine(info))
	fmt.Fprintf(&b, "env:   BEEPER_ACCESS_TOKEN %s\n", set(os.Getenv("BEEPER_ACCESS_TOKEN") != ""))
	return b.String()
}

func cacheLine(info authcache.Info) string {
	switch {
	case !info.Cached:
		return "none — run bpr auth login"
	case info.Expired:
		return "expired " + info.Expires.Format("2006-01-02 15:04")
	default:
		return "valid until " + info.Expires.Format("2006-01-02 15:04")
	}
}

func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func cwd() string {
	if d, err := os.Getwd(); err == nil {
		return d
	}
	return "."
}

func set(b bool) string {
	if b {
		return "set"
	}
	return "unset"
}
