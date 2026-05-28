package render

import (
	"bytes"
	"strings"
	"testing"

	"bpr/internal/apperr"
)

func TestResolveMode(t *testing.T) {
	cases := []struct {
		explicitJSON, isTTY, raw bool
		want                     Mode
	}{
		{true, true, false, JSON},   // explicit wins even on a TTY
		{false, false, false, JSON}, // piped → JSON
		{false, true, false, Human}, // TTY → human
		{false, false, true, Human}, // raw artifact never auto-JSON
	}
	for _, c := range cases {
		if got := ResolveMode(c.explicitJSON, c.isTTY, c.raw); got != c.want {
			t.Errorf("ResolveMode(%v,%v,%v) = %v, want %v", c.explicitJSON, c.isTTY, c.raw, got, c.want)
		}
	}
}

func newBuf(mode Mode) (*Renderer, *bytes.Buffer, *bytes.Buffer) {
	out, diag := &bytes.Buffer{}, &bytes.Buffer{}
	return &Renderer{Mode: mode, Out: out, Diag: diag}, out, diag
}

func TestEmitSwitchesOnMode(t *testing.T) {
	r, out, _ := newBuf(JSON)
	_ = r.Emit("human", map[string]string{"k": "v"})
	if !strings.Contains(out.String(), `"k": "v"`) {
		t.Errorf("JSON mode did not emit JSON: %q", out.String())
	}
	r, out, _ = newBuf(Human)
	_ = r.Emit("human-text", map[string]string{"k": "v"})
	if out.String() != "human-text" {
		t.Errorf("human mode = %q, want human-text", out.String())
	}
}

func TestFailJSONGoesToStdoutHumanToStderr(t *testing.T) {
	e := apperr.New(apperr.CategoryUser, "BAD", "boom").WithHint("fix it")
	r, out, _ := newBuf(JSON)
	r.Fail(e)
	if !strings.Contains(out.String(), `"code": "BAD"`) {
		t.Errorf("JSON error not on stdout: %q", out.String())
	}
	r, out, diag := newBuf(Human)
	r.Fail(e)
	if out.Len() != 0 {
		t.Errorf("human error leaked to stdout: %q", out.String())
	}
	if !strings.Contains(diag.String(), "fix it") {
		t.Errorf("human hint missing from stderr: %q", diag.String())
	}
}

func TestEmitProjectsFields(t *testing.T) {
	r, out, _ := newBuf(JSON)
	r.Fields = []string{"id"}
	_ = r.Emit("h", []map[string]any{{"id": "X", "title": "hide-me"}})
	s := out.String()
	if !strings.Contains(s, `"id": "X"`) || strings.Contains(s, "hide-me") {
		t.Errorf("projection should keep id and drop title: %q", s)
	}
}

func TestTableIsDenseAndAligned(t *testing.T) {
	got := Table([]string{"ID", "TITLE"}, [][]string{{"CHT-1", "hi"}, {"CHT-22", "yo"}})
	if strings.ContainsAny(got, "│─┼") {
		t.Errorf("table has box chrome: %q", got)
	}
	if !strings.Contains(got, "CHT-22  yo") {
		t.Errorf("columns not aligned: %q", got)
	}
}

func TestTrunc(t *testing.T) {
	if got := Trunc("hello world", 5); got != "hell…" {
		t.Errorf("Trunc = %q, want hell…", got)
	}
	if got := Trunc("hi", 5); got != "hi" {
		t.Errorf("Trunc short = %q, want hi", got)
	}
}
