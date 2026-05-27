// Package render resolves the output mode once and emits either a dense
// human view (TTY) or machine JSON (piped), keeping stdout as clean payload.
package render

import "os"

// Mode is the chosen output format.
type Mode int

const (
	// Human is a dense, box-chrome-free view for a terminal.
	Human Mode = iota
	// JSON is machine output, emitted when piped or forced with --json.
	JSON
)

// ResolveMode picks the mode once: an explicit --json always wins; raw-artifact
// commands never auto-switch; otherwise a non-TTY stdout means JSON.
func ResolveMode(explicitJSON, isTTY, raw bool) Mode {
	switch {
	case explicitJSON:
		return JSON
	case raw:
		return Human
	case !isTTY:
		return JSON
	default:
		return Human
	}
}

// IsTTY reports whether stdout is a terminal, using only the standard library.
func IsTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
