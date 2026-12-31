package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/joshgummersall/docket/internal/space"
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

func TestDelegateCommitsAndOpensWithTheSharedRules(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, "Home/Research plumbers.md", brief)
	if _, err := run(t, root, "commit", "brief"); err != nil {
		t.Fatal(err)
	}

	dir, got := open(t, root, "delegate", "x8w5", "--actor", "claude")
	abs := filepath.Join(root, "Home/Research plumbers.md")
	want := []string{"--name", "docket:docket:delegate:x8w5", "Your brief is docket item [x8w5] at " + abs +
		". Before you start, read the delegate rules in " + filepath.Join(root, ".docket/delegate.md") + " and follow them; Chief is docket:docket:chief."}
	if dir != root || !slices.Equal(got, want) {
		t.Errorf("claude in %s with %q, want %q", dir, got, want)
	}
	text := readFile(t, root, "Home/Research plumbers.md")
	for _, s := range []string{"waiting_on: docket:docket:delegate:x8w5", "waiting_since: 2026-12-13"} {
		if !strings.Contains(text, s) {
			t.Errorf("file lacks %q:\n%s", s, text)
		}
	}
	// The body is the brief as written: no rules (ADR 0056).
	if !strings.HasSuffix(text, "\n---\nGoal: compare three plumbers.\nDone: a recommendation.\n") {
		t.Errorf("delegate changed the brief:\n%s", text)
	}
	rules := readFile(t, root, ".docket/delegate.md")
	for _, s := range []string{"## Report", "do not message Chief", "`The user accepts the outcome of [<id>]`", "`Accepted by the user: <date>`", "Never commit, merge or push", "docket waiting", "stop without replying"} {
		if !strings.Contains(rules, s) {
			t.Errorf("rules lack %q:\n%s", s, rules)
		}
	}
	if got := gitOut(t, root, "log", "-1", "--format=%s|%(trailers:key=Actor,valueonly)"); got != "delegate: Research plumbers to docket:docket:delegate:x8w5|agent" {
		t.Errorf("commit: %q", got)
	}
	if _, err := run(t, root, "today", "--actor", "robot"); err == nil {
		t.Error("an unknown actor was accepted")
	}
	if out, _ := run(t, root, "waiting"); !strings.Contains(out, "Research plumbers") {
		t.Errorf("waiting lacks the delegate:\n%s", out)
	}

	// Opening it again, or resuming it, changes nothing: not the report the
	// delegate has written, nor other pending changes.
	head := gitOut(t, root, "rev-parse", "HEAD")
	text += "\n## Report\n\nAce is best.\n"
	writeFile(t, root, "Home/Research plumbers.md", text)
	writeFile(t, root, "Pending.md", "a note\n")
	for _, flag := range []string{"--name", "--resume"} {
		args := []string{"delegate", "Home/Research plumbers.md"}
		if flag == "--resume" {
			args = append(args, flag)
		}
		want[0] = flag
		if _, got := open(t, root, args...); !slices.Equal(got, want) {
			t.Errorf("rerun: claude with %q, want %q", got, want)
		}
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "Home/Research plumbers.md") != text {
		t.Error("rerun changed the space")
	}
}

// A session name goes into a hook's shell command, and a saved ID into
// claude's arguments, so neither may come unchecked from a file.
func TestSessionsRefuseUnsafeNamesAndIDs(t *testing.T) {
	root := newTestSpace(t, "sp")
	id := "x$(touch pwned)"
	writeFile(t, root, "Plan.md", "---\nkind: action\nid: "+id+"\nwaiting_on: docket:sp:delegate:"+id+"\n---\nA plan.\n")
	// run fails the test if claude is launched.
	for _, args := range [][]string{{"delegate", "Plan.md"}, {"delegate", "Plan.md", "--resume"}} {
		if _, err := run(t, root, args...); err == nil {
			t.Errorf("%v took the ID %q", args, id)
		}
	}
	for _, id := range []string{"--dangerously-skip-permissions", "a b", ""} {
		writeFile(t, root, ".docket/sessions/sp-chief.json", `{"session_id":"`+id+`"}`)
		if _, err := run(t, root, "chief", "--resume"); err == nil || !strings.Contains(err.Error(), "sp-chief.json") {
			t.Errorf("saved ID %q: %v", id, err)
		}
	}
}

func TestSessionsNeedATerminal(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, "Plan.md", brief)
	for _, args := range [][]string{{"chief"}, {"scout"}, {"delegate", "x8w5"}} {
		a := NewApp(&bytes.Buffer{})
		a.getwd = func() (string, error) { return root, nil }
		a.terminal = func() bool { return false }
		a.claude = func(string, []string) error { t.Errorf("%v opened claude", args); return nil }
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "needs a terminal") {
			t.Errorf("%v: %v", args, err)
		}
	}
	if readFile(t, root, "Plan.md") != brief {
		t.Error("delegate changed the brief")
	}
}

func TestDelegateAssignsAMissingID(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "Ask about the roof.md", "---\nkind: action\n---\nFind out who fixed the roof in 2019.\n")
	_, got := open(t, root, "delegate", "Ask about the roof.md")
	if id := strings.TrimPrefix(got[1], "docket:sp:delegate:"); len(id) != 4 || !strings.Contains(got[2], "["+id+"]") || gitOut(t, root, "status", "--porcelain") != "" {
		t.Errorf("claude with %q", got)
	}
}

func TestDelegateRefuses(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "Empty.md", "---\nkind: action\n---\n\n")
	writeFile(t, root, "Later.md", "---\nkind: action\nstate: someday\n---\nA brief.\n")
	writeFile(t, root, "Dana.md", "---\nkind: action\nwaiting_on: Dana\n---\nA brief.\n")
	writeFile(t, root, "Roof/project.md", "---\nkind: project\n---\nA brief.\n")
	writeFile(t, root, "Old.md", "---\nkind: action\n---\nA brief.\n")
	writeFile(t, root, "New.md", "---\nkind: action\n---\nA brief.\n")
	if _, err := run(t, root, "commit", "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "done", "Old.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "delegate", "New.md", "--resume"); err == nil || !strings.Contains(err.Error(), "without --resume") {
		t.Errorf("resume of an action not delegated: %v", err)
	}
	for ref, msg := range map[string]string{
		"Empty.md":        "no brief",
		"Later.md":        "someday",
		"Dana.md":         "already waits on Dana",
		"Roof":            "only an action",
		"_archive/Old.md": "_archive/",
	} {
		head := gitOut(t, root, "rev-parse", "HEAD")
		_, err := run(t, root, "delegate", ref)
		if err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("delegate %s: %v, want %q", ref, err, msg)
		}
		if gitOut(t, root, "rev-parse", "HEAD") != head || gitOut(t, root, "status", "--porcelain") != "" {
			t.Errorf("delegate %s changed the space", ref)
		}
	}
}

