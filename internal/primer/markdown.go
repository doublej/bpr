package primer

import (
	"fmt"
	"strings"
)

// Markdown renders the contract as Markdown for a TTY consumer.
func (d Data) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s v%s\n\n%s\n\n", d.Name, d.Version, d.Purpose)
	section(&b, "Commands", d.commandLines())
	section(&b, "Global flags", d.Globals)
	section(&b, "Search syntax", d.Search)
	fmt.Fprintf(&b, "## IDs\n%s\n\n", d.IDScheme)
	fmt.Fprintf(&b, "## Output\n%s\n\n", d.Output)
	section(&b, "Error codes", d.errorLines())
	section(&b, "Workflow", d.Workflow)
	section(&b, "Live chats", d.LiveChat)
	section(&b, "Guardrails", d.Guards)
	b.WriteString(d.envLine())
	return b.String()
}

func section(b *strings.Builder, title string, lines []string) {
	fmt.Fprintf(b, "## %s\n", title)
	for _, l := range lines {
		fmt.Fprintf(b, "- %s\n", l)
	}
	b.WriteByte('\n')
}

func (d Data) commandLines() []string {
	out := make([]string, 0, len(d.Commands))
	for _, c := range d.Commands {
		out = append(out, fmt.Sprintf("%s — %s (`%s`)", c.Name, c.Summary, c.Usage))
	}
	return out
}

func (d Data) errorLines() []string {
	out := make([]string, 0, len(d.Errors))
	for _, e := range d.Errors {
		out = append(out, fmt.Sprintf("%s: %s", e.Code, e.Meaning))
	}
	return out
}

func (d Data) envLine() string {
	status := "missing"
	if d.Env.TokenSet {
		status = "set"
	}
	s := "## Detected\nBEEPER_ACCESS_TOKEN: " + status
	if d.Env.BaseURL != "" {
		s += " · BEEPER_BASE_URL: " + d.Env.BaseURL
	}
	return s + "\n"
}
