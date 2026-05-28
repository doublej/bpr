package query

import (
	"testing"
	"time"
)

func TestParseFreeTextAndFilters(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want Spec
	}{
		{"bare words", []string{"dinner", "plans"}, Spec{Text: "dinner plans"}},
		{"from me", []string{"from:me"}, Spec{Sender: "me"}},
		{"from others alias", []string{"from:other"}, Spec{Sender: "others"}},
		{"from id passthrough", []string{"from:USR-7Q2X"}, Spec{Sender: "USR-7Q2X"}},
		{"has media alias", []string{"has:media"}, Spec{Media: []string{"any"}}},
		{"two media", []string{"has:image", "has:video"}, Spec{Media: []string{"image", "video"}}},
		{"is group", []string{"is:group"}, Spec{ChatType: "group"}},
		{"is dm alias", []string{"is:dm"}, Spec{ChatType: "single"}},
		{"colon in text stays text", []string{"http://x.com", "3:00"}, Spec{Text: "http://x.com 3:00"}},
		{"mixed", []string{"dinner", "from:me", "has:media"},
			Spec{Text: "dinner", Sender: "me", Media: []string{"any"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Parse(c.args)
			if err != nil {
				t.Fatalf("Parse(%v): %v", c.args, err)
			}
			assertSpec(t, got, c.want)
		})
	}
}

func TestParseAbsoluteDate(t *testing.T) {
	got, err := Parse([]string{"after:2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !got.After.Equal(want) {
		t.Errorf("After = %v, want %v", got.After, want)
	}
}

func TestRankOrderByRelevance(t *testing.T) {
	docs := []string{"the weather is nice", "lunch and dinner plans", "dinner tonight?"}
	order := RankOrder("dinner plans", docs)
	if order[0] != 1 { // doc 1 overlaps both query terms → most relevant
		t.Errorf("order = %v, want index 1 first", order)
	}
}

func TestParseRejectsBadValues(t *testing.T) {
	for _, args := range [][]string{{"has:banana"}, {"is:weird"}, {"after:nope"}} {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%v): want error", args)
		}
	}
}

func assertSpec(t *testing.T, got, want Spec) {
	t.Helper()
	if got.Text != want.Text || got.Sender != want.Sender || got.ChatType != want.ChatType {
		t.Errorf("scalars: got %+v, want %+v", got, want)
	}
	if len(got.Media) != len(want.Media) {
		t.Fatalf("media: got %v, want %v", got.Media, want.Media)
	}
	for i := range want.Media {
		if got.Media[i] != want.Media[i] {
			t.Errorf("media[%d]: got %q, want %q", i, got.Media[i], want.Media[i])
		}
	}
}
