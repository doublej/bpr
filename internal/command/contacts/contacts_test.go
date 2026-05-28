package contacts

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

func deps(account string, fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}
	return &cli.Deps{Client: fake, Out: r, Limit: 20, Account: account}, out
}

func TestListRendersContacts(t *testing.T) {
	d, out := deps("ACC-1", &beepertest.Fake{Contacts: []domain.User{
		{ID: "USR-1", Name: "Alice", Handle: "@alice"},
	}})
	if err := New().Run(context.Background(), d, []string{"list"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "USR-1") || !strings.Contains(out.String(), "Alice") {
		t.Errorf("missing contact data: %q", out.String())
	}
}

func TestListWithoutAccountErrors(t *testing.T) {
	d, _ := deps("", &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"list"}); err == nil {
		t.Fatal("want an error when no account is set")
	}
}
