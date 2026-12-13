package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestSpace(t *testing.T, name string) string {
	t.Helper()
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := run(t, tmp, "init", name); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(tmp, name)
}

func writeFile(t *testing.T, root, rel, text string) {
	t.Helper()
	p := filepath.Join(root, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func gitOut(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

const brief = "---\nkind: action\nid: x8w5\n---\nGoal: compare three plumbers.\nDone: a recommendation.\n"

func TestHandoffWritesTheRulesCommitsAndPrints(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, "Home/Research plumbers.md", brief)
	if _, err := run(t, root, "commit", "brief"); err != nil {
		t.Fatal(err)
	}

	out, err := run(t, root, "handoff", "x8w5", "--actor", "claude")
	if err != nil {
		t.Fatalf("handoff: %v\n%s", err, out)
	}
	abs := filepath.Join(root, "Home/Research plumbers.md")
	want := "Session: docket-x8w5\nPrompt: Your brief is docket item [x8w5] at " + abs +
		". Follow the handoff rules at its end; report to docket-main.\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("output:\n%s\nwant suffix:\n%s", out, want)
	}
	text := readFile(t, root, "Home/Research plumbers.md")
	for _, s := range []string{"waiting_on: docket-x8w5", "waiting_since: 2026-12-13", "Goal: compare three plumbers.",
		"## Handoff rules", "`docket-main`", "`Report ready in [x8w5]`", "Never commit, merge or push"} {
		if !strings.Contains(text, s) {
			t.Errorf("file lacks %q:\n%s", s, text)
		}
	}
	if got := gitOut(t, root, "log", "-1", "--format=%s|%(trailers:key=Actor,valueonly)"); got != "handoff: Research plumbers to docket-x8w5|claude" {
		t.Errorf("commit: %q", got)
	}
	if out, _ := run(t, root, "waiting"); !strings.Contains(out, "Research plumbers") {
		t.Errorf("waiting lacks the handoff:\n%s", out)
	}

	// A rerun prints the same name and prompt and changes nothing.
	head := gitOut(t, root, "rev-parse", "HEAD")
	again, err := run(t, root, "handoff", "Home/Research plumbers.md")
	if err != nil || !strings.HasSuffix(again, want) {
		t.Fatalf("rerun: %v\n%s", err, again)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || strings.Count(readFile(t, root, "Home/Research plumbers.md"), "## Handoff rules") != 1 {
		t.Error("rerun changed the space")
	}
}

func TestHandoffAssignsAMissingID(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "Ask about the roof.md", "---\nkind: action\n---\nFind out who fixed the roof in 2019.\n")
	out, err := run(t, root, "handoff", "Ask about the roof.md")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "Session: sp-") || gitOut(t, root, "status", "--porcelain") != "" {
		t.Errorf("output:\n%s", out)
	}
}

func TestHandoffRefuses(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "Empty.md", "---\nkind: action\n---\n\n")
	writeFile(t, root, "Later.md", "---\nkind: action\nstate: someday\n---\nA brief.\n")
	writeFile(t, root, "Dana.md", "---\nkind: action\nwaiting_on: Dana\n---\nA brief.\n")
	writeFile(t, root, "Roof/project.md", "---\nkind: project\n---\nA brief.\n")
	writeFile(t, root, "Old.md", "---\nkind: action\n---\nA brief.\n")
	if _, err := run(t, root, "commit", "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "done", "Old.md"); err != nil {
		t.Fatal(err)
	}
	for ref, msg := range map[string]string{
		"Empty.md":        "no brief",
		"Later.md":        "someday",
		"Dana.md":         "already waits on Dana",
		"Roof":            "only an action",
		"_archive/Old.md": "_archive/",
	} {
		head := gitOut(t, root, "rev-parse", "HEAD")
		_, err := run(t, root, "handoff", ref)
		if err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("handoff %s: %v, want %q", ref, err, msg)
		}
		if gitOut(t, root, "rev-parse", "HEAD") != head || gitOut(t, root, "status", "--porcelain") != "" {
			t.Errorf("handoff %s changed the space", ref)
		}
	}
}

func TestHandoffPromptAvoidsUnsafePaths(t *testing.T) {
	root := newTestSpace(t, "Josh's space")
	writeFile(t, root, "Plan.md", brief)
	out, err := run(t, root, "handoff", "x8w5")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := "Session: josh-s-space-x8w5\nPrompt: Your brief is docket item [x8w5] in this space: the file whose frontmatter has id: x8w5. Follow the handoff rules at its end; report to josh-s-space-main.\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("output:\n%s", out)
	}
}

