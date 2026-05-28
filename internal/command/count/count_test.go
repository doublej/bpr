package count

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/render"
)

func deps(fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}
	return &cli.Deps{Client: fake, IDs: ids.Open(), Out: r, Limit: 20}, out
}

func TestCountMessagesEmitsNumber(t *testing.T) {
	fake := &beepertest.Fake{Messages: []domain.Message{{ID: "MSG-1"}, {ID: "MSG-2"}, {ID: "MSG-3"}}}
	d, out := deps(fake)
	if err := New().Run(context.Background(), d, []string{"messages", "from:me"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "3" {
		t.Errorf("count = %q, want 3", out.String())
	}
	if fake.LastQuery.Limit != 0 {
		t.Errorf("count must be unbounded, got limit %d", fake.LastQuery.Limit)
	}
}

func TestCountRequiresQuery(t *testing.T) {
	d, _ := deps(&beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"messages"}); err == nil {
		t.Fatal("want error when no query is given")
	}
}

func TestCountUnknownSubcommandErrors(t *testing.T) {
	d, _ := deps(&beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"people", "x"}); err == nil {
		t.Fatal("want error on unknown count subcommand")
	}
}
