package settings

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	want := Config{Limit: 50, Account: "ACC-1", Format: "json"}
	if err := saveAt(p, want); err != nil {
		t.Fatal(err)
	}
	if got := loadAt(p); got != want {
		t.Errorf("roundtrip = %+v, want %+v", got, want)
	}
}

func TestLoadMissingIsZero(t *testing.T) {
	if got := loadAt(filepath.Join(t.TempDir(), "none.json")); got != (Config{}) {
		t.Errorf("missing config should be the zero value, got %+v", got)
	}
}
