package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/render"
)

// printHelp lists every command with a one-line description and points at prime
// for the full contract.
func printHelp(reg *Registry, out *render.Renderer) {
	var b strings.Builder
	b.WriteString("bpr — Better Beeper CLI for agents\n\nCommands:\n")
	for _, c := range reg.Commands() {
		fmt.Fprintf(&b, "  %-9s %s\n", c.Name(), c.Summary())
	}
	b.WriteString("\nGlobal flags: --json  --limit N  -q\n")
	fmt.Fprintf(&b, "%s\n", tokenStatus())
	b.WriteString("Run `bpr prime` for the full agent contract.\n")
	_ = out.Emit(b.String(), helpJSON(reg))
}

// tokenSet reports whether BEEPER_ACCESS_TOKEN is present (same check as doctor
// and the primer), so help can tell an agent up front if auth is configured.
func tokenSet() bool { return os.Getenv("BEEPER_ACCESS_TOKEN") != "" }

func tokenStatus() string {
	if tokenSet() {
		return "Access token: set (env)"
	}
	return "Access token: not set — export BEEPER_ACCESS_TOKEN or run `bpr auth login`"
}

func helpJSON(reg *Registry) any {
	type cmd struct {
		Name    string `json:"name"`
		Summary string `json:"summary"`
		Usage   string `json:"usage"`
	}
	cmds := make([]cmd, 0, len(reg.order))
	for _, c := range reg.Commands() {
		cmds = append(cmds, cmd{c.Name(), c.Summary(), c.Usage()})
	}
	return map[string]any{"name": "bpr", "commands": cmds, "tokenSet": tokenSet()}
}

// unknownCommand reports an unknown verb and suggests the nearest match so the
// agent self-corrects in one step.
func unknownCommand(reg *Registry, name string) *apperr.Error {
	e := apperr.New(apperr.CategoryUser, "UNKNOWN_COMMAND", "no such command: "+name).
		WithHint("run `bpr help` to list commands")
	if near := nearest(name, reg); near != "" {
		e.WithSuggestion("bpr " + near)
	}
	return e
}

func nearest(target string, reg *Registry) string {
	best, bestDist := "", 4
	for _, c := range reg.Commands() {
		if d := levenshtein(target, c.Name()); d < bestDist {
			best, bestDist = c.Name(), d
		}
	}
	return best
}

func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := []int{i}
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur = append(cur, min(cur[j-1]+1, prev[j]+1, prev[j-1]+cost))
		}
		prev = cur
	}
	return prev[len(b)]
}
