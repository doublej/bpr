package open

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/command/chats"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/render"
	"github.com/doublej/bpr/internal/session"
)

func TestOpenRefForwardsToChatsGet(t *testing.T) {
	out := &bytes.Buffer{}
	reg := cli.NewRegistry()
	reg.Add(chats.New())
	fake := &beepertest.Fake{Chats: []domain.Chat{{ID: "CHT-1", Title: "Team"}}}
	d := &cli.Deps{
		Client: fake, IDs: ids.Open(), Session: session.New([]string{"CHT-1"}),
		Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}, Reg: reg, Limit: 20,
	}
	if err := New().Run(context.Background(), d, []string{"@1"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Team") {
		t.Errorf("open @1 should render the chat: %q", out.String())
	}
}

func TestOpenRejectsUnknownShape(t *testing.T) {
	d := &cli.Deps{Out: &render.Renderer{Mode: render.JSON, Out: &bytes.Buffer{}, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, []string{"not-a-ref"}); err == nil {
		t.Fatal("want a usage error for a non-ref, non-id argument")
	}
}
