package authcache

import (
	"os"
	"testing"
	"time"
)

// memVault is an in-memory vault so tests never touch the real Keychain.
type memVault map[string]string

func (m memVault) get(a string) (string, error) {
	v, ok := m[a]
	if !ok {
		return "", os.ErrNotExist
	}
	return v, nil
}
func (m memVault) set(a, v string) error { m[a] = v; return nil }
func (m memVault) del(a string) error    { delete(m, a); return nil }

func useMem(t *testing.T) memVault {
	t.Helper()
	m := memVault{}
	old := backend
	backend = m
	t.Cleanup(func() { backend = old })
	return m
}

func TestStoreTokenRoundTrip(t *testing.T) {
	useMem(t)
	if err := Store("tok-1", time.Hour); err != nil {
		t.Fatal(err)
	}
	if got := Token(); got != "tok-1" {
		t.Errorf("Token() = %q, want tok-1", got)
	}
}

func TestExpiredTokenIsHidden(t *testing.T) {
	useMem(t)
	cwd, _ := os.Getwd()
	if err := put(cwd, "stale", time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := Token(); got != "" {
		t.Errorf("expired token should be hidden, got %q", got)
	}
	if s := Status(); !s.Cached || !s.Expired {
		t.Errorf("status = %+v, want cached and expired", s)
	}
}

func TestClearRemovesToken(t *testing.T) {
	useMem(t)
	_ = Store("tok", time.Hour)
	if err := Clear(); err != nil {
		t.Fatal(err)
	}
	if got := Token(); got != "" {
		t.Errorf("after Clear Token() = %q, want empty", got)
	}
}

func TestScopedByDirectory(t *testing.T) {
	m := useMem(t)
	_ = put("/proj/a", "ta", time.Now().Add(time.Hour))
	_ = put("/proj/b", "tb", time.Now().Add(time.Hour))
	if tok, _, _ := lookup("/proj/a"); tok != "ta" {
		t.Errorf("/proj/a = %q, want ta", tok)
	}
	if tok, _, _ := lookup("/proj/b"); tok != "tb" {
		t.Errorf("/proj/b = %q, want tb", tok)
	}
	if len(m) != 2 {
		t.Errorf("want 2 distinct entries, got %d", len(m))
	}
}
