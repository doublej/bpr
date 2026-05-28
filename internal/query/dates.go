package query

import (
	"strconv"
	"time"

	"github.com/doublej/bpr/internal/apperr"
)

// parseDate accepts a relative offset into the past ("7d", "2w", "12h"), an ISO
// date ("2006-01-02"), or a full RFC3339 timestamp. now anchors relative offsets.
func parseDate(s string, now time.Time) (time.Time, error) {
	if t, ok := relative(s, now); ok {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, apperr.New(apperr.CategoryUser, "USAGE", "cannot parse date: "+s).
		WithHint("use 2006-01-02, an RFC3339 time, or a relative offset like 7d/2w/12h")
}

// relative parses "<n><unit>" offsets (d days, w weeks, h hours) into a past time.
func relative(s string, now time.Time) (time.Time, bool) {
	if len(s) < 2 {
		return time.Time{}, false
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil {
		return time.Time{}, false
	}
	switch s[len(s)-1] {
	case 'd':
		return now.AddDate(0, 0, -n), true
	case 'w':
		return now.AddDate(0, 0, -7*n), true
	case 'h':
		return now.Add(-time.Duration(n) * time.Hour), true
	}
	return time.Time{}, false
}