func TestStartResumesOrCreatesTheMainThread(t *testing.T) {
	root := newTestSpace(t, "Docket")
	os.MkdirAll(filepath.Join(root, "Home"), 0o755)
	for _, exists := range []bool{false, true} {
		var out bytes.Buffer
		a := NewApp(&out)
		a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
		a.getwd = func() (string, error) { return filepath.Join(root, "Home"), nil }
		var gotDir, gotName string
		var gotArgs []string
		a.sessionExists = func(dir, name string) bool { gotName = name; return exists }
		a.claude = func(dir string, args []string) error { gotDir, gotArgs = dir, args; return nil }
		if err := a.run([]string{"start"}); err != nil {
			t.Fatal(err)
		}
		flag := map[bool]string{false: "--name", true: "--resume"}[exists]
		if gotDir != root || gotName != "docket-main" || len(gotArgs) != 3 || gotArgs[0] != flag || gotArgs[1] != "docket-main" {
			t.Errorf("exists=%v: claude in %s with %q (looked up %q)", exists, gotDir, gotArgs, gotName)
		}
		for _, s := range []string{"CLAUDE.md", "inbox/", "docket waiting", "## Report"} {
			if !strings.Contains(gotArgs[2], s) {
				t.Errorf("prompt lacks %q: %s", s, gotArgs[2])
			}
		}
	}
}

func TestClaudeSessionExistsReadsTranscripts(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	proj := filepath.Join(cfg, "projects", nonPathChar.ReplaceAllString(dir, "-"))
	os.MkdirAll(proj, 0o755)
	os.WriteFile(filepath.Join(proj, "a.jsonl"), []byte(`{"type":"user","message":"docket-main"}`+"\n"+
		`{"type":"custom-title","customTitle":"docket-main","sessionId":"a"}`+"\n"), 0o644)
	if !claudeSessionExists(dir, "docket-main") {
		t.Error("missed a named session")
	}
	if claudeSessionExists(dir, "docket-x8w5") || claudeSessionExists(t.TempDir(), "docket-main") {
		t.Error("found a session that does not exist")
	}
}

func TestInitForceUpdatesTheScaffold(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "CLAUDE.md", "old manual\n")
	writeFile(t, root, ".gitignore", "*.pdf\nmy-secret-dir/\n")
	cfg := strings.Replace(readFile(t, root, ".docket/config.toml"), "waiting_days         = 7", "waiting_days         = 10", 1)
	if !strings.Contains(cfg, "= 10") {
		t.Fatal("config edit missed")
	}
	writeFile(t, root, ".docket/config.toml", cfg)
	os.Remove(filepath.Join(root, "inbox/.gitkeep"))
	if _, err := run(t, root, "commit", "my changes"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "Pending.md", "---\nkind: action\n---\n")

	// Without --force, nothing changes.
	head := gitOut(t, root, "rev-parse", "HEAD")
	if _, err := run(t, root, "init", "."); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("init without --force: %v", err)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "CLAUDE.md") != "old manual\n" {
		t.Error("init without --force changed the space")
	}

	out, err := run(t, root, "init", ".", "--force", "--actor", "claude")
	if err != nil || !strings.Contains(out, "Committed") {
		t.Fatalf("init --force: %v\n%s", err, out)
	}
	if !strings.Contains(readFile(t, root, "CLAUDE.md"), "docket handoff") {
		t.Error("CLAUDE.md not rewritten")
	}
	gi := readFile(t, root, ".gitignore")
	if !strings.HasPrefix(gi, "*.pdf\nmy-secret-dir/\n") || !strings.Contains(gi, "*.heic") || strings.Count(gi, "*.pdf\n") != 1 {
		t.Errorf(".gitignore:\n%s", gi)
	}
	if readFile(t, root, ".docket/config.toml") != cfg {
		t.Error("config.toml was reset")
	}
	if _, err := os.Stat(filepath.Join(root, "inbox/.gitkeep")); err != nil {
		t.Error("inbox/.gitkeep not restored")
	}
	if got := gitOut(t, root, "log", "-1", "--format=%s|%(trailers:key=Actor,valueonly)"); got != "Update space scaffold to the current template|claude" {
		t.Errorf("commit: %q", got)
	}
	if st := gitOut(t, root, "status", "--porcelain"); st != "?? Pending.md" {
		t.Errorf("pending changes swept into the commit: %q", st)
	}
	if gitOut(t, root, "show", "HEAD~1:CLAUDE.md") != "old manual" {
		t.Error("old CLAUDE.md not in history")
	}

	// A second run has nothing to do.
	if out, err := run(t, root, "init", ".", "--force"); err != nil || !strings.Contains(out, "already current") {
		t.Errorf("second run: %v\n%s", err, out)
	}
}
