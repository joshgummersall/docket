package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
