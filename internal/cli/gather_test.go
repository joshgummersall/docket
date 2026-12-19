package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The agenda skill's script reads the space from any folder and changes nothing.
func TestAgendaGather(t *testing.T) {
	root := newTestSpace(t, "Docket")
	// A stand-in docket: the script's own output is under test here.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docket"), []byte("#!/bin/sh\necho \"ran docket $1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gather := func() string {
		t.Helper()
		c := exec.Command("sh", filepath.Join(root, ".claude/skills/agenda/gather.sh"))
		c.Dir = t.TempDir()
		c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return string(out)
	}

	// A new space: the template's example source does not count.
	out := gather()
	for _, s := range []string{"ran docket today", "ran docket upcoming", "ran docket waiting", "# Scout has no sources", "no review yet; first commit: 2"} {
		if !strings.Contains(out, s) {
			t.Errorf("new space lacks %q:\n%s", s, out)
		}
	}

	writeFile(t, root, "Home/area.md", "---\nkind: area\n---\n")
	writeFile(t, root, "Home/Bob's deck/project.md", "---\nkind: project\n---\nstate: done is only text here\n")
	writeFile(t, root, "Home/Later/project.md", "---\nkind: project\nstate: someday\n---\n")
	writeFile(t, root, "Home/Over/project.md", "---\nkind: project\nstate: done\n---\n")
	writeFile(t, root, "_archive/Old/project.md", "---\nkind: project\n---\n")
	writeFile(t, root, "Home/Research decks.md", "---\nkind: action\nid: k3f9\nwaiting_on: docket-delegate-k3f9\n---\nlong brief\n\n## Report\n\nCedar wins.\n\nAccepted by the user: 2026-12-16\n")
	writeFile(t, root, "Home/Over/Next July.md", "---\nkind: action\nstart: 2027-07-01\n---\n")
	writeFile(t, root, "Home/Chose Monarch.md", "---\nkind: decision\n---\n")
	writeFile(t, root, "Home/Learn piano.md", "---\nkind: action\nstate: someday\n---\n")
	writeFile(t, root, "Inbox/a note.md", "call the plumber\n")
	writeFile(t, root, "Inbox/long.txt", strings.Repeat("line\n", 25))
	writeFile(t, root, "Inbox/scan.pdf", "BINARY")
	writeFile(t, root, ".docket/last-review", "2026-12-01\n")
	writeFile(t, root, ".docket/scout.md", "# Scout\n\nreview: 7d\n\n<!-- none -->\n\n### Gmail\nmail\n")
	writeFile(t, root, ".docket/scout/heartbeat.md", "next wake: soon\n")
	writeFile(t, root, ".docket/scout/findings/one.md", "found it\n")
	before := gitOut(t, root, "status", "--porcelain")
	out = gather()
	for _, s := range []string{
		"- Home/area.md (2 open actions)\n", "- Home/Bob's deck/project.md\n", "- Home/Later/project.md (someday)\n",
		"== Home/Research decks.md\nid: k3f9\n", "Cedar wins.", "Accepted by the user: 2026-12-16",
		"== Inbox/a note.md\ncall the plumber\n", "== Inbox/scan.pdf\n", "(5 more lines)\n", "found it", "next wake: soon",
		"review: 7d", "last review: 2026-12-01",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("output lacks %q:\n%s", s, out)
		}
	}
	for _, s := range []string{"Over", "Old", "BINARY", "long brief"} {
		if strings.Contains(out, s) {
			t.Errorf("output has %q:\n%s", s, out)
		}
	}
	if after := gitOut(t, root, "status", "--porcelain"); after != before {
		t.Errorf("gather changed the space: %q, was %q", after, before)
	}

	// review_days in config.toml wins over scout.md's review: line; 0 means off.
	for cfg, want := range map[string]string{"review_days = 21\n": "review: 21d", "review_days = 0\n": "review: off"} {
		writeFile(t, root, ".docket/config.toml", cfg)
		got := gather()
		if !strings.Contains(got, want) || strings.Contains(got, "review: 7d") {
			t.Errorf("with %q, want %q and not scout.md's:\n%s", cfg, want, got)
		}
	}
}