// open runs a command that opens a session, and returns the folder and the
// arguments it gives claude.
func open(t *testing.T, wd string, args ...string) (string, []string) {
	t.Helper()
	var out bytes.Buffer
	a := NewApp(&out)
	a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
	a.getwd = func() (string, error) { return wd, nil }
	var dir string
	var got []string
	a.terminal = func() bool { return true }
	a.claude = func(d string, args []string) error { dir, got = d, args; return nil }
	if err := a.run(args); err != nil {
		t.Fatal(err)
	}
	// TestResumeReturnsToTheLatestConversation covers --settings.
	if i := slices.Index(got, "--settings"); i >= 0 {
		got = slices.Delete(got, i, i+2)
	} else {
		t.Errorf("%v: no --settings: %q", args, got)
	}
	return dir, got
}

func TestResumeReturnsToTheLatestConversation(t *testing.T) {
	root := newTestSpace(t, "Josh's space")
	writeFile(t, root, "Plan.md", brief)
	for _, args := range [][]string{{"chief"}, {"scout"}, {"delegate", "x8w5"}} {
		var got []string
		a := NewApp(&bytes.Buffer{})
		a.getwd = func() (string, error) { return root, nil }
		a.terminal = func() bool { return true }
		a.claude = func(_ string, args []string) error { got = args; return nil }
		if err := a.run(args); err != nil {
			t.Fatal(err)
		}
		var settings struct {
			Hooks struct {
				SessionStart []struct {
					Matcher string
					Hooks   []struct{ Command string }
				}
			}
		}
		if err := json.Unmarshal([]byte(got[slices.Index(got, "--settings")+1]), &settings); err != nil {
			t.Fatal(err)
		}
		name := got[slices.Index(got, "--name")+1]
		// Claude Code runs the hook at the start and again after /clear.
		for _, id := range []string{"first-conversation", "after-clear"} {
			hook := exec.Command("sh", "-c", settings.Hooks.SessionStart[0].Hooks[0].Command)
			hook.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+root)
			hook.Stdin = strings.NewReader(`{"session_id":"` + id + `","source":"clear"}`)
			if out, err := hook.CombinedOutput(); err != nil || len(out) != 0 {
				t.Fatalf("hook: %v, printed %q", err, out)
			}
		}
		// After /clear a second hook gives the session its first prompt again (ADR 0050).
		if h := settings.Hooks.SessionStart; len(h) != 2 || h[1].Matcher != "clear" {
			t.Fatalf("%v: hooks %+v", args, h)
		}
		seed := exec.Command("sh", "-c", settings.Hooks.SessionStart[1].Hooks[0].Command)
		seed.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+root)
		out, err := seed.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "cleared this session") || !strings.Contains(string(out), "You are "+name) && args[0] != "delegate" {
			t.Errorf("%v: the clear hook printed %q, %v", args, out, err)
		}
		_, got = open(t, root, append(args, "--resume")...)
		if s := strings.Join(got[:len(got)-1], " "); !strings.HasSuffix(s, "--resume after-clear --name "+name) {
			t.Errorf("%v --resume: claude %q", args, got)
		}
	}
	if st := gitOut(t, root, "status", "--porcelain"); st != "" {
		t.Errorf("git sees the session files:\n%s", st)
	}
}

func TestChiefOpensChief(t *testing.T) {
	root := newTestSpace(t, "Docket")
	os.MkdirAll(filepath.Join(root, "Home"), 0o755)
	for flag, args := range map[string][]string{"--name": {"chief"}, "--resume": {"chief", "--resume"}} {
		dir, got := open(t, filepath.Join(root, "Home"), args...)
		if dir != root || len(got) != 3 || got[0] != flag || got[1] != "docket:docket:chief" {
			t.Errorf("%v: claude in %s with %q", args, dir, got)
		}
		for _, s := range []string{"docket:docket:chief", "AGENTS.md", ".docket/space.md", "agenda skill", "Do not open Scout unless I say yes"} {
			if !strings.Contains(got[2], s) {
				t.Errorf("prompt lacks %q: %s", s, got[2])
			}
		}
		// A resumed Chief resumes Scout too.
		if want := "docket scout --resume`"; strings.Contains(got[2], want) != (flag == "--resume") {
			t.Errorf("%v: Scout launch in prompt: %s", args, got[2])
		}
	}
}

func TestScoutOpensScout(t *testing.T) {
	root := newTestSpace(t, "Docket")
	for flag, args := range map[string][]string{"--name": {"scout"}, "--resume": {"scout", "--resume"}} {
		dir, got := open(t, root, args...)
		if dir != root || len(got) != 7 || got[0] != "--tools" || strings.Join(got[2:6], " ") != "--model sonnet "+flag+" docket:docket:scout" {
			t.Fatalf("%v: claude in %s with %q", args, dir, got)
		}
		for _, s := range []string{"docket:docket:scout", "docket:docket:chief", ".docket/scout.md", "Read only", ".docket/scout/findings/", "only urgent"} {
			if !strings.Contains(got[6], s) {
				t.Errorf("scout prompt lacks %q: %s", s, got[6])
			}
		}
	}
}

func TestScoutSettingsComeFromConfig(t *testing.T) {
	root := newTestSpace(t, "Docket")
	for cfg, want := range map[string]string{
		// a config from before the settings
		"": "--tools " + space.DefaultConfig().ScoutTools + " --model sonnet --name docket:docket:scout",
		"scout_tools = \"Bash,Read\"\nscout_autocompact = 150000\nscout_model = \"opus\"": "--tools Bash,Read --autocompact 150000 --model opus --name docket:docket:scout",
		"scout_tools = \"\"\nscout_autocompact = 0\nscout_model = \"\"":                   "--name docket:docket:scout",
	} {
		writeFile(t, root, ".docket/config.toml", "name = \"docket\"\n"+cfg+"\n")
		if _, got := open(t, root, "scout"); strings.Join(got[:len(got)-1], " ") != want {
			t.Errorf("%q: claude %q, want %s", cfg, got, want)
		}
		// Chief keeps the user's model.
		if _, got := open(t, root, "chief"); len(got) != 3 {
			t.Errorf("%q: Chief: claude %q", cfg, got)
		}
	}
	for key, value := range map[string]string{"scout_model": `"--oops"`, "scout_tools": `"--oops"`, "scout_autocompact": "5000"} {
		writeFile(t, root, ".docket/config.toml", key+" = "+value+"\n")
		if _, err := run(t, root, "scout"); err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s = %s: %v", key, value, err)
		}
	}
}

