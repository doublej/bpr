// Package apperr models actionable, machine-parseable failures. Every error an
// agent sees carries a code, a category, and a retryable flag so the agent knows
// whether to fix its input, retry, or stop.
package apperr

import "fmt"

// Category tells the agent how to react to a failure.
type Category string

const (
	CategoryUser      Category = "user_error" // bad input — fix and re-run
	CategoryTransient Category = "transient"  // try again later
	CategoryUpstream  Category = "upstream"   // Beeper Desktop/API fault
	CategoryInternal  Category = "internal"   // bpr bug
)

// Error is the structured failure emitted in machine mode and printed as a
// one-line hint in human mode.
type Error struct {
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Hint       string   `json:"hint,omitempty"`
	Category   Category `json:"category"`
	Retryable  bool     `json:"retryable"`
	Suggestion string   `json:"suggestion,omitempty"`
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// New builds an error in the given category.
func New(cat Category, code, msg string) *Error {
	return &Error{Code: code, Message: msg, Category: cat, Retryable: cat == CategoryTransient}
}

// WithHint attaches a human-readable fix and returns the error for chaining.
func (e *Error) WithHint(hint string) *Error { e.Hint = hint; return e }

// WithSuggestion attaches a copy-pasteable command and returns the error.
func (e *Error) WithSuggestion(cmd string) *Error { e.Suggestion = cmd; return e }

// ExitCode maps a category to a distinct process exit code so scripts branch
// without parsing text.
func (e *Error) ExitCode() int {
	switch e.Category {
	case CategoryUser:
		return 2
	case CategoryUpstream:
		return 3
	case CategoryTransient:
		return 4
	default:
		return 1
	}
}
