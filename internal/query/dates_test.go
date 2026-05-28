package query

import (
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	now := time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in   string
		want time.Time
	}{
		{"7d", now.AddDate(0, 0, -7)},
		{"2w", now.AddDate(0, 0, -14)},
		{"12h", now.Add(-12 * time.Hour)},
		{"2026-01-15", time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)},
		{"2026-01-15T09:30:00Z", time.Date(2026, 1, 15, 9, 30, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			got, err := parseDate(c.in, now)
			if err != nil {
				t.Fatalf("parseDate(%q): %v", c.in, err)
			}
			if !got.Equal(c.want) {
				t.Errorf("parseDate(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestParseDateRejectsGarbage(t *testing.T) {
	for _, in := range []string{"nope", "2026-13-01", "5x", ""} {
		if _, err := parseDate(in, time.Now()); err == nil {
			t.Errorf("parseDate(%q): want error", in)
		}
	}
}
