package messages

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
	"github.com/doublej/bpr/internal/session"
)

func deps(mode render.Mode, fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: mode, Out: out, Diag: &bytes.Buffer{}}
	return &cli.Deps{Client: fake, IDs: ids.Open(), Out: r, Limit: 20}, out
}

func TestListRendersMessages(t *testing.T) {
	d, out := deps(render.Human, &beepertest.Fake{Messages: []domain.Message{
		{ID: "MSG-1", Sender: "alice", Text: "hello", Timestamp: time.Now()},
	}})
	if err := New().Run(context.Background(), d, []string{"list", "CHT-1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "MSG-1") || !strings.Contains(out.String(), "alice") {
		t.Errorf("missing data: %q", out.String())
	}
}

func TestSearchRendersResults(t *testing.T) {
	d, out := deps(render.Human, &beepertest.Fake{Messages: []domain.Message{
		{ID: "MSG-1", Sender: "bob", Text: "ping", Timestamp: time.Now()},
	}})
	if err := New().Run(context.Background(), d, []string{"search", "ping"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "MSG-1") {
		t.Errorf("search missing result: %q", out.String())
	}
}

func TestSearchParsesFiltersIntoQuery(t *testing.T) {
	fake := &beepertest.Fake{}
	d, _ := deps(render.Human, fake)
	args := []string{"search", "dinner", "from:me", "has:media", "after:2026-01-01"}
	if err := New().Run(context.Background(), d, args); err != nil {
		t.Fatal(err)
	}
	q := fake.LastQuery
	if q.Text != "dinner" || q.Sender != "me" {
		t.Errorf("text/sender: got %q/%q", q.Text, q.Sender)
	}
	if len(q.Media) != 1 || q.Media[0] != "any" || q.After.IsZero() {
		t.Errorf("media/after: got %v / %v", q.Media, q.After)
	}
}

func TestSearchRemembersResultsAsRefs(t *testing.T) {
	d, _ := deps(render.Human, &beepertest.Fake{Messages: []domain.Message{
		{ID: "MSG-a"}, {ID: "MSG-b"},
	}})
	d.Session = session.New(nil)
	if err := New().Run(context.Background(), d, []string{"search", "hi"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.Session.Ref("@1"); got != "MSG-a" {
		t.Errorf("@1 = %q, want MSG-a", got)
	}
	if got, _ := d.Session.Ref("@last"); got != "MSG-b" {
		t.Errorf("@last = %q, want MSG-b", got)
	}
}

func TestSearchRankReordersByRelevance(t *testing.T) {
	d, out := deps(render.JSON, &beepertest.Fake{Messages: []domain.Message{
		{ID: "MSG-far", Text: "totally unrelated text"},
		{ID: "MSG-near", Text: "dinner plans tonight"},
	}})
	if err := New().Run(context.Background(), d, []string{"search", "dinner", "plans", "--rank"}); err != nil {
		t.Fatal(err)
	}
	o := out.String()
	if strings.Index(o, "MSG-near") > strings.Index(o, "MSG-far") {
		t.Errorf("--rank should float the relevant message first: %q", o)
	}
}

func TestSearchRejectsBadFilter(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"search", "has:banana"}); err == nil {
		t.Fatal("want error on invalid filter value")
	}
}

func TestListWithoutChatErrors(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"list"}); err == nil {
		t.Fatal("want an error when chat id is missing")
	}
}
