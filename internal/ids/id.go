// Package ids hides Beeper's opaque, fully-qualified Matrix identifiers behind
// short, stable, collision-resistant handles (CHT-7Q2X, MSG-…, ACC-…, USR-…)
// and resolves them back to raw ids across separate CLI invocations.
package ids

import (
	"crypto/sha256"
	"strings"
)

// Entity-kind prefixes.
const (
	Chat    = "CHT"
	Message = "MSG"
	Account = "ACC"
	User    = "USR"
)

// crockford is base32 minus the ambiguous I, L, O, U.
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// Short derives a stable short id from an opaque raw id. The same (prefix, raw)
// always yields the same short id, so it survives re-query, filter, and sort.
func Short(prefix, raw string) string {
	sum := sha256.Sum256([]byte(prefix + ":" + raw))
	return prefix + "-" + encode(sum[:])
}

// encode renders four Crockford-base32 chars (20 bits) from the digest.
func encode(b []byte) string {
	var sb strings.Builder
	for i := 0; i < 4; i++ {
		sb.WriteByte(crockford[b[i]&0x1f])
	}
	return sb.String()
}
