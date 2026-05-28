package doctor

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/doublej/bpr/internal/beeper/beepertest"
	"github.com/doublej/bpr/internal/cli"
	"github.com/doublej/bpr/internal/domain"
	"github.com/doublej/bpr/internal/render"
)

func deps(fake *beepertest.Fake) (*cli.Deps, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &cli.Deps{Out: &render.Renderer{Mode: render.Human, Out: out, Diag: &bytes.Buffer{}}, Client: fake}, out
}

func TestHealthyReportSucceeds(t *testing.T) {
	t.Setenv("BEEPER_ACCESS_TOKEN", "tok")
	d, out := deps(&beepertest.Fake{
		Health:   domain.Health{AppName: "Beeper", AppVersion: "4.0", ServerStatus: "running", Port: 23373},
		Accounts: []domain.Account{{ID: "ACC-1", Status: "connected"}},
	})
	if err := New().Run(context.Background(), d, nil); err != nil {
		t.Fatalf("healthy doctor should not error, got %v", err)
	}
	if !strings.Contains(out.String(), "doctor: ok") {
		t.Errorf("want ok report: %q", out.String())
	}
}

func TestUnhealthyReportExits1(t *testing.T) {
	t.Setenv("BEEPER_ACCESS_TOKEN", "")
	d, out := deps(&beepertest.Fake{Err: errors.New("down")})
	err := New().Run(context.Background(), d, nil)
	var ee cli.ExitError
	if !errors.As(err, &ee) || ee.Code != 1 {
		t.Fatalf("want ExitError{1}, got %v", err)
	}
	if !strings.Contains(out.String(), "FAIL") {
		t.Errorf("report should still print on failure: %q", out.String())
	}
}
