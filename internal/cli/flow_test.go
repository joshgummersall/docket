package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

var idRE = regexp.MustCompile(`\[([0-9a-z]{4,8})\]`)
var batchRE = regexp.MustCompile(`docket undo ([0-9a-z]{6})`)

// id returns the first short ID in out.
func id(t *testing.T, out string) string {
	t.Helper()
	m := idRE.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no id in %q", out)
	}
	return m[1]
}

func (ta *testApp) runErr(args ...string) (string, error) {
	ta.out.Reset()
	err := ta.App.run(args)
	return ta.out.String(), err
}

func contains(t *testing.T, label, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("%s: missing %q in:\n%s", label, w, out)
		}
	}
}

func excludes(t *testing.T, label, out string, nots ...string) {
	t.Helper()
	for _, w := range nots {
		if strings.Contains(out, w) {
			t.Errorf("%s: unexpected %q in:\n%s", label, w, out)
		}
	}
}

// The whole GTD loop: capture, clarify through apply, engage, complete,
// review, undo.
func TestGTDLoop(t *testing.T) {
	ta := newTestApp(t) // today is Saturday 2026-12-12
	home := id(t, ta.run(t, "new", "area", "Home"))
	leak := id(t, ta.run(t, "capture", "plumber"))
	tax := id(t, ta.run(t, "capture", "taxes"))
	junk := id(t, ta.run(t, "capture", "old idea"))

	batch := `{"reason": "clarify", "changes": [
	  {"op": "create", "ref": "$k", "kind": "project", "title": "Kitchen repair", "set": {"parent_id": "` + home + `", "deadline": "2026-12-14"}},
	  {"op": "update", "item": "` + leak + `", "reason": "user: Ace quoted lowest",
	   "set": {"title": "Call Ace Plumbing about leak", "bucket": "active", "parent_id": "$k"}, "tags_add": ["@calls"]},
	  {"op": "update", "item": "` + tax + `", "set": {"title": "File taxes", "bucket": "active", "start_date": "2027-01-15"}},
	  {"op": "update", "item": "` + junk + `", "set": {"state": "canceled"}}
	]}`
	ta.stdin = strings.NewReader(batch)
	out := ta.run(t, "apply", "-", "--actor", "claude")
	contains(t, "apply", out, "Created [", "Kitchen repair", "Updated [", "Call Ace Plumbing")
	applyBatch := batchRE.FindStringSubmatch(out)[1]

	contains(t, "inbox", ta.run(t, "inbox"), "Inbox zero.")
	contains(t, "anytime", ta.run(t, "anytime"), "Home / Kitchen repair", "Call Ace Plumbing about leak · #@calls")
	contains(t, "anytime tag", ta.run(t, "anytime", "@calls"), "Call Ace")
	excludes(t, "anytime other tag", ta.run(t, "anytime", "@errands"), "Call Ace")
	today := ta.run(t, "today")
	contains(t, "today", today, "## Deadlines", "Kitchen repair", "due 2026-12-14 (2d)")
	contains(t, "upcoming", ta.run(t, "upcoming"), "2027-01-15", "File taxes")
	excludes(t, "anytime", ta.run(t, "anytime"), "File taxes")

	ctx := ta.run(t, "context", leak)
	contains(t, "context", ctx, "## Captured", "via cli", "renamed from \"plumber\"", "user: Ace quoted lowest", "Kitchen repair")

	log := ta.run(t, "log", "--by", "claude")
	contains(t, "log", log, "claude", "filed under", "canceled")

	// Waiting, then the review flags it after 7 days.
	ta.run(t, "wait", leak, "Ace")
	contains(t, "waiting", ta.run(t, "waiting"), "waiting on Ace since today")
	excludes(t, "anytime after wait", ta.run(t, "anytime"), "Call Ace")
	ta.now = func() time.Time { return time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC) }
	review := ta.run(t, "review")
	contains(t, "review", review, "## 3. Waiting 7+ days", "Call Ace Plumbing", "overdue 6d")

	// Undo the whole clarify batch.
	out = ta.run(t, "undo", applyBatch)
	contains(t, "undo", out, "Reversed 4 change(s)")
	inbox := ta.run(t, "inbox")
	contains(t, "inbox after undo", inbox, "plumber", "taxes", "old idea")
}