func TestSessionModel(t *testing.T) {
	root := newTestSpace(t, "Docket")
	if !strings.Contains(readFile(t, root, ".docket/config.toml"), "delegate_model") {
		t.Error("init's config.toml lacks delegate_model")
	}
	writeFile(t, root, "Plan.md", brief)
	model := func(args ...string) string {
		t.Helper()
		_, got := open(t, root, args...)
		if i := slices.Index(got, "--model"); i >= 0 {
			return got[i+1]
		}
		return ""
	}
	// A config from before the setting: the user's default model.
	writeFile(t, root, ".docket/config.toml", "name = \"docket\"\n\n")
	if _, err := run(t, root, "commit", "brief"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		config string
		args   []string
		want   string
	}{
		{"", []string{"delegate", "x8w5"}, ""},
		{"delegate_model = \"sonnet\"", []string{"delegate", "x8w5"}, "sonnet"},
		{"delegate_model = \"sonnet\"", []string{"delegate", "x8w5", "--model", "opus"}, "opus"},
		// --resume keeps the session's model, not the setting's.
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5", "--resume"}, "opus"},
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5", "--resume", "--model", "sonnet"}, "sonnet"},
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5", "--resume"}, "sonnet"},
		// "" on the command line means the user's default model.
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5", "--model", ""}, ""},
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5", "--resume"}, ""},
		// A new session takes the setting again.
		{"delegate_model = \"haiku\"", []string{"delegate", "x8w5"}, "haiku"},
	} {
		writeFile(t, root, ".docket/config.toml", "name = \"docket\"\n"+step.config+"\n")
		if got := model(step.args...); got != step.want {
			t.Errorf("%s, %v: --model %q, want %q", step.config, step.args, got, step.want)
		}
	}
	// A session docket has no record of resumes on the setting.
	os.Remove(filepath.Join(root, ".docket/sessions/docket-delegate-x8w5.model"))
	if got := model("delegate", "x8w5", "--resume"); got != "haiku" {
		t.Errorf("resume without a record: --model %q", got)
	}
	// Chief keeps the user's model.
	if _, got := open(t, root, "chief"); slices.Contains(got, "--model") {
		t.Errorf("Chief: claude %q", got)
	}

	// Scout works the same way, on scout_model.
	for _, step := range []struct {
		config string
		args   []string
		want   string
	}{
		{"", []string{"scout"}, "sonnet"},
		{"scout_model = \"haiku\"", []string{"scout", "--model", "opus"}, "opus"},
		{"scout_model = \"haiku\"", []string{"scout", "--resume"}, "opus"},
		{"scout_model = \"haiku\"", []string{"scout"}, "haiku"},
		{"scout_model = \"\"", []string{"scout", "--resume"}, "haiku"},
	} {
		writeFile(t, root, ".docket/config.toml", "name = \"docket\"\n"+step.config+"\n")
		if got := model(step.args...); got != step.want {
			t.Errorf("%s, %v: --model %q, want %q", step.config, step.args, got, step.want)
		}
	}
	if _, err := run(t, root, "scout", "--model=--oops"); err == nil || !strings.Contains(err.Error(), "--model") {
		t.Errorf("scout --model=--oops: %v", err)
	}

	writeFile(t, root, ".docket/config.toml", "delegate_model = \"--oops\"\n")
	if _, err := run(t, root, "delegate", "x8w5"); err == nil || !strings.Contains(err.Error(), "delegate_model") {
		t.Errorf("delegate_model = --oops: %v", err)
	}
	writeFile(t, root, ".docket/config.toml", "name = \"docket\"\n")
	if _, err := run(t, root, "delegate", "x8w5", "--model=--oops"); err == nil || !strings.Contains(err.Error(), "--model") {
		t.Errorf("--model=--oops: %v", err)
	}
	writeFile(t, root, ".docket/sessions/docket-delegate-x8w5.model", "--oops\n")
	if _, err := run(t, root, "delegate", "x8w5", "--resume"); err == nil || !strings.Contains(err.Error(), ".model") {
		t.Errorf("a saved --oops: %v", err)
	}
}

// init's config.toml holds only overrides: its name (ADR 0043).
func TestInitConfigSetsOnlyTheName(t *testing.T) {
	root := newTestSpace(t, "Docket")
	cfg := readFile(t, root, ".docket/config.toml")
	var set map[string]any
	if err := toml.Unmarshal([]byte(cfg), &set); err != nil || len(set) != 1 || set["name"] != "docket" {
		t.Errorf("init's config.toml sets %v (%v):\n%s", set, err, cfg)
	}
	for _, key := range []string{"deadline_window_days", "stale_project_days", "waiting_days", "chronic_defer_count", "scout_model", "delegate_model", "scout_autocompact", "scout_tools", "context_nudge", "cards_port"} {
		if !strings.Contains(cfg, "# "+key) {
			t.Errorf("config.toml does not show %s:\n%s", key, cfg)
		}
	}
}

func TestTheNameComesFromConfig(t *testing.T) {
	root := newTestSpace(t, "My Docket")
	cfg := readFile(t, root, ".docket/config.toml")
	if !strings.HasPrefix(cfg, `name = "my-docket"`) {
		t.Fatalf("init wrote:\n%s", cfg)
	}

	// A renamed folder keeps its name.
	moved := filepath.Join(filepath.Dir(root), "Elsewhere")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	if _, got := open(t, moved, "chief", "--resume"); got[1] != "docket:my-docket:chief" {
		t.Errorf("after a rename: %q", got)
	}

	// The user's name wins, in chief and in delegate.
	writeFile(t, moved, ".docket/config.toml", strings.Replace(cfg, `"my-docket"`, `"home"`, 1))
	if _, got := open(t, moved, "chief"); got[1] != "docket:home:chief" {
		t.Errorf("edited name: %q", got)
	}
	if _, err := run(t, moved, "commit", "rename the space"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, moved, "Plan.md", brief)
	if _, got := open(t, moved, "delegate", "x8w5"); got[1] != "docket:home:delegate:x8w5" || !strings.Contains(got[2], "Chief is docket:home:chief.") {
		t.Errorf("delegate: %q", got)
	}

	// No name: the folder's. A bad name: refused.
	writeFile(t, moved, ".docket/config.toml", "waiting_days = 7\n")
	if _, got := open(t, moved, "chief"); got[1] != "docket:elsewhere:chief" {
		t.Errorf("no name: %q", got)
	}
	writeFile(t, moved, ".docket/config.toml", "name = \"a b\"\n")
	if _, err := run(t, moved, "chief"); err == nil {
		t.Error("chief took a name with a space")
	}
}

