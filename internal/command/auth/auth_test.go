package auth

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/render"
)

func deps() *cli.Deps {
	return &cli.Deps{Out: &render.Renderer{Mode: render.JSON, Out: &bytes.Buffer{}, Diag: &bytes.Buffer{}}}
}

func TestParseTTL(t *testing.T) {
	if d, err := parseTTL("2h"); err != nil || d != 2*time.Hour {
		t.Errorf("parseTTL(2h) = %v, %v", d, err)
	}
	if _, err := parseTTL("nope"); err == nil {
		t.Error("parseTTL(nope) should error")
	}
	if _, err := parseTTL("0s"); err == nil {
		t.Error("parseTTL(0s) should error (non-positive)")
	}
}

func TestResolveTTLFlagThenDefault(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // empty config → built-in default applies
	if d, err := resolveTTL([]string{"--ttl", "30m"}); err != nil || d != 30*time.Minute {
		t.Errorf("flag ttl = %v, %v, want 30m", d, err)
	}
	if d, err := resolveTTL(nil); err != nil || d != 12*time.Hour {
		t.Errorf("default ttl = %v, %v, want 12h", d, err)
	}
}

func TestLoginWithoutTokenErrors(t *testing.T) {
	t.Setenv("BEEPER_ACCESS_TOKEN", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := New().Run(context.Background(), deps(), []string{"login"}); err == nil {
		t.Fatal("login with no env token should error (and not touch the Keychain)")
	}
}

func TestUnknownSubErrors(t *testing.T) {
	if err := New().Run(context.Background(), deps(), []string{"frob"}); err == nil {
		t.Fatal("unknown subcommand should error")
	}
}