func TestRepeatAndDefer(t *testing.T) {
	ta := newTestApp(t)
	water := id(t, ta.run(t, "new", "action", "Water plants", "--repeat", "every 5 days from completion", "--start", "today"))
	out := ta.run(t, "done", water)
	contains(t, "done", out, "Done ["+water+"] Water plants", "Next repeat [", "starts 2026-12-17")
	contains(t, "upcoming", ta.run(t, "upcoming"), "2026-12-17", "Water plants")

	x := id(t, ta.run(t, "capture", "write report"))
	contains(t, "defer", ta.run(t, "defer", x, "mon"), "Deferred ["+x+"]")
	for _, d := range []string{"+1w", "+2w", "+3w"} {
		ta.run(t, "defer", x, d)
	}
	contains(t, "review", ta.run(t, "review"), "deferred 3 times")
	contains(t, "log", ta.run(t, "log", x), "deferred to 2026-12-19 (was 2026-12-14)")
}

func TestSetEditAndLinks(t *testing.T) {
	ta := newTestApp(t)
	area := id(t, ta.run(t, "new", "area", "Health"))
	old := id(t, ta.run(t, "new", "note", "Dentist", "--parent", area, "--body", "Dr. Lee on Main St"))
	ta.run(t, "edit", old, "--find", "Dr. Lee", "--replace", "Dr. Kim")
	contains(t, "show", ta.run(t, "show", old), "Dr. Kim on Main St", "body edited")

	if _, err := ta.runErr("edit", old, "--find", "nowhere", "--replace", "x"); err == nil {
		t.Error("edit --find with no match should fail")
	}
	ta.editor = func(path string) error { return os.WriteFile(path, []byte("Dr. Park, new office"), 0o600) }
	ta.run(t, "edit", old)
	contains(t, "show after editor", ta.run(t, "show", old), "Dr. Park, new office")

	n := id(t, ta.run(t, "new", "note", "Dentist (new)", "--parent", area))
	ta.run(t, "link", n, "supersedes", old)
	contains(t, "show old", ta.run(t, "show", old), "superseded by ["+n+"]")
	contains(t, "area", ta.run(t, "show", area), "Superseded and closed notes")

	a := id(t, ta.run(t, "new", "action", "Book cleaning", "--parent", area))
	ta.run(t, "set", a, "deadline=2026-12-31", "+@calls", "heading=Q4")
	contains(t, "show", ta.run(t, "show", a), "deadline 2026-12-31", "#@calls", "heading Q4")
	ta.run(t, "set", a, "deadline=", "untag=@calls")
	contains(t, "show cleared", ta.run(t, "show", a), "\naction · open · active · in Health · heading Q4\n")

	if _, err := ta.runErr("set", a, "parent="+a); err == nil {
		t.Error("an action cannot be its own parent")
	}
}

