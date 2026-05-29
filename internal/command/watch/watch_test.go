package watch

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

// run drives the watch command with fresh deps (each invocation re-opens the
// on-disk watch store, exactly like a real one-shot run).
func run(t *testing.T, fake *beepertest.Fake, args ...string) string {
	t.Helper()
	out := &bytes.Buffer{}
	d := &cli.Deps{
		Client: fake, IDs: ids.Open(), Limit: 20,
		Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}},
	}
	if err := New().Run(context.Background(), d, args); err != nil {
		t.Fatalf("watch %v: %v", args, err)
	}
	return out.String()
}

func TestAddListRemove(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fake := &beepertest.Fake{Chats: []domain.Chat{{ID: "CHT-1", Title: "Alice"}}}

	run(t, fake, "add", "CHT-1")
	if list := run(t, fake, "list"); !strings.Contains(list, "CHT-1") || !strings.Contains(list, "Alice") {
		t.Errorf("list missing sub: %q", list)
	}
	run(t, fake, "rm", "CHT-1")
	if list := run(t, fake, "list"); strings.Contains(list, "CHT-1") {
		t.Errorf("rm did not remove sub: %q", list)
	}
}

func TestCheckReturnsOnlyNewThenEmpty(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	now := time.Now()
	fake := &beepertest.Fake{
		Chats: []domain.Chat{{ID: "CHT-1", Title: "Alice"}},
		Messages: []domain.Message{
			{ID: "MSG-old", Text: "before", Timestamp: now.Add(-time.Hour)},
			{ID: "MSG-new", Text: "after", Timestamp: now.Add(time.Hour)},
		},
	}
	run(t, fake, "add", "CHT-1") // watermark = ~now

	first := run(t, fake, "check")
	if !strings.Contains(first, "MSG-new") {
		t.Errorf("check should report the message after the watermark: %q", first)
	}
	if strings.Contains(first, "MSG-old") {
		t.Errorf("check should not report the message before the watermark: %q", first)
	}
	if second := run(t, fake, "check"); strings.Contains(second, "MSG-new") {
		t.Errorf("a second check should return nothing new: %q", second)
	}
}

func TestPeekDoesNotAdvanceWatermark(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	now := time.Now()
	fake := &beepertest.Fake{
		Chats:    []domain.Chat{{ID: "CHT-1", Title: "Alice"}},
		Messages: []domain.Message{{ID: "MSG-new", Text: "hi", Timestamp: now.Add(time.Hour)}},
	}
	run(t, fake, "add", "CHT-1")

	if peek := run(t, fake, "check", "--peek"); !strings.Contains(peek, "MSG-new") {
		t.Errorf("peek should report new messages: %q", peek)
	}
	if after := run(t, fake, "check"); !strings.Contains(after, "MSG-new") {
		t.Errorf("peek must not advance the watermark, so a real check still sees it: %q", after)
	}
}
