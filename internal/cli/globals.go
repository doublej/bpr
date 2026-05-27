package cli

import (
	"strconv"
	"strings"
)

// Globals are flags accepted anywhere on the line, since an agent won't recall
// their position. They are pulled out, leaving the verb and its args in Rest.
type Globals struct {
	JSON  bool
	Quiet bool
	Limit int
	Rest  []string
}

func parseGlobals(args []string) Globals {
	g := Globals{Limit: -1}
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--json":
			g.JSON = true
		case args[i] == "-q" || args[i] == "--quiet":
			g.Quiet = true
		case args[i] == "--limit" && i+1 < len(args):
			i++
			g.Limit = atoiOr(args[i], -1)
		case strings.HasPrefix(args[i], "--limit="):
			g.Limit = atoiOr(strings.TrimPrefix(args[i], "--limit="), -1)
		default:
			g.Rest = append(g.Rest, args[i])
		}
	}
	return g
}

func atoiOr(s string, fallback int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return fallback
}
