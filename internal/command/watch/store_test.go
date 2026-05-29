package watch

import (
	"path/filepath"
	"testing"
	"time"
)

func TestUpsertGetSaveReload(t *testing.T) {
	p := filepath.Join(t.TempDir(), "watch.json")
	s := openAt(p)
	now := time.Now()
	if err := s.Upsert(Sub{Chat: "CHT-1", Title: "Alice", Since: now, Added: now}); err != nil {
		t.Fatal(err)
	}
	if got, ok := s.Get("CHT-1"); !ok || got.Title != "Alice" {
		t.Errorf("get = %+v ok=%v", got, ok)
	}
	if got, ok := openAt(p).Get("CHT-1"); !ok || got.Title != "Alice" {
		t.Errorf("after reload get = %+v ok=%v", got, ok)
	}
}

func TestUpsertReplacesInPlace(t *testing.T) {
	s := newStore()
	_ = s.Upsert(Sub{Chat: "CHT-1", Title: "a"})
	_ = s.Upsert(Sub{Chat: "CHT-1", Title: "b"})
	if n := len(s.List()); n != 1 {
		t.Fatalf("upsert should replace, got %d rows", n)
	}
	if got, _ := s.Get("CHT-1"); got.Title != "b" {
		t.Errorf("title = %q, want b", got.Title)
	}
}

func TestRemoveReportsAbsence(t *testing.T) {
	s := newStore()
	_ = s.Upsert(Sub{Chat: "CHT-1"})
	ok, err := s.Remove("CHT-1")
	if err != nil || !ok {
		t.Fatalf("remove present: ok=%v err=%v", ok, err)
	}
	if _, present := s.Get("CHT-1"); present {
		t.Error("still present after remove")
	}
	if again, _ := s.Remove("CHT-1"); again {
		t.Error("removing an absent sub should report false")
	}
}