func TestRenderWritesViewsAndReadOnlyMirror(t *testing.T) {
	ta := newTestApp(t)
	n := id(t, ta.run(t, "new", "note", "Wifi setup", "--body", "Router is in the closet"))
	views := filepath.Join(ta.data, "state", "views")
	for _, v := range []string{"today", "inbox", "review", "projects"} {
		if _, err := os.Stat(filepath.Join(views, v+".md")); err != nil {
			t.Errorf("view %s: %v", v, err)
		}
	}
	mirror := filepath.Join(ta.data, "state", "bodies", n+"-wifi-setup.md")
	fi, err := os.Stat(mirror)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o444 {
		t.Errorf("mirror mode = %v, want read-only", fi.Mode().Perm())
	}
	b, _ := os.ReadFile(mirror)
	contains(t, "mirror", string(b), "Router is in the closet", "docket edit "+n)

	// A retitle renames the mirror file and removes the old one.
	ta.run(t, "set", n, "title=Network setup")
	if _, err := os.Stat(mirror); !os.IsNotExist(err) {
		t.Errorf("old mirror still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ta.data, "state", "bodies", n+"-network-setup.md")); err != nil {
		t.Error(err)
	}
}

func TestDropFolderIngest(t *testing.T) {
	ta := newTestApp(t)
	drop := filepath.Join(t.TempDir(), "drop")
	os.MkdirAll(drop, 0o700)
	os.MkdirAll(filepath.Join(ta.cfg, "docket"), 0o700)
	os.WriteFile(filepath.Join(ta.cfg, "docket", "config.toml"), []byte(`drop_dir = "`+drop+`"`), 0o600)
	os.WriteFile(filepath.Join(drop, "note.txt"), []byte("Buy filters\nthe 20x25 ones"), 0o600)
	os.WriteFile(filepath.Join(drop, ".hidden.icloud"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(drop, "2025 W-2.pdf"), []byte("%PDF"), 0o600)
	os.MkdirAll(filepath.Join(drop, "subdir"), 0o700)

	inbox := ta.run(t, "inbox")
	contains(t, "inbox", inbox, "Buy filters", "2025 W-2.pdf")
	for _, gone := range []string{"note.txt", "2025 W-2.pdf"} {
		if _, err := os.Stat(filepath.Join(drop, gone)); !os.IsNotExist(err) {
			t.Errorf("%s not moved", gone)
		}
	}
	for _, keep := range []string{".hidden.icloud", "subdir"} {
		if _, err := os.Stat(filepath.Join(drop, keep)); err != nil {
			t.Errorf("%s should be left alone: %v", keep, err)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(drop, ".ingested"))
	if len(entries) != 2 {
		t.Errorf("ingested = %d files", len(entries))
	}
	var pdf string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), "2025 W-2.pdf") {
			pdf = filepath.Join(drop, ".ingested", e.Name())
		}
	}
	if pdf == "" {
		t.Fatal("pdf not in .ingested")
	}
	id := regexp.MustCompile(`\[([0-9a-z]{4})\] 2025 W-2\.pdf`).FindStringSubmatch(inbox)
	if id == nil {
		t.Fatalf("no pdf item:\n%s", inbox)
	}
	show := ta.run(t, "show", id[1])
	contains(t, "show", show, "File: `"+pdf+"`", "via drop", pdf)

	// A second run captures nothing new.
	inbox = ta.run(t, "inbox")
	if strings.Count(inbox, "Buy filters") != 1 || strings.Count(inbox, "W-2") != 1 {
		t.Errorf("duplicate capture:\n%s", inbox)
	}
}

func TestSecretsRefusedUnlessForced(t *testing.T) {
	ta := newTestApp(t)
	if _, err := ta.runErr("capture", "wifi password: hunter22"); err == nil || !strings.Contains(err.Error(), "password") {
		t.Errorf("err = %v", err)
	}
	if _, err := ta.runErr("capture", "wifi password: hunter22", "--force"); err != nil {
		t.Error(err)
	}
	if _, err := ta.runErr("new", "note", "key", "--body", "AKIAABCDEFGHIJKLMNOP"); err == nil {
		t.Error("AWS key accepted")
	}
	if _, err := ta.runErr("new", "note", "W-2", "--body", "SSN 123-45-6789"); err == nil || !strings.Contains(err.Error(), "Social Security") {
		t.Errorf("SSN: err = %v", err)
	}
	if _, err := ta.runErr("new", "note", "Vet", "--body", "Call 555-123-4567 on 2026-12-13"); err != nil {
		t.Errorf("phone and date refused: %v", err)
	}
}

func TestBackupAndKeep(t *testing.T) {
	ta := newTestApp(t)
	ta.run(t, "capture", "x")
	dir := filepath.Join(t.TempDir(), "backups")
	for i := 0; i < 3; i++ {
		i := i
		ta.now = func() time.Time { return time.Date(2026, 12, 12, 9, i, 0, 0, time.UTC) }
		ta.run(t, "backup", dir, "--keep", "2")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("backups = %d, want 2", len(entries))
	}
}

