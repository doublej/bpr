package apperr

import "testing"

func TestExitCodeByCategory(t *testing.T) {
	cases := map[Category]int{
		CategoryUser:      2,
		CategoryUpstream:  3,
		CategoryTransient: 4,
		CategoryInternal:  1,
	}
	for cat, want := range cases {
		if got := New(cat, "C", "m").ExitCode(); got != want {
			t.Errorf("ExitCode(%s) = %d, want %d", cat, got, want)
		}
	}
}

func TestTransientIsRetryable(t *testing.T) {
	if !New(CategoryTransient, "C", "m").Retryable {
		t.Error("transient errors should be retryable by default")
	}
	if New(CategoryUser, "C", "m").Retryable {
		t.Error("user errors should not be retryable")
	}
}

func TestChainingSetsFields(t *testing.T) {
	e := New(CategoryUser, "BAD", "boom").WithHint("do x").WithSuggestion("bpr x")
	if e.Hint != "do x" || e.Suggestion != "bpr x" {
		t.Errorf("chaining did not set fields: %+v", e)
	}
}
