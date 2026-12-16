package space

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/joshgummersall/docket"
)

// VersionFile holds the docket version that last wrote the space's scaffold
// (ADR 0029). Only a release writes it. Spaces from before 0.13.0 lack it.
const VersionFile = MarkerDir + "/version"

var releaseRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// release is a released version, 1.2.3. A development build ("dev",
// "v1.2.3-4-gabc") is not one.
type release [3]int

func parseRelease(s string) (release, bool) {
	m := releaseRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return release{}, false
	}
	var r release
	for i := range r {
		r[i], _ = strconv.Atoi(m[i+1])
	}
	return r, true
}

func (r release) String() string { return fmt.Sprintf("%d.%d.%d", r[0], r[1], r[2]) }

func (r release) less(o release) bool {
	for i := range r {
		if r[i] != o[i] {
			return r[i] < o[i]
		}
	}
	return false
}

// stamp reads the space's VersionFile; false when there is none.
func stamp(root string) (release, bool, error) {
	b, err := os.ReadFile(filepath.Join(root, VersionFile))
	if errors.Is(err, fs.ErrNotExist) {
		return release{}, false, nil
	}
	if err != nil {
		return release{}, false, err
	}
	r, ok := parseRelease(string(b))
	if !ok {
		return release{}, false, fmt.Errorf("%s holds %q: want a version such as 0.13.0", VersionFile, strings.TrimSpace(string(b)))
	}
	return r, true, nil
}

// writeStamp records version in the space, if it is a release.
func writeStamp(root, version string) error {
	r, ok := parseRelease(version)
	if !ok {
		return nil
	}
	return os.WriteFile(filepath.Join(root, VersionFile), []byte(r.String()+"\n"), 0o644)
}

// VersionNotice is one line when the space and this docket differ in
// version, else "". A development build never gives one.
func VersionNotice(root, version string) string {
	cur, ok := parseRelease(version)
	if !ok {
		return ""
	}
	old, stamped, err := stamp(root)
	switch {
	case err != nil:
		return err.Error()
	case !stamped:
		return fmt.Sprintf("docket %s is installed, and this space is from before 0.13.0: run `docket upgrade` to bring the space up to it.", cur)
	case old.less(cur):
		return fmt.Sprintf("docket %s is installed, and this space is at %s: run `docket upgrade` to bring the space up to it.", cur, old)
	case cur.less(old):
		return fmt.Sprintf("This space is at docket %s, but %s is installed: upgrade docket on this machine.", old, cur)
	}
	return ""
}

// changes returns the changelog sections newer than the space's stamp and no
// newer than version, newest first; every one up to version when the space
// has no stamp. A development build counts as newer than every release.
func changes(changelog string, old release, stamped bool, version string) string {
	cur, isRelease := parseRelease(version)
	var out []string
	for _, s := range strings.Split("\n"+changelog, "\n## ")[1:] {
		title, _, _ := strings.Cut(s, "\n")
		r, ok := parseRelease(title)
		if !ok || stamped && !old.less(r) || isRelease && cur.less(r) {
			continue
		}
		out = append(out, "## "+strings.TrimSpace(s))
	}
	if len(out) == 0 {
		return ""
	}
	from := "Changes since docket " + old.String()
	if !stamped {
		from = "Changes since docket 0.10 (this space had no version stamp, so some may be in place already)"
	}
	return "# " + from + "\n\n" + strings.Join(out, "\n\n") + "\n"
}

// upgradeNotes is what docket upgrade reports for a space with this stamp.
func upgradeNotes(old release, stamped bool, version string) string {
	return changes(docket.Changelog, old, stamped, version)
}
