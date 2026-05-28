package session

import (
	"path/filepath"
	"testing"
)

func TestRefResolvesIndexLastAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	s := openAt(path)
	s.Remember([]string{"CHT-1", "CHT-2", "CHT-3"})

	reopened := openAt(path) // a fresh process must see the saved refs
	cases := []struct {
		token string
		want  string
		ok    bool
	}{
		{"@1", "CHT-1", true},
		{"@3", "CHT-3", true},
		{"@last", "CHT-3", true},
		{"@4", "", false},
		{"@0", "", false},
		{"CHT-1", "", false}, // not a ref
		{"@nope", "", false},
	}
	for _, c := range cases {
		got, ok := reopened.Ref(c.token)
		if got != c.want || ok != c.ok {
			t.Errorf("Ref(%q) = (%q,%t), want (%q,%t)", c.token, got, ok, c.want, c.ok)
		}
	}
}

func TestEmptyStoreHasNoRefs(t *testing.T) {
	s := openAt(filepath.Join(t.TempDir(), "missing.json"))
	if _, ok := s.Ref("@last"); ok {
		t.Error("empty store should have no @last")
	}
}
