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

func run(t *testing.T, wd string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	a := NewApp(&out)
	a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
	a.getwd = func() (string, error) { return wd, nil }
	a.claude = func(string, []string) error { t.Fatal("a test tried to launch claude"); return nil }
	a.sessionExists = func(string, string) bool { return false }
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

func TestExactlyElevenCommands(t *testing.T) {
	var names []string
	for _, c := range NewApp(nil).newRootCommand().Commands() {
		names = append(names, c.Name())
	}
	sort.Strings(names)
	if got := strings.Join(names, " "); got != "cancel commit defer done handoff init review start today upcoming waiting" {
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
	out, err = run(t, sub, "done", "Water plants.md", "--actor", "claude")
	if err != nil || !strings.Contains(out, "Home/_archive/Water plants.md") {
		t.Fatalf("done by relative path: %v\n%s", err, out)
	}
}
