package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// appVersion is the version run gives docket; see runVersion.
var appVersion = "dev"

func run(t *testing.T, wd string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	a := NewApp(&out)
	a.version = appVersion
	a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
	a.getwd = func() (string, error) { return wd, nil }
	a.terminal = func() bool { return true }
	a.claude = func(string, []string) error { t.Fatal("a test tried to launch claude"); return nil }
	err := a.run(args)
	return out.String(), err
}

func isolateGit(t *testing.T) {
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
}

func TestExactlyFourteenCommands(t *testing.T) {
	var names []string
	for _, c := range NewApp(nil).newRootCommand().Commands() {
		names = append(names, c.Name())
	}
	sort.Strings(names)
	if got := strings.Join(names, " "); got != "cancel chief commit defer delegate done init review scout today triage upcoming upgrade waiting" {
		t.Errorf("commands: %s", got)
	}
}

func TestCommandsFindTheSpace(t *testing.T) {
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := run(t, tmp, "init", "sp"); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(tmp, "sp")
	sub := filepath.Join(root, "Home")
	os.MkdirAll(sub, 0o755)
	os.WriteFile(filepath.Join(sub, "Water plants.md"), []byte("---\nkind: action\n---\n"), 0o644)

	out, err := run(t, sub, "commit", "add plants", "--actor", "claude")
	if err != nil || !strings.Contains(out, "Committed") {
		t.Fatalf("commit from a subfolder: %v\n%s", err, out)
	}
	out, err = run(t, tmp, "-C", "sp", "today")
	if err != nil || !strings.Contains(out, "Water plants") {
		t.Fatalf("today with -C: %v\n%s", err, out)
	}
	if _, err := run(t, tmp, "today"); err == nil {
		t.Error("today outside a space succeeded")
	}
	out, err = run(t, sub, "done", "Water plants.md", "--actor", "agent")
	if err != nil || !strings.Contains(out, "Home/_archive/Water plants.md") {
		t.Fatalf("done by relative path: %v\n%s", err, out)
	}
}

func TestStateCommandsRefuseOtherPendingChanges(t *testing.T) {
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := run(t, tmp, "init", "sp"); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(tmp, "sp")
	write := func(rel, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
		os.WriteFile(filepath.Join(root, rel), []byte(s), 0o644)
	}
	write("Home/Water plants.md", "---\nkind: action\n---\n")
	write("Home/Trip/project.md", "---\nkind: project\n---\n")
	if _, err := run(t, root, "commit", "set up"); err != nil {
		t.Fatal(err)
	}

	// A pending note elsewhere: done refuses and changes nothing.
	write("Home/account balance.md", "notes\n")
	head := gitOut(t, root, "rev-parse", "HEAD")
	if _, err := run(t, root, "done", "Home/Water plants.md"); err == nil || !strings.Contains(err.Error(), "Home/account balance.md") {
		t.Errorf("done with another pending change: %v", err)
	}
	if _, err := run(t, root, "defer", "Home/Water plants.md", "+1w"); err == nil {
		t.Error("defer with another pending change succeeded")
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head {
		t.Error("a refused command committed")
	}
	if _, err := run(t, root, "commit", "record the account balance"); err != nil {
		t.Fatal(err)
	}

	// Pending edits to the item itself, or inside a project's folder, are its own.
	write("Home/Water plants.md", "---\nkind: action\n---\nUsed the new fertilizer.\n")
	if _, err := run(t, root, "done", "Home/Water plants.md"); err != nil {
		t.Errorf("done with its own edit pending: %v", err)
	}
	write("Home/Trip/notes.md", "booked\n")
	if _, err := run(t, root, "done", "Home/Trip/project.md"); err != nil {
		t.Errorf("done on a project with a note in its folder pending: %v", err)
	}
	if st := gitOut(t, root, "status", "--porcelain"); st != "" {
		t.Errorf("left pending: %q", st)
	}
}

func TestUpcomingLooksThirtyDaysAhead(t *testing.T) {
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := run(t, tmp, "init", "sp"); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(tmp, "sp")
	write := func(title, start string) {
		os.WriteFile(filepath.Join(root, title+".md"), []byte("---\nkind: action\nstart: "+start+"\n---\n"), 0o644)
	}
	upcoming := func(args ...string) string {
		t.Helper()
		out, err := run(t, root, append([]string{"upcoming"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Today is 2026-12-13, so day 31 is 2027-01-13.
	write("Day 31", "2027-01-13")
	write("Next year", "2027-12-01")
	out := upcoming()
	if !strings.Contains(out, "Nothing in the next 30 days") || !strings.Contains(out, "Later than 30 days: 2, the first on 2027-01-13 Wed") {
		t.Errorf("only later dates:\n%s", out)
	}
	write("Day 30", "2027-01-12")
	out = upcoming()
	if !strings.Contains(out, "Day 30") || strings.Contains(out, "] Day 31") || strings.Contains(out, "Nothing in") {
		t.Errorf("upcoming:\n%s", out)
	}
	out = upcoming("--all")
	if !strings.Contains(out, "Day 31") || !strings.Contains(out, "Next year") || strings.Contains(out, "Later than") {
		t.Errorf("upcoming --all:\n%s", out)
	}
}
