// Package query parses bpr's compact search syntax into a Spec the command layer
// folds into a backend request. The grammar is frozen at v1: bare words are
// literal text; recognized key:value tokens narrow the search
// (from:, has:, is:, after:, before:). An unrecognized key is treated as literal
// text, so a colon in a message (a URL, a time like 3:00) still searches.
package query

import (
	"strings"
	"time"
)

// Spec is a parsed query: free text plus structured filters. A zero value on any
// field means "no filter on this field".
type Spec struct {
	Text     string    // literal words, space-joined
	Sender   string    // "me", "others", or a user id
	Media    []string  // required media types: any|image|video|link|file
	ChatType string    // "group" or "single"
	After    time.Time // results strictly after this time
	Before   time.Time // results strictly before this time
}

// Parse turns query tokens into a Spec, anchoring relative dates to now. It errors
// only on a recognized filter with an invalid value (has:banana, after:nope).
func Parse(args []string) (Spec, error) { return parseAt(args, time.Now()) }

func parseAt(args []string, now time.Time) (Spec, error) {
	var s Spec
	var words []string
	for _, tok := range args {
		key, val, ok := splitFilter(tok)
		if !ok {
			words = append(words, tok)
			continue
		}
		if err := s.apply(key, val, now); err != nil {
			return Spec{}, err
		}
	}
	s.Text = strings.Join(words, " ")
	return s, nil
}

// splitFilter reports whether tok is a recognized key:value filter; otherwise the
// token (including any colon) is left for literal text.
func splitFilter(tok string) (key, val string, ok bool) {
	k, v, found := strings.Cut(tok, ":")
	k = strings.ToLower(k)
	if !found || v == "" || !recognized(k) {
		return "", "", false
	}
	return k, v, true
}

func recognized(key string) bool {
	switch key {
	case "from", "has", "is", "after", "before":
		return true
	}
	return false
}

func (s *Spec) apply(key, val string, now time.Time) error {
	switch key {
	case "from":
		s.Sender = sender(val)
		return nil
	case "has":
		return s.addMedia(val)
	case "is":
		return s.setChatType(val)
	case "after":
		return s.setDate(&s.After, val, now)
	case "before":
		return s.setDate(&s.Before, val, now)
	}
	return nil
}
