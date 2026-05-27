package meta

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"bpr/internal/cli"
	"bpr/internal/render"
)

func TestVersionPrintsBareScalar(t *testing.T) {
	out := &bytes.Buffer{}
	d := &cli.Deps{Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, nil); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != Version {
		t.Errorf("version output = %q, want %q", out.String(), Version)
	}
}
