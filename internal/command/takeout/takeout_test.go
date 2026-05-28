package takeout

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/render"
)

func TestTakeoutWritesTranscriptAndPrintsPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.md")
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}, OutPath: path}
	d := &cli.Deps{Client: &beepertest.Fake{Messages: []domain.Message{
		{ID: "MSG-1", Sender: "Alice", Text: "hi there"},
	}}, IDs: ids.Open(), Out: r, Limit: 20}

	if err := New().Run(context.Background(), d, []string{"CHT-1"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != path {
		t.Errorf("stdout = %q, want path %q", out.String(), path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Alice") || !strings.Contains(string(data), "hi there") {
		t.Errorf("transcript missing content: %q", data)
	}
}

func TestTakeoutNeedsChat(t *testing.T) {
	d := &cli.Deps{Out: &render.Renderer{Mode: render.JSON, Out: &bytes.Buffer{}, Diag: &bytes.Buffer{}}}
	if err := New().Run(context.Background(), d, nil); err == nil {
		t.Fatal("want an error when no chat is given")
	}
}