func TestUpgradeUpdatesTheScaffold(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "CLAUDE.md", "# This docket space\n\nold rules\n")
	writeFile(t, root, ".gitignore", "*.pdf\nmy-secret-dir/\n")
	cfg := strings.Replace(readFile(t, root, ".docket/config.toml"), "waiting_days         = 7", "waiting_days         = 10", 1)
	cfg = strings.Replace(cfg, `name = "sp"`, `name = "mine"`, 1)
	if !strings.Contains(cfg, `name = "mine"`) {
		t.Fatal("name edit missed")
	}
	if !strings.Contains(cfg, "= 10") {
		t.Fatal("config edit missed")
	}
	writeFile(t, root, ".docket/config.toml", cfg)
	os.Remove(filepath.Join(root, "Inbox/.gitkeep"))
	writeFile(t, root, ".claude/skills/clarify/SKILL.md", "old skill\n")
	if _, err := run(t, root, "commit", "my edits"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".claude/skills/docket-dropped/SKILL.md", "a skill docket no longer ships\n")
	writeFile(t, root, ".claude/skills/weekly-review/SKILL.md", "its name before ADR 0026\n")
	writeFile(t, root, ".claude/skills/today/SKILL.md", "folded into agenda by ADR 0026\n")
	gitOut(t, root, "add", "-A")
	gitOut(t, root, "commit", "-q", "-m", "Upgrade space to docket 0.10.0")
	writeFile(t, root, ".docket/space.md", "use my-split for delegates\n")
	if _, err := run(t, root, "commit", "local rule"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "Pending.md", "---\nkind: action\n---\n")
	writeFile(t, root, ".claude/skills/mine/SKILL.md", "the user's own skill\n")
	writeFile(t, root, ".docket/space.md", "use my-split for delegates\npending rule\n")
	writeFile(t, root, ".claude/settings.json", "{\n  \"model\": \"opus\"\n}\n")

	// init changes nothing on a space.
	head := gitOut(t, root, "rev-parse", "HEAD")
	if _, err := run(t, root, "init", "."); err == nil || !strings.Contains(err.Error(), "docket upgrade") {
		t.Errorf("init on a space: %v", err)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "CLAUDE.md") != "# This docket space\n\nold rules\n" {
		t.Error("init on a space changed the space")
	}

	out, err := run(t, root, "upgrade", "--actor", "claude")
	if err != nil || !strings.Contains(out, "Committed") {
		t.Fatalf("upgrade: %v\n%s", err, out)
	}
	if !strings.Contains(readFile(t, root, "AGENTS.md"), "`docket` skill") {
		t.Error("AGENTS.md not rewritten")
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Error("CLAUDE.md not removed")
	}
	gi := readFile(t, root, ".gitignore")
	if !strings.HasPrefix(gi, "*.pdf\nmy-secret-dir/\n") || !strings.Contains(gi, "*.heic") || strings.Count(gi, "*.pdf\n") != 1 {
		t.Errorf(".gitignore:\n%s", gi)
	}
	if readFile(t, root, ".docket/config.toml") != cfg {
		t.Error("config.toml was changed")
	}
	if _, err := os.Stat(filepath.Join(root, "Inbox/.gitkeep")); err != nil {
		t.Error("Inbox/.gitkeep not restored")
	}
	if got := gitOut(t, root, "log", "-1", "--format=%s|%(trailers:key=Actor,valueonly)"); got != "Upgrade space to docket dev|agent" {
		t.Errorf("commit: %q", got)
	}
	if !strings.Contains(readFile(t, root, ".claude/skills/clarify/SKILL.md"), "name: clarify") {
		t.Error("clarify skill not refreshed")
	}
	if _, err := os.Stat(filepath.Join(root, ".claude/skills/docket-dropped")); !os.IsNotExist(err) {
		t.Error("a docket skill dropped from the template stayed")
	}
	if _, err := os.Stat(filepath.Join(root, ".claude/skills/docket-clarify")); !os.IsNotExist(err) {
		t.Error("the old docket-clarify folder stayed beside clarify")
	}
	if got := gitOut(t, root, "ls-files", ".claude/skills/weekly-review", ".claude/skills/today"); got != "" {
		t.Errorf("retired skills stayed: %q", got)
	}
	if got := gitOut(t, root, "ls-files", ".claude/skills/docket-clarify"); got != "" {
		t.Errorf("the old docket-clarify folder's removal was not committed: %q", got)
	}
	if readFile(t, root, ".claude/skills/mine/SKILL.md") != "the user's own skill\n" {
		t.Error("the user's own skill changed")
	}
	if got := gitOut(t, root, "show", "HEAD:.claude/settings.json"); got != "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false,\n  \"model\": \"opus\"\n}" {
		t.Errorf("settings.json not merged and committed: %q", got)
	}
	if readFile(t, root, ".docket/space.md") != "use my-split for delegates\npending rule\n" {
		t.Error("space.md changed")
	}
	if st := gitOut(t, root, "status", "--porcelain"); st != "M .docket/space.md\n?? .claude/skills/mine/\n?? Pending.md" {
		t.Errorf("pending changes swept into the commit: %q", st)
	}
	if gitOut(t, root, "show", "HEAD~1:CLAUDE.md") != "# This docket space\n\nold rules" {
		t.Error("old CLAUDE.md not in history")
	}

	// A second run has nothing to do.
	if out, err := run(t, root, "upgrade"); err != nil || !strings.Contains(out, "already current") {
		t.Errorf("second run: %v\n%s", err, out)
	}
}

// A skill of the user's whose name docket now ships, or once shipped, is not
// docket's to replace or remove (ADR 0052).
func TestUpgradeKeepsTheUsersSkills(t *testing.T) {
	root := newTestSpace(t, "sp")
	// As in a space made before docket shipped triage: no scaffold commit has it.
	gitOut(t, root, "rm", "-rq", ".claude/skills/triage")
	gitOut(t, root, "commit", "-q", "--amend", "-m", "Create docket space")
	writeFile(t, root, ".claude/skills/triage/SKILL.md", "my triage\n")
	writeFile(t, root, ".claude/skills/triage/template.md", "my template\n")
	writeFile(t, root, ".claude/skills/today/SKILL.md", "my today\n")
	writeFile(t, root, "AGENTS.md", "old manual\n")
	check := func(when string) {
		t.Helper()
		head := gitOut(t, root, "rev-parse", "HEAD")
		_, err := run(t, root, "upgrade")
		if err == nil || !strings.Contains(err.Error(), ".claude/skills/triage.") || strings.Contains(err.Error(), "today") {
			t.Errorf("%s: %v", when, err)
		}
		if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "AGENTS.md") != "old manual\n" ||
			readFile(t, root, ".claude/skills/triage/SKILL.md") != "my triage\n" || readFile(t, root, ".claude/skills/triage/template.md") != "my template\n" {
			t.Errorf("%s: the refused upgrade changed the space", when)
		}
	}
	check("not committed")
	if _, err := run(t, root, "commit", "my skills"); err != nil {
		t.Fatal(err)
	}
	check("committed")

	// Renamed, it stays, and docket's own goes in and can be refreshed later.
	gitOut(t, root, "mv", ".claude/skills/triage", ".claude/skills/my-triage")
	gitOut(t, root, "commit", "-q", "-m", "rename my triage")
	if out, err := run(t, root, "upgrade"); err != nil {
		t.Fatalf("after the rename: %v\n%s", err, out)
	}
	if readFile(t, root, ".claude/skills/my-triage/template.md") != "my template\n" || readFile(t, root, ".claude/skills/today/SKILL.md") != "my today\n" {
		t.Error("the upgrade changed the user's skills")
	}
	writeFile(t, root, ".claude/skills/triage/SKILL.md", "an old version\n")
	if out, err := run(t, root, "upgrade"); err != nil || !strings.Contains(readFile(t, root, ".claude/skills/triage/SKILL.md"), "name: triage\n") {
		t.Errorf("docket's own skill was not refreshed: %v\n%s", err, out)
	}

	// With no scaffold commit in the history, the name decides, as before.
	gitOut(t, root, "checkout", "-q", "--orphan", "squashed")
	gitOut(t, root, "commit", "-q", "-m", "Squash")
	writeFile(t, root, ".claude/skills/triage/SKILL.md", "an old version\n")
	if out, err := run(t, root, "upgrade"); err != nil {
		t.Errorf("a squashed history: %v\n%s", err, out)
	}
}

