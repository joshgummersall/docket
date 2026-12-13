package space

import (
	"crypto/rand"
	"regexp"
	"strings"
)

// alphabet is Crockford's base32 in lowercase: no i, l, o or u, so IDs are
// easy to read aloud and hard to mistype.
const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

// validID: alphabet characters, at least one digit and one letter. The
// digit and letter keep [2024] and [test] in prose from reading as links.
func validID(s string) bool {
	if len(s) < 4 || len(s) > 12 {
		return false
	}
	digit, letter := false, false
	for _, c := range s {
		switch {
		case !strings.ContainsRune(alphabet, c):
			return false
		case c >= '0' && c <= '9':
			digit = true
		default:
			letter = true
		}
	}
	return digit && letter
}

// newID returns an ID not in taken: 4 characters, longer only when 4
// keeps colliding.
func newID(taken map[string]bool) string {
	for n := 4; ; n++ {
		for try := 0; try < 20; try++ {
			b := make([]byte, n)
			rand.Read(b)
			for i := range b {
				b[i] = alphabet[b[i]&31]
			}
			if id := string(b); validID(id) && !taken[id] {
				return id
			}
		}
	}
}

var (
	linkRe   = regexp.MustCompile(`\[([0-9a-z]{4,12})\]`)
	fenceRe  = regexp.MustCompile("(?ms)^\\s*```.*?^\\s*```[^\n]*$")
	inlineRe = regexp.MustCompile("`[^`\n]*`")
)

// Links returns the IDs a markdown text links to as [k3f9]. Code is
// skipped, as are markdown links ([text](url), [text][ref]), reference
// labels ([ref]: url) and images.
func Links(text string) []string {
	text = fenceRe.ReplaceAllString(text, "")
	text = inlineRe.ReplaceAllString(text, "")
	var out []string
	for _, m := range linkRe.FindAllStringSubmatchIndex(text, -1) {
		before, after := byte(' '), byte(' ')
		if m[0] > 0 {
			before = text[m[0]-1]
		}
		if m[1] < len(text) {
			after = text[m[1]]
		}
		if strings.IndexByte("]!\\", before) >= 0 || strings.IndexByte("(:[", after) >= 0 {
			continue
		}
		if id := text[m[2]:m[3]]; validID(id) {
			out = append(out, id)
		}
	}
	return out
}
