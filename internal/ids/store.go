package ids

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Store maps short ids back to their raw SDK ids, persisted to disk so a short
// id printed by one command resolves in the next. It is a regenerable cache:
// losing it only means re-running a list/get to repopulate.
type Store struct {
	mu    sync.Mutex
	path  string
	m     map[string]string // short -> raw
	dirty bool
}

func cachePath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "bpr", "ids.json")
}

// Open loads the store; a missing or unreadable file yields an empty store.
func Open() *Store { return openAt(cachePath()) }

func openAt(path string) *Store {
	s := &Store{path: path, m: map[string]string{}}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s.m) // best-effort cache
	}
	return s
}

// Register records short→raw and returns the short id for the given raw id.
func (s *Store) Register(prefix, raw string) string {
	short := Short(prefix, raw)
	s.mu.Lock()
	if s.m[short] != raw {
		s.m[short] = raw
		s.dirty = true
	}
	s.mu.Unlock()
	return short
}

// Resolve turns user input into a raw id: a known short id maps back to its raw
// form; anything else is assumed already raw and passed through unchanged. Short
// ids are canonical uppercase, so lookup is case-insensitive for them while raw
// ids (e.g. Matrix @user:server) are left exactly as typed.
func (s *Store) Resolve(input string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if raw, ok := s.m[input]; ok {
		return raw
	}
	if up := strings.ToUpper(input); up != input {
		if raw, ok := s.m[up]; ok {
			return raw
		}
	}
	return input
}

// Flush atomically writes the store (mode 0600) only when it has changed.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s.m)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