// init in a folder that already has a skill of that name refuses too: its first
// commit would make the skill look like docket's.
func TestInitRefusesATakenSkillName(t *testing.T) {
	isolateGit(t)
	root := t.TempDir()
	writeFile(t, root, ".claude/skills/review/SKILL.md", "my review\n")
	if _, err := run(t, root, "init", "."); err == nil || !strings.Contains(err.Error(), ".claude/skills/review.") {
		t.Errorf("init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".docket")); !os.IsNotExist(err) {
		t.Error("the refused init left .docket/")
	}
	if readFile(t, root, ".claude/skills/review/SKILL.md") != "my review\n" {
		t.Error("init changed the skill")
	}
}

func TestUpgradeAddsAMissingName(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, ".docket/config.toml", "# mine\nwaiting_days = 10\n")
	if _, err := run(t, root, "commit", "old config"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, ".docket/config.toml"); !strings.HasPrefix(got, `name = "docket"`) || !strings.HasSuffix(got, "# mine\nwaiting_days = 10\n") {
		t.Errorf("config:\n%s", got)
	}
}

func TestUpgradeKeepsAndAddsScoutMD(t *testing.T) {
	root := newTestSpace(t, "sp")
	if got := gitOut(t, root, "check-ignore", ".docket/scout/heartbeat.md"); got != ".docket/scout/heartbeat.md" {
		t.Errorf("git does not ignore Scout's state: %q", got)
	}
	writeFile(t, root, ".docket/scout.md", "# Scout\n\n### Gmail\nmine\n")
	if _, err := run(t, root, "commit", "my sources"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, ".docket/scout.md"); got != "# Scout\n\n### Gmail\nmine\n" {
		t.Errorf("upgrade changed scout.md: %q", got)
	}
	os.Remove(filepath.Join(root, ".docket/scout.md"))
	if _, err := run(t, root, "commit", "drop sources"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gitOut(t, root, "show", "HEAD:.docket/scout.md"), "interval: 30m") {
		t.Error("upgrade did not write and commit scout.md")
	}
}

func TestTriageFilesAndUpgrade(t *testing.T) {
	root := newTestSpace(t, "sp")
	for _, f := range []string{".docket/triage/cards-2026-12-18.json", ".docket/review/cards-2026-12-19.json"} {
		if got := gitOut(t, root, "check-ignore", f); got == "" {
			t.Errorf("git does not ignore %s", f)
		}
	}
	writeFile(t, root, ".docket/triage/judgment.md", "# Triage judgment\n\n- 2026-12-18: keep tax items\n")
	if _, err := run(t, root, "commit", "my judgment"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", "*.pdf\n")
	if _, err := run(t, root, "commit", "old ignore"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, ".docket/triage/judgment.md"); !strings.Contains(got, "keep tax items") {
		t.Errorf("upgrade changed judgment.md: %q", got)
	}
	if !strings.Contains(readFile(t, root, ".gitignore"), ".docket/*/cards-*.json") {
		t.Error("upgrade did not add the cards line to .gitignore")
	}
	if !strings.Contains(readFile(t, root, ".claude/skills/triage/SKILL.md"), "name: triage\n") {
		t.Error("upgrade did not write the triage skill")
	}
}

// The review date moved into the review skill's folder (ADR 0046); upgrade
// moves the file with its history, and keeps judgment.md where it is.
func TestUpgradeMovesTheReviewDate(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, ".docket/last-review", "2026-12-01\n")
	if _, err := run(t, root, "commit", "review done", "--actor", "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, ".docket/review/last-review"); got != "2026-12-01\n" {
		t.Errorf("moved date: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, ".docket", "last-review")); err == nil {
		t.Error("the old file is still there")
	}
	if got := gitOut(t, root, "ls-files", ".docket/review/last-review"); got == "" {
		t.Error("git does not track the moved file")
	}
	if got := gitOut(t, root, "status", "--porcelain"); got != "" {
		t.Errorf("upgrade left changes: %q", got)
	}
}

func TestUpgradeAddsAMissingSpaceMD(t *testing.T) {
	root := newTestSpace(t, "sp")
	os.Remove(filepath.Join(root, ".docket/space.md"))
	if _, err := run(t, root, "commit", "drop space rules"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gitOut(t, root, "show", "HEAD:.docket/space.md"), "# Space rules") {
		t.Error("upgrade did not write and commit space.md")
	}
}

func TestInitWithNoDirUsesTheEnclosingSpace(t *testing.T) {
	root := newTestSpace(t, "sp")
	os.MkdirAll(filepath.Join(root, "Home"), 0o755)
	os.Remove(filepath.Join(root, "Inbox/.gitkeep"))
	if _, err := run(t, root, "commit", "drop gitkeep"); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, filepath.Join(root, "Home"), "upgrade"); err != nil || !strings.Contains(out, "Committed") {
		t.Fatalf("upgrade from a subfolder: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "Inbox/.gitkeep")); err != nil {
		t.Error("upgrade did not refresh the enclosing space")
	}
	if _, err := os.Stat(filepath.Join(root, "Home", ".docket")); !os.IsNotExist(err) {
		t.Error("init made a space inside the space")
	}

	// Outside any space, it creates one in the current folder.
	dir := t.TempDir()
	if _, err := run(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".docket", "config.toml")); err != nil {
		t.Error("init with no dir did not create a space in the current folder")
	}
}

