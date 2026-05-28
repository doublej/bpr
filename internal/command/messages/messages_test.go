package messages

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"bpr/internal/beeper/beepertest"
	"bpr/internal/cli"
	"bpr/internal/domain"
	"bpr/internal/ids"
	"bpr/internal/render"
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

func TestListWithoutChatErrors(t *testing.T) {
	d, _ := deps(render.JSON, &beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"list"}); err == nil {
		t.Fatal("want an error when chat id is missing")
	}
}
