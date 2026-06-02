package watch

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Sub is one watched chat plus a watermark: Since is the timestamp of the newest
// message already seen, so a check returns only messages that arrived after it.
// Chat is the short CHT- id (stable and user-facing); Added records when the
// subscription began. Keywords are optional wake-words: when set, a check
// returns only new messages containing one of them; empty means every new
// message wakes the agent.
type Sub struct {
	Chat     string    `json:"chat"`
	Title    string    `json:"title"`
	Since    time.Time `json:"since"`
	Added    time.Time `json:"added"`
	Keywords []string  `json:"keywords,omitempty"`
}

// Store persists watch subscriptions at ~/.config/bpr/watch.json (honoring
// XDG_CONFIG_HOME) so a subscription survives across one-shot invocations.
type Store struct {
	path string
	subs []Sub
}

func path() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(base, "bpr", "watch.json")
}

// Open loads the store; a missing or unreadable file yields an empty store.
func Open() *Store { return openAt(path()) }

func openAt(p string) *Store {
	s := &Store{path: p}
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, &s.subs) // best-effort; a bad file is an empty store
	}
	return s
}

// newStore returns an in-memory store with no persistence; for tests.
func newStore() *Store { return &Store{} }

// List returns the subscriptions sorted by chat id for stable output.
func (s *Store) List() []Sub {
	out := append([]Sub(nil), s.subs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Chat < out[j].Chat })
	return out
}

// Get returns the subscription for a short chat id, if present.
func (s *Store) Get(chat string) (Sub, bool) {
	for _, sub := range s.subs {
		if sub.Chat == chat {
			return sub, true
		}
	}
	return Sub{}, false
}

// Upsert inserts or replaces the subscription for sub.Chat and persists.
// Advancing a watermark is just an Upsert with a newer Since.
func (s *Store) Upsert(sub Sub) error {
	for i := range s.subs {
		if s.subs[i].Chat == sub.Chat {
			s.subs[i] = sub
			return s.save()
		}
	}
	s.subs = append(s.subs, sub)
	return s.save()
}

// Remove deletes the subscription for a short chat id; ok is false if absent.
func (s *Store) Remove(chat string) (bool, error) {
	for i := range s.subs {
		if s.subs[i].Chat == chat {
			s.subs = append(s.subs[:i], s.subs[i+1:]...)
			return true, s.save()
		}
	}
	return false, nil
}

func (s *Store) save() error {
	if s.path == "" { // in-memory store (tests): nothing to persist
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.subs, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