func TestDelegateKeepsAnItemDelegatedBeforeTheRename(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, "Plan.md", "---\nkind: action\nid: x8w5\nwaiting_on: docket-x8w5\n---\nGoal: a plan.\n\n## Handoff rules\n\n- old rules\n")
	if _, err := run(t, root, "commit", "an old handoff"); err != nil {
		t.Fatal(err)
	}
	head := gitOut(t, root, "rev-parse", "HEAD")
	text := readFile(t, root, "Plan.md")
	// The old command name still works, and the old session keeps its name.
	if _, got := open(t, root, "handoff", "x8w5", "--resume"); got[0] != "--resume" || got[1] != "docket-x8w5" {
		t.Errorf("handoff on an old item: claude with %q", got)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "Plan.md") != text {
		t.Error("delegate changed an item delegated before the rename")
	}
}

// A space from before ADR 0056 has no rules file, and its open delegates have
// the rules and the terminal in their briefs.
func TestDelegateNeedsTheRulesFileThatUpgradeAdds(t *testing.T) {
	root := newTestSpace(t, "Docket")
	writeFile(t, root, "New.md", strings.Replace(brief, "x8w5", "k3f9", 1))
	writeFile(t, root, "Old.md", "---\nkind: action\nid: x8w5\nwaiting_on: docket-delegate-x8w5\n---\nGoal: a plan.\n\nOpened in pane 7.\n\n## Delegate rules\n\n- the rules\n\n## Report\n\nHalf done.\n")
	os.Remove(filepath.Join(root, ".docket/delegate.md"))
	if _, err := run(t, root, "commit", "a space from an older docket"); err != nil {
		t.Fatal(err)
	}
	head, old := gitOut(t, root, "rev-parse", "HEAD"), readFile(t, root, "Old.md")

	// run fails the test if claude is launched.
	for _, args := range [][]string{{"delegate", "k3f9"}, {"delegate", "x8w5"}, {"delegate", "x8w5", "--resume"}} {
		if _, err := run(t, root, args...); err == nil || !strings.Contains(err.Error(), "docket upgrade") {
			t.Errorf("%v without the rules file: %v", args, err)
		}
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || gitOut(t, root, "status", "--porcelain") != "" {
		t.Error("a refused delegate changed the space")
	}

	if out, err := run(t, root, "upgrade"); err != nil {
		t.Fatalf("upgrade: %v\n%s", err, out)
	}
	rules := gitOut(t, root, "show", "HEAD:.docket/delegate.md")
	if !strings.HasPrefix(rules, "# Delegate rules\n") {
		t.Errorf("upgrade did not commit the rules: %q", rules)
	}
	head = gitOut(t, root, "rev-parse", "HEAD")
	_, got := open(t, root, "delegate", "x8w5", "--resume")
	if got[0] != "--resume" || got[1] != "docket-delegate-x8w5" || !strings.Contains(got[len(got)-1], ".docket/delegate.md") {
		t.Errorf("resume of an old delegate: claude with %q", got)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "Old.md") != old {
		t.Error("resume changed an item with the rules in its brief")
	}

	// The file is docket's: a later upgrade brings it up to date.
	writeFile(t, root, ".docket/delegate.md", "older rules\n")
	if _, err := run(t, root, "commit", "older rules"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, root, "show", "HEAD:.docket/delegate.md"); got != rules {
		t.Errorf("upgrade did not refresh the rules: %q", got)
	}
}

// Chief notes a session's terminal in SessionsDir, never in a brief (ADR 0056).
func TestTheTerminalNoteStaysOutOfGit(t *testing.T) {
	root := newTestSpace(t, "Docket")
	manual := readFile(t, root, ".claude/skills/docket/sessions.md")
	if !strings.Contains(manual, "`.docket/sessions/<name>-scout.terminal`") || strings.Contains(manual, "note in the brief") {
		t.Error("the manual does not say where to note a terminal")
	}
	open(t, root, "chief")
	writeFile(t, root, ".docket/sessions/docket-delegate-x8w5.terminal", "pane 7\n")
	if st := gitOut(t, root, "status", "--porcelain"); st != "" {
		t.Errorf("git sees the note: %q", st)
	}
}

// oldLayout puts a space's rules and sources where they were before ADR 0025.
func oldLayout(t *testing.T, root string) {
	t.Helper()
	os.Remove(filepath.Join(root, ".docket/space.md"))
	os.Remove(filepath.Join(root, ".docket/scout.md"))
	writeFile(t, root, "local.md", "my rule\n")
	writeFile(t, root, "scout.md", "### Gmail\n")
	if _, err := run(t, root, "commit", "old layout"); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeMovesTheOldFiles(t *testing.T) {
	root := newTestSpace(t, "sp")
	oldLayout(t, root)
	writeFile(t, root, "local.md", "my rule\npending\n")
	writeFile(t, root, "Staged.md", "a note\n")
	gitOut(t, root, "add", "Staged.md", "local.md")
	if _, err := run(t, root, "upgrade"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, root, ".docket/space.md"); got != "my rule\npending\n" {
		t.Errorf("space.md: %q", got)
	}
	for path, want := range map[string]string{".docket/space.md": "my rule", ".docket/scout.md": "### Gmail"} {
		if got := gitOut(t, root, "show", "HEAD:"+path); got != want {
			t.Errorf("committed %s: %q, want %q", path, got, want)
		}
	}
	if got := gitOut(t, root, "ls-files", "local.md", "scout.md"); got != "" {
		t.Errorf("still tracked: %q", got)
	}
	if st := gitOut(t, root, "status", "--porcelain"); st != "M .docket/space.md\n?? Staged.md" {
		t.Errorf("pending changes swept into the commit: %q", st)
	}
	if out, err := run(t, root, "upgrade"); err != nil || !strings.Contains(out, "already current") {
		t.Errorf("second run: %v\n%s", err, out)
	}
}

func TestUpgradeRefusesAFileInBothPlaces(t *testing.T) {
	root := newTestSpace(t, "sp")
	oldLayout(t, root)
	writeFile(t, root, ".docket/scout.md", "### Slack\n")
	head := gitOut(t, root, "rev-parse", "HEAD")
	if _, err := run(t, root, "upgrade"); err == nil || !strings.Contains(err.Error(), "both scout.md and .docket/scout.md") {
		t.Errorf("want a refusal, got %v", err)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "local.md") != "my rule\n" || readFile(t, root, "scout.md") != "### Gmail\n" {
		t.Error("the refusal changed the space")
	}
}

// runVersion runs docket as if it were built as version.
func runVersion(t *testing.T, wd, version string, args ...string) (string, error) {
	t.Helper()
	old := appVersion
	appVersion = version
	defer func() { appVersion = old }()
	return run(t, wd, args...)
}

func TestUpgradeStampsTheSpaceAndPrintsTheChanges(t *testing.T) {
	root := newTestSpace(t, "sp") // a dev build: no stamp, as before 0.13.0
	today := func(version string) string {
		t.Helper()
		out, err := runVersion(t, root, version, "today")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := today("dev"); !strings.HasPrefix(out, "# Today") {
		t.Errorf("a dev build gave a notice:\n%s", out)
	}
	if out := today("0.13.0"); !strings.HasPrefix(out, "**docket 0.13.0 is installed, and this space is from before 0.13.0") {
		t.Errorf("no notice without a stamp:\n%s", out)
	}

	out, err := runVersion(t, root, "0.13.0", "upgrade", "--actor", "agent")
	if err != nil || !strings.Contains(out, "Upgrade space to docket 0.13.0") || !strings.Contains(out, "\n## 0.13.0\n") || !strings.Contains(out, "\n## 0.11.0\n") {
		t.Fatalf("upgrade: %v\n%s", err, out)
	}
	if got := gitOut(t, root, "show", "HEAD:.docket/version"); got != "0.13.0" {
		t.Errorf("stamp: %q", got)
	}
	if got := gitOut(t, root, "log", "-1", "--format=%B"); !strings.Contains(got, "\n## 0.13.0\n") {
		t.Errorf("the commit lacks the changes:\n%s", got)
	}
	if got := gitOut(t, root, "log", "-1", "--format=%s|%(trailers:key=Actor,valueonly)"); got != "Upgrade space to docket 0.13.0|agent" {
		t.Errorf("commit: %q", got)
	}
	if out := today("0.13.0"); !strings.HasPrefix(out, "# Today") {
		t.Errorf("a notice after the upgrade:\n%s", out)
	}
	if out, err := runVersion(t, root, "0.13.0", "upgrade"); err != nil || !strings.Contains(out, "already current") || strings.Contains(out, "## ") {
		t.Errorf("a second upgrade: %v\n%s", err, out)
	}

	// A newer docket: a notice, then an upgrade.
	if out := today("0.14.0"); !strings.Contains(out, "this space is at 0.13.0: run `docket upgrade`") {
		t.Errorf("no notice for a newer docket:\n%s", out)
	}
	// An older one: refused, with nothing changed.
	head := gitOut(t, root, "rev-parse", "HEAD")
	if out := today("0.12.9"); !strings.Contains(out, "upgrade docket on this machine") {
		t.Errorf("no notice for an older docket:\n%s", out)
	}
	if _, err := runVersion(t, root, "0.12.9", "upgrade"); err == nil || !strings.Contains(err.Error(), "upgrade docket first") {
		t.Errorf("an older docket upgraded the space: %v", err)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || gitOut(t, root, "status", "--porcelain") != "" {
		t.Error("a refused upgrade changed the space")
	}
}

func TestInitStampsANewSpace(t *testing.T) {
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := runVersion(t, tmp, "v0.13.0", "init", "sp"); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, filepath.Join(tmp, "sp"), "show", "HEAD:.docket/version"); got != "0.13.0" {
		t.Errorf("stamp: %q", got)
	}
}

// upgrade gives the folders docket named in lower case a capital, on disk and
// in git, and leaves the user's pending edits pending (ADR 0040).
func TestUpgradeCapitalizesFolders(t *testing.T) {
	root := newTestSpace(t, "Docket")
	if err := os.Rename(filepath.Join(root, "Inbox"), filepath.Join(root, "inbox")); err != nil {
		t.Fatal(err)
	}
	gitOut(t, root, "rm", "-rq", "--cached", "Inbox")
	writeFile(t, root, "people/Zoë Lee.md", "Who: a friend\n")
	writeFile(t, root, "inbox/old.md", "call the plumber\n")
	gitOut(t, root, "add", "-A")
	gitOut(t, root, "commit", "-qm", "before ADR 0040")
	writeFile(t, root, "people/Zoë Lee.md", "Who: a friend\nReach: pending\n")
	writeFile(t, root, "inbox/new.md", "not committed\n")
	writeFile(t, root, "inbox/scan.pdf", "ignored by git")

	if out, err := run(t, root, "upgrade"); err != nil {
		t.Fatalf("upgrade: %v\n%s", err, out)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	if !names["Inbox"] || !names["People"] || names["inbox"] || names["people"] {
		t.Errorf("folders: %v", names)
	}
	tree := gitOut(t, root, "-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", "HEAD")
	for _, want := range []string{"Inbox/.gitkeep", "Inbox/old.md", "People/Zoë Lee.md"} {
		if !strings.Contains(tree, want) {
			t.Errorf("%s not committed:\n%s", want, tree)
		}
	}
	if strings.Contains(tree, "inbox/") || strings.Contains(tree, "people/") {
		t.Errorf("old names still in git:\n%s", tree)
	}
	if got := gitOut(t, root, "show", "HEAD:People/Zoë Lee.md"); got != "Who: a friend" {
		t.Errorf("a pending edit was committed: %q", got)
	}
	if st := gitOut(t, root, "-c", "core.quotePath=false", "status", "--porcelain"); st != "M \"People/Zoë Lee.md\"\n?? Inbox/new.md" {
		t.Errorf("status: %q", st)
	}
	if _, err := os.Stat(filepath.Join(root, "Inbox/scan.pdf")); err != nil {
		t.Error("an ignored file was lost")
	}
	head := gitOut(t, root, "rev-parse", "HEAD")
	if out, err := run(t, root, "upgrade"); err != nil || gitOut(t, root, "rev-parse", "HEAD") != head {
		t.Errorf("a second upgrade: %v\n%s", err, out)
	}
}

// A Chief and a delegate from before ADR 0062 resume: Chief under its new name, the delegate under the one its item has.
func TestResumeAfterTheNamesChanged(t *testing.T) {
	root := newTestSpace(t, "Docket")
	id := "0199aaaa-bbbb-cccc-dddd-eeeeffff0000"
	writeFile(t, root, ".docket/sessions/docket-chief.json", `{"session_id":"`+id+`"}`)
	if _, got := open(t, root, "chief", "--resume"); strings.Join(got[:4], " ") != "--resume "+id+" --name docket:docket:chief" {
		t.Errorf("chief: %q", got)
	}
	writeFile(t, root, "Old.md", "---\nkind: action\nid: x8w5\nwaiting_on: docket-delegate-x8w5\nwaiting_since: 2026-12-01\n---\nGoal: a plan.\n")
	if _, err := run(t, root, "commit", "an old delegate"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".docket/sessions/docket-delegate-x8w5.json", `{"session_id":"`+id+`"}`)
	if _, got := open(t, root, "delegate", "x8w5", "--resume"); strings.Join(got[:4], " ") != "--resume "+id+" --name docket-delegate-x8w5" {
		t.Errorf("delegate: %q", got)
	}
}

// newRepo makes a git repo with a linked worktree, and returns the worktree.
func newRepo(t *testing.T) string {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(tmp, "app")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitOut(t, repo, "init", "-q")
	gitOut(t, repo, "commit", "-q", "--allow-empty", "-m", "start")
	gitOut(t, repo, "worktree", "add", "-q", "-b", "task", repo+"-task")
	return repo + "-task"
}

// A delegate for code starts in the repo's worktree, with the space's rules
// named in its prompt, and docket remembers where (ADR 0067).
func TestDelegateInAnotherRepo(t *testing.T) {
	root := newTestSpace(t, "Josh's space")
	wt := newRepo(t)
	rel := "Home/Fix [the] app (again).md"
	writeFile(t, root, rel, brief)
	if _, err := run(t, root, "commit", "brief"); err != nil {
		t.Fatal(err)
	}
	var dir string
	var got []string
	call := func(args ...string) error {
		a := NewApp(&bytes.Buffer{})
		a.getwd = func() (string, error) { return root, nil }
		a.terminal = func() bool { return true }
		dir, got = "", nil
		a.claude = func(d string, args []string) error { dir, got = d, args; return nil }
		return a.run(args)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(wt, link); err != nil {
		t.Fatal(err)
	}
	if err := call("delegate", "x8w5", "--in", link); err != nil {
		t.Fatal(err)
	}
	if dir != wt {
		t.Errorf("claude started in %s, want %s", dir, wt)
	}
	prompt := got[len(got)-1]
	for _, s := range []string{filepath.Join(root, rel), wt, filepath.Join(root, ".docket/delegate.md"), filepath.Join(root, "AGENTS.md"), filepath.Join(root, ".docket/space.md"), "Code in a repo"} {
		if !strings.Contains(prompt, s) {
			t.Errorf("prompt lacks %q: %s", s, prompt)
		}
	}
	if !strings.Contains(readFile(t, root, ".docket/delegate.md"), "\n## Code in a repo\n") {
		t.Error("the rules lack the section the prompt names")
	}
	if slices.Contains(got, "--add-dir") {
		t.Error("--add-dir would load Chief's skills")
	}
	var settings struct {
		Permissions struct{ Allow []string }
		Hooks       struct {
			SessionStart []struct{ Hooks []struct{ Command string } }
		}
	}
	if err := json.Unmarshal([]byte(got[slices.Index(got, "--settings")+1]), &settings); err != nil {
		t.Fatal(err)
	}
	// The space opened through a link, as macOS's temporary folder is, gets rules for both paths.
	want := []string{"Read(/" + root + "/**)", "Edit(/" + root + `/Home/Fix \[the\] app (again).md)`}
	if real, _ := filepath.EvalSymlinks(root); real != root {
		want = append(want, "Read(/"+real+"/**)", "Edit(/"+real+`/Home/Fix \[the\] app (again).md)`)
	}
	if !slices.Equal(settings.Permissions.Allow, want) {
		t.Errorf("allow %q, want %q", settings.Permissions.Allow, want)
	}
	// Claude Code runs the hooks in the worktree.
	for i, in := range []string{`{"session_id":"in-the-repo"}`, ""} {
		hook := exec.Command("sh", "-c", settings.Hooks.SessionStart[i].Hooks[0].Command)
		hook.Dir = wt
		hook.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+wt)
		hook.Stdin = strings.NewReader(in)
		out, err := hook.CombinedOutput()
		if err != nil || (i == 1) != strings.Contains(string(out), prompt) {
			t.Errorf("hook %d: %v, printed %q", i, err, out)
		}
	}
	if st := gitOut(t, root, "status", "--porcelain") + gitOut(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("git sees new files:\n%s", st)
	}

	// Opening it again or resuming it goes back to the worktree.
	head := gitOut(t, root, "rev-parse", "HEAD")
	for _, args := range [][]string{{"--resume"}, {"--resume", "--in", wt}, {}} {
		if err := call(append([]string{"delegate", "x8w5"}, args...)...); err != nil || dir != wt {
			t.Errorf("%v: claude in %q, %v", args, dir, err)
		}
		if i := slices.Index(got, "--resume"); (len(args) > 0) != (i >= 0) || i >= 0 && got[i+1] != "in-the-repo" {
			t.Errorf("%v: claude with %q", args, got)
		}
	}
	other := newRepo(t)
	if err := call("delegate", "x8w5", "--resume", "--in", other); err == nil || !strings.Contains(err.Error(), "last opened in "+wt) || got != nil {
		t.Errorf("resume in another folder: %v", err)
	}
	if err := call("delegate", "x8w5", "--in", other); err != nil || dir != other {
		t.Errorf("a new session in another worktree: claude in %q, %v", dir, err)
	}
	if err := os.RemoveAll(other); err != nil {
		t.Fatal(err)
	}
	if err := call("delegate", "x8w5", "--resume"); err == nil || !strings.Contains(err.Error(), "no folder at "+other) || got != nil {
		t.Errorf("resume after the worktree is gone: %v", err)
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head {
		t.Error("opening it again committed")
	}
}

func TestDelegateInRefuses(t *testing.T) {
	root := newTestSpace(t, "sp")
	writeFile(t, root, "Home/Plan.md", brief)
	if _, err := run(t, root, "commit", "brief"); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Join(root, "Home"), link); err != nil {
		t.Fatal(err)
	}
	head := gitOut(t, root, "rev-parse", "HEAD")
	for in, msg := range map[string]string{
		filepath.Join(root, "missing"):   "no folder at",
		filepath.Join(root, "AGENTS.md"): "no folder at",
		"Home":                           "is in the space",
		root:                             "is in the space",
		link:                             "is in the space",
		t.TempDir():                      "not in a git worktree",
		"":                               "--in is empty",
	} {
		// run fails the test if claude is launched.
		if _, err := run(t, root, "delegate", "x8w5", "--in", in); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("--in %q: %v, want %q", in, err, msg)
		}
	}
	if gitOut(t, root, "rev-parse", "HEAD") != head || readFile(t, root, "Home/Plan.md") != brief {
		t.Error("a refused --in changed the space")
	}
	// A delegate that opened in the space resumes there.
	open(t, root, "delegate", "x8w5")
	if _, err := run(t, root, "delegate", "x8w5", "--resume", "--in", newRepo(t)); err == nil || !strings.Contains(err.Error(), "last opened in the space") {
		t.Errorf("resume elsewhere: %v", err)
	}
	if dir, _ := open(t, root, "delegate", "x8w5", "--resume"); dir != root {
		t.Errorf("resume opened in %s", dir)
	}
}
