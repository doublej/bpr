package config

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/render"
)

func deps() (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &cli.Deps{Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}}, out
}

func TestSetThenGetRoundTrips(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	d, out := deps()
	if err := New().Run(context.Background(), d, []string{"set", "limit", "50"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := New().Run(context.Background(), d, []string{"get", "limit"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "50" {
		t.Errorf("get limit = %q, want 50", out.String())
	}
}

func TestSetNicknameRoundTrips(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	d, out := deps()
	if err := New().Run(context.Background(), d, []string{"set", "nickname", "Sparky"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := New().Run(context.Background(), d, []string{"get", "nickname"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "Sparky" {
		t.Errorf("get nickname = %q, want Sparky", out.String())
	}
}

func TestSetRejectsBadFormat(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	d, _ := deps()
	if err := New().Run(context.Background(), d, []string{"set", "format", "xml"}); err == nil {
		t.Fatal("want an error for an invalid format value")
	}
}

func TestUnknownKeyErrors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	d, _ := deps()
	if err := New().Run(context.Background(), d, []string{"get", "bogus"}); err == nil {
		t.Fatal("want an error for an unknown key")
	}
}