func TestParseDate(t *testing.T) {
	sat := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	tests := map[string]string{
		"today": "2026-12-12", "tomorrow": "2026-12-13", "mon": "2026-12-14", "saturday": "2026-12-19",
		"next-week": "2026-12-14", "+3d": "2026-12-15", "+2w": "2026-12-26", "+1m": "2027-01-12",
		"2027-03-01": "2027-03-01", "none": "",
	}
	for in, want := range tests {
		got, err := parseDate(in, sat)
		if err != nil || got != want {
			t.Errorf("parseDate(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := parseDate("someday soon", sat); err == nil {
		t.Error("bad date accepted")
	}
}

func TestParallelDropIngestCapturesOnce(t *testing.T) {
	ta := newTestApp(t)
	drop := filepath.Join(t.TempDir(), "drop")
	os.MkdirAll(drop, 0o700)
	os.MkdirAll(filepath.Join(ta.cfg, "docket"), 0o700)
	os.WriteFile(filepath.Join(ta.cfg, "docket", "config.toml"), []byte(`drop_dir = "`+drop+`"`), 0o600)
	for i := 0; i < 20; i++ {
		os.WriteFile(filepath.Join(drop, fmt.Sprintf("n%02d.txt", i)), []byte(fmt.Sprintf("drop item %d", i)), 0o600)
	}
	ta.run(t, "init")
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := newTestApp(t)
			b.data, b.cfg = ta.data, ta.cfg
			b.App.run([]string{"inbox"})
		}()
	}
	wg.Wait()
	out := ta.run(t, "inbox")
	if n := strings.Count(out, "drop item"); n != 20 {
		t.Errorf("captured %d, want 20", n)
	}
}

func TestLogActorFilterAndConfigZero(t *testing.T) {
	ta := newTestApp(t)
	ta.run(t, "capture", "mine")
	ta.run(t, "capture", "claudes", "--actor", "claude")
	ta.actor = "user"
	out := ta.run(t, "log", "--actor", "claude")
	contains(t, "log --actor", out, "claudes")
	excludes(t, "log --actor", out, "] mine")

	os.MkdirAll(filepath.Join(ta.cfg, "docket"), 0o700)
	os.WriteFile(filepath.Join(ta.cfg, "docket", "config.toml"), []byte("deadline_window_days = 0\n"), 0o600)
	ta.App.cfg = nil // config is read once per App
	ta.run(t, "new", "action", "due tomorrow", "--deadline", "tomorrow")
	excludes(t, "today with window 0", ta.run(t, "today"), "due tomorrow")
}

// create in apply matches docket new: clarified items skip the inbox unless
// the bucket says otherwise.
func TestApplyCreateSkipsInbox(t *testing.T) {
	ta := newTestApp(t)
	area := id(t, ta.run(t, "new", "area", "Home"))
	ta.stdin = strings.NewReader(`{"reason": "t", "changes": [
	  {"op": "create", "kind": "note", "title": "Filed note", "set": {"parent_id": "` + area + `"}},
	  {"op": "create", "kind": "decision", "title": "Loose decision"},
	  {"op": "create", "kind": "action", "title": "Loose action"},
	  {"op": "create", "kind": "action", "title": "Explicit inbox", "bucket": "inbox"}
	]}`)
	ta.run(t, "apply", "-", "--actor", "claude")
	inbox := ta.run(t, "inbox")
	contains(t, "inbox", inbox, "Explicit inbox")
	excludes(t, "inbox", inbox, "Filed note", "Loose decision", "Loose action")
	contains(t, "anytime", ta.run(t, "anytime"), "Loose action")
}

// Links to closed items stay listed in show and context, marked with
// their state.
func TestLinksMarkClosedItems(t *testing.T) {
	ta := newTestApp(t)
	a := id(t, ta.run(t, "new", "area", "Garden"))
	b := id(t, ta.run(t, "new", "area", "Home"))
	act := id(t, ta.run(t, "new", "action", "Buy soil", "--parent", b))
	ta.run(t, "link", a, "relates_to", b)
	ta.run(t, "link", act, "relates_to", b)

	out := ta.run(t, "show", b)
	contains(t, "show before", out, "related to ["+a+"] Garden\n")
	excludes(t, "show before", out, "(archived)")

	ta.run(t, "archive", a)
	ta.run(t, "done", act)
	for _, cmd := range []string{"show", "context"} {
		out := ta.run(t, cmd, b)
		contains(t, cmd, out, "related to ["+a+"] Garden _(archived)_", "related to ["+act+"] Buy soil _(done)_")
	}
	// The closed item's own view marks nothing: Home is open.
	out = ta.run(t, "show", a)
	contains(t, "show archived", out, "relates to ["+b+"] Home\n")
}

