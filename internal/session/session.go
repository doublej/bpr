// Package session persists the ordered short ids of the most recent result set,
// so an agent can refer back to them as @1..@N or @last in the next command
// without re-running the search. Like the id cache it is regenerable: losing it
// only means the @-refs reset on the next list or search.
package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Store holds the ids of the last result set, persisted across invocations.
type Store struct {
	path string
	ids  []string
}

func cachePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "bpr", "session.json")
}

// Open loads the store; a missing or unreadable file yields an empty store.
func Open() *Store { return openAt(cachePath()) }

func openAt(path string) *Store {
	s := &Store{path: path}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s.ids) // best-effort cache
	}
	return s
}

// New returns an in-memory store seeded with ids (no persistence); for tests.
func New(ids []string) *Store { return &Store{ids: ids} }

// Remember replaces the saved result set with ids and writes it to disk.
func (s *Store) Remember(ids []string) {
	s.ids = ids
	_ = s.save() // best-effort: a failed write only drops the @-refs
}

// Ref resolves @N (1-based) or @last to a remembered short id; ok is false for a
// non-ref token or an out-of-range index.
func (s *Store) Ref(token string) (string, bool) {
	if !strings.HasPrefix(token, "@") {
		return "", false
	}
	key := token[1:]
	if key == "last" {
		return s.last()
	}
	n, err := strconv.Atoi(key)
	if err != nil || n < 1 || n > len(s.ids) {
		return "", false
	}
	return s.ids[n-1], true
}

func (s *Store) last() (string, bool) {
	if len(s.ids) == 0 {
		return "", false
	}
	return s.ids[len(s.ids)-1], true
}

func (s *Store) save() error {
	if s.path == "" { // in-memory store (tests): nothing to persist
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s.ids)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
