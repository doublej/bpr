package ids

import (
	"path/filepath"
	"testing"
)

func TestRegisterResolveRoundTrip(t *testing.T) {
	s := openAt(filepath.Join(t.TempDir(), "ids.json"))
	short := s.Register(Chat, "!room:beeper.com")
	if got := s.Resolve(short); got != "!room:beeper.com" {
		t.Errorf("Resolve(%q) = %q, want raw", short, got)
	}
}

func TestResolvePassesThroughUnknown(t *testing.T) {
	s := openAt(filepath.Join(t.TempDir(), "ids.json"))
	if got := s.Resolve("!raw:id"); got != "!raw:id" {
		t.Errorf("unknown input should pass through, got %q", got)
	}
}

func TestFlushPersistsAcrossOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ids.json")
	s := openAt(path)
	short := s.Register(Message, "msg-raw-123")
	if err := s.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	reopened := openAt(path)
	if got := reopened.Resolve(short); got != "msg-raw-123" {
		t.Errorf("after reopen Resolve(%q) = %q, want raw", short, got)
	}
}
