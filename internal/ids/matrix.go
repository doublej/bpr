package ids

import "strings"

// StripMatrix reduces a fully-qualified Matrix id to a readable handle:
// "@alice:beeper.com" → "alice", "!room:server" → "room". Anything that is not
// a Matrix id is returned unchanged.
func StripMatrix(id string) string {
	if id == "" {
		return ""
	}
	s := id
	if s[0] == '@' || s[0] == '!' {
		s = s[1:]
	}
	if i := strings.IndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	return s
}