// A repeat agenda says so when nothing changed, and only a change that matters
// (not Scout's clock) makes it print everything again (ADR 0047).
func TestAgendaSaysWhenNothingChanged(t *testing.T) {
	root := newTestSpace(t, "sp")
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "docket"), []byte("#!/bin/sh\necho \"ran docket $1\"\n"), 0o755)
	gather := func(args ...string) string {
		t.Helper()
		c := exec.Command("sh", append([]string{filepath.Join(root, ".claude/skills/agenda/gather.sh")}, args...)...)
		c.Dir = t.TempDir()
		c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return string(out)
	}
	unchanged := func(out string) bool { return strings.HasPrefix(out, "unchanged: the agenda is the same") }
	writeFile(t, root, ".docket/scout.md", "# Scout\n\n### Gmail\nmail\n")
	heartbeat := func(wake, line string) {
		writeFile(t, root, ".docket/scout/heartbeat.md", "last pass: 2099-01-01T00:00:00+00:00 (asked by Chief)\nnext wake: "+wake+"\n- Mail: "+line+"\n")
	}
	heartbeat("2099-01-01T01:00:00+00:00", "checked 06:56, next 12:56, nothing new (3 empty)")
	before := gitOut(t, root, "status", "--porcelain")

	if out := gather("--if-changed"); unchanged(out) || !strings.Contains(out, "ran docket today") {
		t.Errorf("the first run must print everything:\n%s", out)
	}
	if out := gather(); !strings.Contains(out, "ran docket today") {
		t.Errorf("a plain run must always print everything:\n%s", out)
	}
	if out := gather("--if-changed"); !unchanged(out) || strings.Contains(out, "ran docket") {
		t.Errorf("same space, same output:\n%s", out)
	}
	// Scout's clock moved; the sources say the same.
	heartbeat("2099-01-01T02:30:00+00:00", "checked 07:26, next 13:26, nothing new (4 empty)")
	if out := gather("--if-changed"); !unchanged(out) {
		t.Errorf("only times changed in the heartbeat:\n%s", out)
	}
	// A source that now says something is a change.
	heartbeat("2099-01-01T02:30:00+00:00", "checked 07:26, next 13:26, error: login expired")
	if out := gather("--if-changed"); unchanged(out) || !strings.Contains(out, "login expired") {
		t.Errorf("a new heartbeat line:\n%s", out)
	}
	// Scout's next wake passes by more than 15 minutes: the agenda asks about it.
	heartbeat("2020-01-01T01:00:00+00:00", "checked 07:26, next 13:26, error: login expired")
	if out := gather("--if-changed"); unchanged(out) {
		t.Errorf("a late Scout is a change:\n%s", out)
	}
	if out := gather("--if-changed"); !unchanged(out) {
		t.Errorf("late, and the same as the last run:\n%s", out)
	}
	// A new file in the inbox is a change.
	writeFile(t, root, "Inbox/a note.md", "call the plumber\n")
	if out := gather("--if-changed"); unchanged(out) || !strings.Contains(out, "call the plumber") {
		t.Errorf("a new inbox file:\n%s", out)
	}
	// The only change is the file the test added; the cache file is ignored.
	if after := gitOut(t, root, "status", "--porcelain"); strings.Contains(after, ".docket/agenda") || !strings.HasPrefix(after, before) {
		t.Errorf("the agenda left changes in the space: %q, was %q", after, before)
	}
}

// The docket skill's context script reads Chief's session log, picks Chief's among the space's logs,
// and speaks only past context_nudge times the session's start (ADR 0049).
func TestContextScript(t *testing.T) {
	root := newTestSpace(t, "Docket")
	cfg := t.TempDir()
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	logs := filepath.Join(cfg, "projects", regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(real, "-"))
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	call := func(model string, in, read, write int) string {
		return fmt.Sprintf(`{"type":"assistant","isSidechain":false,"message":{"model":%q,"usage":{"input_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":9}}}`+"\n", model, in, write, read)
	}
	session := func(name, who string, mtime time.Time, calls ...string) {
		t.Helper()
		first := fmt.Sprintf(`{"type":"user","message":{"content":"You are %s, a session of this space."}}`+"\n", who)
		p := filepath.Join(logs, name)
		if err := os.WriteFile(p, []byte(first+strings.Join(calls, "")), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	ctxRun := func(args ...string) string {
		t.Helper()
		c := exec.Command("sh", append([]string{filepath.Join(root, ".claude/skills/docket/context.sh")}, args...)...)
		c.Dir = t.TempDir()
		c.Env = append(os.Environ(), "CLAUDE_CONFIG_DIR="+cfg)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return string(out)
	}
	now := time.Now()

	// A Chief that started at 40k, and a newer Scout that is large: only Chief's log counts. A
	// synthetic call and a call with no usage do not set the start.
	session("chief.jsonl", "docket-chief", now.Add(-time.Hour),
		call("<synthetic>", 0, 0, 0), call("m", 0, 0, 0), call("m", 2, 20000, 20000), call("m", 2, 30000, 10000))
	session("scout.jsonl", "docket-scout", now, call("m", 2, 500000, 0))
	if out := ctxRun(); out != "" {
		t.Errorf("a session at the start's size spoke: %q", out)
	}
	if out := ctxRun("-v"); !strings.Contains(out, "40k tokens, 1.0 times the 40k") {
		t.Errorf("-v: %q", out)
	}

	// Past 2.5 times: the nudge. Past 5 times: compaction is near.
	session("chief.jsonl", "docket-chief", now.Add(-time.Hour), call("m", 2, 20000, 20000), call("m", 2, 90000, 12000))
	if out := ctxRun(); !strings.Contains(out, "102k tokens, 2.5 times the 40k") || !strings.Contains(out, "why: this session has grown to 102k tokens") {
		t.Errorf("nudge: %q", out)
	}
	session("chief.jsonl", "docket-chief", now.Add(-time.Hour), call("m", 2, 20000, 20000), call("m", 2, 190000, 12000))
	if out := ctxRun(); !strings.Contains(out, "Compaction is near") {
		t.Errorf("second line: %q", out)
	}

	// The multiplier is the space's own setting.
	writeFile(t, root, ".docket/config.toml", "context_nudge = 6\n")
	if out := ctxRun(); out != "" {
		t.Errorf("context_nudge = 6 still spoke: %q", out)
	}
	writeFile(t, root, ".docket/config.toml", "context_nudge = 1\n")
	if _, err := run(t, root, "today"); err == nil {
		t.Error("context_nudge = 1 was accepted")
	}

	// No Chief log at all: silent, and -v says why.
	if err := os.Remove(filepath.Join(logs, "chief.jsonl")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".docket/config.toml", "")
	if out := ctxRun(); out != "" {
		t.Errorf("no Chief log: %q", out)
	}
	if out := ctxRun("-v"); !strings.Contains(out, "no Chief session log") {
		t.Errorf("-v without a log: %q", out)
	}
}
