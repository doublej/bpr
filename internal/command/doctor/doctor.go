// Package doctor implements `doctor`: a health check over token, Beeper Desktop
// connectivity, and account status. It degrades gracefully — a failed probe
// becomes a failed check, not a crash — and exits 1 when anything is wrong.
package doctor

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/doublej/bpr/internal/authcache"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
)

type check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type report struct {
	Checks []check `json:"checks"`
	OK     bool    `json:"ok"`
}

type command struct{}

// New returns the `doctor` command.
func New() cli.Command { return command{} }

func (command) Name() string    { return "doctor" }
func (command) Summary() string { return "check token, connectivity, and accounts" }
func (command) Usage() string   { return "doctor" }

func (command) Run(ctx context.Context, d *cli.Deps, _ []string) error {
	rep := diagnose(ctx, d)
	if err := d.Out.Emit(rep.text(), rep); err != nil {
		return err
	}
	if !rep.OK {
		return cli.ExitError{Code: 1}
	}
	return nil
}

func diagnose(ctx context.Context, d *cli.Deps) report {
	checks := []check{tokenCheck()}
	h, err := d.Client.Info(ctx)
	checks = append(checks, serverCheck(h, err))
	accs, aerr := d.Client.AccountsList(ctx)
	checks = append(checks, accountsCheck(accs, aerr))
	return report{Checks: checks, OK: allOK(checks)}
}

func tokenCheck() check {
	switch {
	case os.Getenv("BEEPER_ACCESS_TOKEN") != "":
		return check{"token", true, "set (env)"}
	case authcache.Token() != "":
		return check{"token", true, "set (cached for this dir)"}
	default:
		return check{"token", false, "missing — export BEEPER_ACCESS_TOKEN or run bpr auth login"}
	}
}

func serverCheck(h domain.Health, err error) check {
	if err != nil {
		return check{"server", false, err.Error()}
	}
	return check{"server", true, fmt.Sprintf("%s %s · server %s :%d",
		h.AppName, h.AppVersion, h.ServerStatus, h.Port)}
}

func accountsCheck(accs []domain.Account, err error) check {
	if err != nil {
		return check{"accounts", false, err.Error()}
	}
	connected := 0
	for _, a := range accs {
		if a.Status == "connected" {
			connected++
		}
	}
	return check{"accounts", connected > 0,
		fmt.Sprintf("%d/%d connected", connected, len(accs))}
}

func allOK(checks []check) bool {
	for _, c := range checks {
		if !c.OK {
			return false
		}
	}
	return true
}

func detail(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func (r report) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "doctor: %s\n", detail(r.OK, "ok", "FAIL"))
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "[%s] %-9s %s\n", detail(c.OK, "ok", "!!"), c.Name, c.Detail)
	}
	return b.String()
}
