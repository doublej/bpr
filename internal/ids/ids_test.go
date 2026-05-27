package ids

import "testing"

func TestShortIsStableAndPrefixed(t *testing.T) {
	a := Short(Chat, "!room:beeper.com")
	b := Short(Chat, "!room:beeper.com")
	if a != b {
		t.Errorf("Short not stable: %q != %q", a, b)
	}
	if a[:4] != "CHT-" {
		t.Errorf("missing prefix: %q", a)
	}
	if len(a) != 8 {
		t.Errorf("want PREFIX-XXXX (8 chars), got %q", a)
	}
}

func TestShortDiffersByPrefixAndRaw(t *testing.T) {
	if Short(Chat, "x") == Short(Message, "x") {
		t.Error("same short id across prefixes")
	}
	if Short(Chat, "x") == Short(Chat, "y") {
		t.Error("same short id across raw ids")
	}
}

func TestStripMatrix(t *testing.T) {
	cases := map[string]string{
		"@alice:beeper.com": "alice",
		"!room:server":      "room",
		"alice":             "alice",
		"":                  "",
	}
	for in, want := range cases {
		if got := StripMatrix(in); got != want {
			t.Errorf("StripMatrix(%q) = %q, want %q", in, got, want)
		}
	}
}
