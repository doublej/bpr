package upgrade

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/render"
)

func TestUpgradeReportsRebuildCommand(t *testing.T) {
	out := &bytes.Buffer{}
	d := &cli.Deps{Out: &render.Renderer{Mode: render.JSON, Out: out, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "go install") {
		t.Errorf("upgrade should report the rebuild command: %q", out.String())
	}
}
