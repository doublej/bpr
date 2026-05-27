package accounts

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"bpr/internal/beeper/beepertest"
	"bpr/internal/cli"
	"bpr/internal/domain"
	"bpr/internal/ids"
	"bpr/internal/render"
)

func TestNoArgDefaultsToList(t *testing.T) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.JSON, Out: out, Diag: &bytes.Buffer{}}
	d := &cli.Deps{Out: r, IDs: ids.Open(), Limit: 20, Client: &beepertest.Fake{Accounts: []domain.Account{
		{ID: "ACC-1", Network: "slack", Status: "connected", User: domain.User{Name: "Me"}},
	}}}
	if err := New().Run(context.Background(), d, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ACC-1") || !strings.Contains(out.String(), "connected") {
		t.Errorf("missing account data: %q", out.String())
	}
}
