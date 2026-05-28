package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/doublej/bpr/internal/apperr"
	"github.com/doublej/bpr/internal/render"
)

func TestParseGlobalsPullsFlagsFromAnywhere(t *testing.T) {
	g := parseGlobals([]string{"chats", "--limit", "5", "list", "--json"})
	if !g.JSON || g.Limit != 5 {
		t.Errorf("globals = %+v, want JSON+limit 5", g)
	}
	want := []string{"chats", "list"}
	if len(g.Rest) != 2 || g.Rest[0] != want[0] || g.Rest[1] != want[1] {
		t.Errorf("rest = %v, want %v", g.Rest, want)
	}
}

func TestParseGlobalsFieldsAndAccount(t *testing.T) {
	g := parseGlobals([]string{"chats", "list", "--fields", "id,title", "--account=ACC-1"})
	if g.Account != "ACC-1" {
		t.Errorf("account = %q, want ACC-1", g.Account)
	}
	if len(g.Fields) != 2 || g.Fields[0] != "id" || g.Fields[1] != "title" {
		t.Errorf("fields = %v, want [id title]", g.Fields)
	}
}

func TestResolveLimitDefaults(t *testing.T) {
	if resolveLimit(-1) != defaultLimit || resolveLimit(0) != defaultLimit {
		t.Error("unset limit should fall back to default")
	}
	if resolveLimit(7) != 7 {
		t.Error("explicit limit should win")
	}
}

func TestModeFoldsConfigFormat(t *testing.T) {
	if mode(false, "json", true, false) != render.JSON {
		t.Error("format json should force JSON even on a TTY")
	}
	if mode(false, "md", false, false) != render.Human {
		t.Error("format md should force Human even when piped")
	}
	if mode(true, "md", true, false) != render.JSON {
		t.Error("explicit --json should win over format md")
	}
}

func TestNearestSuggestsClosestCommand(t *testing.T) {
	reg := NewRegistry()
	reg.Add(stubCmd{name: "chats"})
	reg.Add(stubCmd{name: "messages"})
	if got := nearest("chat", reg); got != "chats" {
		t.Errorf("nearest(chat) = %q, want chats", got)
	}
	if got := nearest("zzzzzz", reg); got != "" {
		t.Errorf("nearest(zzzzzz) = %q, want empty", got)
	}
}

func TestFailMapsAppErrorExitCode(t *testing.T) {
	out := &render.Renderer{Mode: render.JSON, Out: &bytes.Buffer{}, Diag: &bytes.Buffer{}}
	code := fail(out, apperr.New(apperr.CategoryUser, "X", "y"))
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if fail(out, nil) != 0 {
		t.Error("nil error should exit 0")
	}
}

func TestIsArtifactDetectsRawCommands(t *testing.T) {
	if isArtifact(stubCmd{name: "chats"}) {
		t.Error("a plain command should not be a raw artifact")
	}
	if !isArtifact(rawCmd{stubCmd{name: "prime"}}) {
		t.Error("a RawArtifact command should be detected (stays Markdown when piped)")
	}
}

type stubCmd struct{ name string }

func (s stubCmd) Name() string                               { return s.name }
func (s stubCmd) Summary() string                            { return "" }
func (s stubCmd) Usage() string                              { return "" }
func (s stubCmd) Run(context.Context, *Deps, []string) error { return nil }

type rawCmd struct{ stubCmd }

func (rawCmd) RawArtifact() bool { return true }
