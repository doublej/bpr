package agent

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/render"
)

func TestPrimeListsRegisteredCommands(t *testing.T) {
	reg := cli.NewRegistry()
	reg.Add(New()) // prime lists itself
	out := &bytes.Buffer{}
	d := &cli.Deps{Reg: reg, Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, nil); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "# bpr v") || !strings.Contains(got, "prime") {
		t.Errorf("prime output missing contract or command: %q", got)
	}
}
