package space

import (
	"strings"
	"testing"

	"github.com/joshgummersall/docket"
)

func TestParseRelease(t *testing.T) {
	for s, want := range map[string]string{"0.13.0": "0.13.0", "v1.2.10\n": "1.2.10", "dev": "", "v0.13.0-2-gabc123": "", "v0.13.0-dirty": "", "0.13": ""} {
		got := ""
		if r, ok := parseRelease(s); ok {
			got = r.String()
		}
		if got != want {
			t.Errorf("parseRelease(%q) = %q, want %q", s, got, want)
		}
	}
	a, _ := parseRelease("0.9.0")
	b, _ := parseRelease("0.10.0")
	if !a.less(b) || b.less(a) || a.less(a) {
		t.Error("0.9.0 and 0.10.0 are out of order")
	}
}

func TestChangesCoverTheVersionsSkipped(t *testing.T) {
	const log = "# Changelog\n\nintro\n\n## 0.10.0\n\nten\n\n## 0.9.0\n\nnine\n\n## 0.8.0\n\neight\n"
	for _, c := range []struct {
		old, version, want string
	}{
		{"0.8.0", "0.10.0", "0.10.0 0.9.0"},
		{"0.9.0", "0.10.0", "0.10.0"},
		{"0.8.0", "0.9.0", "0.9.0"},
		{"0.10.0", "0.10.0", ""},
		{"", "0.9.0", "0.9.0 0.8.0"},
		{"0.9.0", "dev", "0.10.0"},
	} {
		old, stamped := parseRelease(c.old)
		out := changes(log, old, stamped, c.version)
		var got []string
		for _, l := range strings.Split(out, "\n") {
			if v, ok := strings.CutPrefix(l, "## "); ok {
				got = append(got, v)
			}
		}
		if strings.Join(got, " ") != c.want || (c.want == "") != (out == "") {
			t.Errorf("from %q to %s: %q, want %s", c.old, c.version, out, c.want)
		}
	}
}

// docket upgrade and the release workflow both find sections by heading.
func TestChangelogIsWellFormed(t *testing.T) {
	var last release
	n := 0
	for _, s := range strings.Split(docket.Changelog, "\n## ")[1:] {
		title, body, _ := strings.Cut(s, "\n")
		r, ok := parseRelease(title)
		if !ok || title != r.String() {
			t.Errorf("heading %q is not a version", title)
		}
		if n > 0 && !r.less(last) {
			t.Errorf("%s is below %s: want newest first", r, last)
		}
		if !strings.Contains(body, "### What changed") || !strings.Contains(body, "### After upgrading") {
			t.Errorf("%s lacks What changed or After upgrading", r)
		}
		last, n = r, n+1
	}
	if n == 0 {
		t.Error("no sections")
	}
}
