package pick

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

// In tests stdout is not a TTY, so pick always takes the non-interactive path.
func TestPickChatsListsCandidatesNonInteractive(t *testing.T) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.JSON, Out: out, Diag: &bytes.Buffer{}}
	d := &cli.Deps{
		Client: &beepertest.Fake{Chats: []domain.Chat{{ID: "CHT-1", Title: "Team"}}},
		IDs:    ids.Open(), Out: r, Limit: 20,
	}
	if err := New().Run(context.Background(), d, []string{"chats"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "CHT-1") || !strings.Contains(out.String(), "Team") {
		t.Errorf("pick fallback should list candidates: %q", out.String())
	}
}

func TestPickUnknownSubcommandErrors(t *testing.T) {
	d := &cli.Deps{Out: &render.Renderer{Mode: render.JSON, Out: &bytes.Buffer{}, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, []string{"people"}); err == nil {
		t.Fatal("want an error for an unknown pick subcommand")
	}
}
