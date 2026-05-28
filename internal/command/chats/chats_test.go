package chats

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/render"
)

func deps(mode render.Mode, fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: mode, Out: out, Diag: &bytes.Buffer{}}
	return &cli.Deps{Client: fake, IDs: ids.Open(), Out: r, Limit: 20}, out
}

func TestListRendersHumanTable(t *testing.T) {
	d, out := deps(render.Human, &beepertest.Fake{Chats: []domain.Chat{
		{ID: "CHT-1", Title: "Team", Network: "slack", Unread: 2},
	}})
	if err := New().Run(context.Background(), d, []string{"list"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "CHT-1") || !strings.Contains(out.String(), "Team") {
		t.Errorf("table missing data: %q", out.String())
	}
}

func TestGetEmitsJSON(t *testing.T) {
	d, out := deps(render.JSON, &beepertest.Fake{Chats: []domain.Chat{{ID: "CHT-1", Title: "Team"}}})
	if err := New().Run(context.Background(), d, []string{"get", "CHT-1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"id": "CHT-1"`) {
		t.Errorf("json missing id: %q", out.String())
	}
}

func TestSearchRendersResults(t *testing.T) {
	d, out := deps(render.Human, &beepertest.Fake{Chats: []domain.Chat{{ID: "CHT-1", Title: "Team"}}})
	if err := New().Run(context.Background(), d, []string{"search", "team", "chat"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "CHT-1") {
		t.Errorf("search missing result: %q", out.String())
	}
}

func TestSearchWithoutQueryErrors(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"search"}); err == nil {
		t.Fatal("want a usage error when query is missing")
	}
}

func TestStaleSortsOldestFirstWithCutoff(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	fake := &beepertest.Fake{Chats: []domain.Chat{
		{ID: "CHT-new", Activity: newer}, {ID: "CHT-old", Activity: old},
	}}
	d, out := deps(render.Human, fake)
	if err := New().Run(context.Background(), d, []string{"stale", "--days", "10"}); err != nil {
		t.Fatal(err)
	}
	if o := out.String(); strings.Index(o, "CHT-old") > strings.Index(o, "CHT-new") {
		t.Errorf("stale should list oldest first: %q", o)
	}
	if fake.LastQuery.Before.IsZero() {
		t.Error("stale must set a Before cutoff")
	}
}

func TestStaleRejectsBadDays(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"stale", "--days", "soon"}); err == nil {
		t.Fatal("want error on non-numeric --days")
	}
}

func TestUnknownSubcommandErrors(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"frobnicate"}); err == nil {
		t.Fatal("want a usage error for unknown subcommand")
	}
}
