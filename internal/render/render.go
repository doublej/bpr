package render

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"bpr/internal/apperr"
)

// Renderer emits data to Out and diagnostics to Diag. stdout stays a clean
// payload so piped output is parseable; notices and errors go to stderr.
type Renderer struct {
	Mode   Mode
	Out    io.Writer
	Diag   io.Writer
	Fields []string // when set, JSON output is projected to these keys
}

// New builds a Renderer writing to stdout/stderr.
func New(mode Mode) *Renderer {
	return &Renderer{Mode: mode, Out: os.Stdout, Diag: os.Stderr}
}

// JSONMode reports whether machine output is active.
func (r *Renderer) JSONMode() bool { return r.Mode == JSON }

// Emit writes machine JSON when in JSON mode, else the prepared human string.
func (r *Renderer) Emit(human string, machine any) error {
	if r.Mode == JSON {
		return r.writeJSON(project(machine, r.Fields))
	}
	_, err := io.WriteString(r.Out, human)
	return err
}

// Scalar prints a bare value with no envelope, identical in both modes, so it
// pipes straight into the next command.
func (r *Renderer) Scalar(s string) error {
	_, err := fmt.Fprintln(r.Out, s)
	return err
}

// Notice writes a diagnostic line to stderr (e.g. "showing N of M").
func (r *Renderer) Notice(format string, args ...any) {
	fmt.Fprintf(r.Diag, format+"\n", args...)
}

// Fail renders a structured error: a JSON envelope on stdout in machine mode
// (so the agent can parse the failure), or a human hint on stderr otherwise.
func (r *Renderer) Fail(e *apperr.Error) {
	if r.Mode == JSON {
		_ = r.writeJSON(map[string]any{"error": e})
		return
	}
	fmt.Fprintf(r.Diag, "Error [%s]: %s\n", e.Code, e.Message)
	if e.Hint != "" {
		fmt.Fprintf(r.Diag, "  hint: %s\n", e.Hint)
	}
	if e.Suggestion != "" {
		fmt.Fprintf(r.Diag, "  try:  %s\n", e.Suggestion)
	}
}

func (r *Renderer) writeJSON(v any) error {
	enc := json.NewEncoder(r.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