func TestSearchListsUnfiledFiles(t *testing.T) {
	ta := newTestApp(t)
	home, _ := ta.home()
	docs := filepath.Join(home, "Documents")
	os.MkdirAll(filepath.Join(ta.cfg, "docket"), 0o700)
	os.WriteFile(filepath.Join(ta.cfg, "docket", "config.toml"), []byte(`file_search_dirs = ["~/Documents", "/elsewhere"]`), 0o600)
	var calls [][]string
	ta.mdfind = func(dirs []string, query string) ([]string, error) {
		calls = append(calls, append(append([]string{}, dirs...), query))
		return []string{
			filepath.Join(docs, "Tax", "2025 W-2.pdf"),
			filepath.Join(docs, "Tax", "1099-INT.pdf"),
			"/elsewhere/vet.pdf",
		}, nil
	}
	ta.run(t, "new", "note", "W-2 from Acme", "--body", "Wages for 2025. File: `~/Documents/Tax/2025 W-2.pdf`")
	ta.run(t, "new", "note", "Vet records", "--body", "Rabies shot, 2026. `/elsewhere/vet.pdf`")

	out := ta.run(t, "search", "tax*", "2025")
	contains(t, "search", out, "Unfiled files:", "1099-INT.pdf")
	for _, filed := range []string{"2025 W-2.pdf", "vet.pdf"} {
		if strings.Contains(out, filed) {
			t.Errorf("filed %s listed as unfiled:\n%s", filed, out)
		}
	}
	want := []string{docs, "/elsewhere", "tax 2025"}
	if len(calls) != 1 || strings.Join(calls[0], "|") != strings.Join(want, "|") {
		t.Errorf("mdfind calls = %q, want one %q", calls, want)
	}

	// --any asks once per word.
	calls = nil
	ta.run(t, "search", "tax", "acme", "--any")
	if len(calls) != 2 {
		t.Errorf("--any mdfind calls = %d, want 2", len(calls))
	}

	// Items still print when Spotlight fails.
	ta.mdfind = func([]string, string) ([]string, error) { return nil, errors.New("boom") }
	contains(t, "search with failing mdfind", ta.run(t, "search", "acme"), "W-2 from Acme")
}

func TestSearchSkipsSpotlightWhenOff(t *testing.T) {
	ta := newTestApp(t)
	ta.mdfind = func([]string, string) ([]string, error) {
		t.Error("mdfind called with no file_search_dirs")
		return nil, nil
	}
	ta.run(t, "capture", "Call the dentist")
	contains(t, "search", ta.run(t, "search", "dentist"), "Call the dentist")

	os.MkdirAll(filepath.Join(ta.cfg, "docket"), 0o700)
	os.WriteFile(filepath.Join(ta.cfg, "docket", "config.toml"), []byte(`file_search_dirs = ["/x"]`), 0o600)
	ta.App.cfg = nil // config is read once per App
	ta.mdfind = func([]string, string) ([]string, error) { return nil, errNoMdfind }
	if out := ta.run(t, "search", "nothing"); out != "No matches\n" {
		t.Errorf("out = %q", out)
	}
}

func TestReviewFlagsMissingFiles(t *testing.T) {
	ta := newTestApp(t)
	home, _ := ta.home()
	os.MkdirAll(filepath.Join(home, "Tax"), 0o700)
	os.WriteFile(filepath.Join(home, "Tax", "2025 W-2.pdf"), []byte("%PDF"), 0o600)
	gone := filepath.Join(home, "gone.pdf")
	ta.run(t, "new", "note", "Tax files", "--body",
		"W-2: `~/Tax/2025 W-2.pdf`. Old scan: "+gone+". Moved: `~/Tax/1099 INT.pdf`")
	ta.run(t, "new", "note", "Closed note", "--body", "`/nowhere/x.pdf`")
	ta.run(t, "cancel", strings.TrimSpace(idRE.FindStringSubmatch(ta.run(t, "search", "closed"))[1]))

	out := ta.run(t, "review")
	contains(t, "review", out, "10. Missing files", "missing `"+gone+"`", "missing `~/Tax/1099 INT.pdf`")
	for _, ok := range []string{"2025 W-2.pdf", "/nowhere/x.pdf"} {
		if strings.Contains(out, ok) {
			t.Errorf("%s flagged:\n%s", ok, out)
		}
	}
}
