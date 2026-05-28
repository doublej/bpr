package send

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/ids"
	"github.com/doublej/bpr/internal/render"
)

func deps(fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	r := &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}
	return &cli.Deps{Client: fake, IDs: ids.Open(), Out: r, Limit: 20}, out
}

func TestSendPrintsNewID(t *testing.T) {
	fake := &beepertest.Fake{}
	d, out := deps(fake)
	if err := New().Run(context.Background(), d, []string{"CHT-1", "hello", "world"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "MSG-new" {
		t.Errorf("output = %q, want MSG-new", out.String())
	}
	if fake.LastSend.Text != "hello world" || fake.LastSend.Chat != "CHT-1" {
		t.Errorf("send params = %+v", fake.LastSend)
	}
}

func TestSendDryRunDoesNotSend(t *testing.T) {
	fake := &beepertest.Fake{}
	d, out := deps(fake)
	if err := New().Run(context.Background(), d, []string{"CHT-1", "hi", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "dry-run") {
		t.Errorf("want dry-run notice, got %q", out.String())
	}
	if fake.LastSend.Text != "" {
		t.Error("dry-run must not call the client")
	}
}

func TestSendNeedsChatAndText(t *testing.T) {
	d, _ := deps(&beepertest.Fake{})
	if err := New().Run(context.Background(), d, []string{"CHT-1"}); err == nil {
		t.Fatal("want an error when text is missing")
	}
}
