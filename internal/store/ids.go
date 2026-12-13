package store

import (
	"crypto/rand"
	"encoding/binary"
	"time"
)

// alphabet is Crockford's base32 in lowercase: no i, l, o or u, so IDs are
// easy to read aloud and hard to mistype.
const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

// newULID returns a 26-character ULID: 48 bits of milliseconds, then 80
// random bits. ULIDs sort by creation time.
func newULID(t time.Time) string {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], uint64(t.UnixMilli())<<16)
	rand.Read(b[6:])
	return encode(b)
}

// encode writes 128 bits as 26 base32 characters, high bits first.
func encode(b [16]byte) string {
	hi := binary.BigEndian.Uint64(b[:8])
	lo := binary.BigEndian.Uint64(b[8:])
	out := make([]byte, 26)
	for i := 25; i >= 0; i-- {
		out[i] = alphabet[lo&31]
		lo = lo>>5 | hi<<59
		hi >>= 5
	}
	return string(out)
}

// newShortID returns n random base32 characters. Short IDs are stored, not
// derived, so an ID never changes as other items are added.
func newShortID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[b[i]&31]
	}
	return string(b)
}
