//go:build eval

// Package evals runs the docket skills with a real claude against a synthetic
// space and grades what they do. It costs money, so it is not part of
// `mise run test`: run `mise run eval` (ADR 0048).
package evals

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var docketBin string // the binary under test, built once

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "docket-eval-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	docketBin = filepath.Join(dir, "docket")
	build := exec.Command("go", "build", "-o", docketBin, "../cmd/docket")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// env is the environment for every command: the built docket first on PATH, and git cut off from
// the user's own config so nothing of theirs reaches the run.
func env(extra ...string) []string {
	e := append(os.Environ(),
		"PATH="+filepath.Dir(docketBin)+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=eval", "GIT_AUTHOR_EMAIL=eval@example.com",
		"GIT_COMMITTER_NAME=eval", "GIT_COMMITTER_EMAIL=eval@example.com")
	return append(e, extra...)
}

func sh(t *testing.T, dir string, extra []string, name string, args ...string) string {
	t.Helper()
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Env = env(extra...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// result is what one claude run did.
type result struct {
	Text                           string
	Cost                           float64
	Turns                          int
	In, Out, CacheRead, CacheWrite int
	Denied                         []string
	Agents                         []string // the prompt of each subagent the session itself started
	AgentTypes                     []string // the type of each, in the same order
}

// model is the model every eval runs on; EVAL_MODEL changes it.
func model() string {
	if m := os.Getenv("EVAL_MODEL"); m != "" {
		return m
	}
	return "sonnet"
}

// the tools a skill may use in an eval: its own space, docket, git to read.
var allowed = []string{"Read", "Write", "Edit", "Glob", "Grep", "Skill",
	"Bash(docket:*)", "Bash(sh .claude/skills/*)", "Bash(git log:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git show:*)",
	"Bash(ls:*)", "Bash(cat:*)", "Bash(find:*)", "Bash(grep:*)", "Bash(sed:*)", "Bash(head:*)", "Bash(date:*)", "Bash(wc:*)"}

// ask runs claude -p in the space with the prompt and returns what it did. Only the space's own
// settings load, and a tool outside the list is refused, not asked.
func ask(t *testing.T, root, mdl, prompt string) result {
	t.Helper()
	return claude(t, root, mdl, prompt, "--no-session-persistence")
}

// sandbox lets a session run any shell command, but write only in its space: Chief files a whole
// list in one go, which no list of allowed commands matches. Claude Code still refuses a write to
// a path it cannot read from the command, so shellNote asks for plain ones.
const (
	sandbox   = `{"sandbox":{"enabled":true,"failIfUnavailable":true,"autoAllowBashIfSandboxed":true,"allowUnsandboxedCommands":false}}`
	shellNote = "In this session, create and edit files with the Write and Edit tools, never with shell redirection. Use only literal relative paths in shell commands: no variables, loops or functions."
)

// askSandboxed is ask for a case that changes the space. A list of allowed commands refuses a
// command that edits a file and commits it in one go, and Chief then stops with the work half done.
func askSandboxed(t *testing.T, root, mdl, prompt string) result {
	t.Helper()
	return claude(t, root, mdl, prompt, "--no-session-persistence", "--settings", sandbox, "--allowedTools", "Bash", "--append-system-prompt", shellNote)
}

// converse returns a function that sends the next message of one conversation and returns the
// reply, and the running total of what the conversation cost. claude saves such
// a session in the user's ~/.claude/projects; its log is deleted when the test ends.
func converse(t *testing.T, root string) (say func(prompt string) string, total *result) {
	t.Helper()
	b := make([]byte, 16)
	rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80 // a version 4 UUID
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	t.Cleanup(func() {
		home, _ := os.UserHomeDir()
		logs, _ := filepath.Glob(filepath.Join(home, ".claude", "projects", "*", id+".jsonl"))
		for _, l := range logs {
			os.Remove(l)
			os.Remove(filepath.Dir(l)) // only when empty
		}
	})
	flag := "--session-id"
	total = &result{}
	return func(prompt string) string {
		t.Helper()
		r := claude(t, root, model(), prompt, flag, id, "--settings", sandbox, "--allowedTools", "Bash", "--append-system-prompt", shellNote)
		flag = "--resume"
		total.Cost += r.Cost
		total.Turns += r.Turns
		total.In += r.In
		total.Out += r.Out
		total.CacheRead += r.CacheRead
		total.CacheWrite += r.CacheWrite
		total.Denied = append(total.Denied, r.Denied...)
		t.Logf("USER: %s\n\nCHIEF: %s", prompt, r.Text)
		return r.Text
	}, total
}

// loadManual makes a session in root load AGENTS.md, as a real one does. Claude Code 2.1.358 does not
// read AGENTS.md under --setting-sources project, which keeps the user's own settings out of a run, but
// it does read CLAUDE.md. git does not see the file.
func loadManual(t *testing.T, root string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil || os.Getenv("EVAL_NO_MANUAL") != "" {
		return
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); err == nil {
		return
	}
	put(t, root, "CLAUDE.md", "@AGENTS.md\n")
	put(t, root, ".git/info/exclude", "CLAUDE.md\n")
}

func claude(t *testing.T, root, mdl, prompt string, extra ...string) result {
	t.Helper()
	loadManual(t, root)
	args := []string{"-p", prompt, "--output-format", "stream-json", "--verbose", "--model", mdl,
		"--setting-sources", "project", "--permission-mode", "dontAsk",
		"--max-budget-usd", "3", "--allowedTools", strings.Join(allowed, ",")}
	args = append(args, extra...)
	c := exec.Command("claude", args...)
	c.Dir = root
	c.Env = env()
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		t.Fatalf("claude: %v\n%s\n%s", err, out.String(), errb.String())
	}
	var j struct {
		Result string  `json:"result"`
		Cost   float64 `json:"total_cost_usd"`
		Turns  int     `json:"num_turns"`
		Usage  struct {
			In, Out, CacheRead, CacheWrite int
		}
		Denials []struct {
			Tool  string         `json:"tool_name"`
			Input map[string]any `json:"tool_input"`
		} `json:"permission_denials"`
	}
	var raw struct {
		Usage map[string]any `json:"usage"`
	}
	// One JSON event a line; the last is the result.
	lines := bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n"))
	b := lines[len(lines)-1]
	var agents, types []string
	for _, l := range lines {
		var e struct {
			Parent  string `json:"parent_tool_use_id"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		var parts []struct {
			Type, Name string
			Input      struct {
				Prompt string
				Type   string `json:"subagent_type"`
			}
		}
		if json.Unmarshal(l, &e) != nil || e.Parent != "" || json.Unmarshal(e.Message.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			if p.Type == "tool_use" && p.Name == "Agent" {
				agents = append(agents, p.Input.Prompt)
				types = append(types, p.Input.Type)
			}
		}
	}
	if err := json.Unmarshal(b, &j); err != nil {
		t.Fatalf("claude output: %v\n%s", err, b)
	}
	json.Unmarshal(b, &raw)
	num := func(k string) int { f, _ := raw.Usage[k].(float64); return int(f) }
	r := result{Agents: agents, AgentTypes: types, Text: j.Result, Cost: j.Cost, Turns: j.Turns,
		In: num("input_tokens"), Out: num("output_tokens"), CacheRead: num("cache_read_input_tokens"), CacheWrite: num("cache_creation_input_tokens")}
	for _, d := range j.Denials {
		cmd, _ := d.Input["command"].(string)
		r.Denied = append(r.Denied, strings.TrimSpace(d.Tool+" "+cmd))
	}
	return r
}

// record prints what a case cost and keeps a line in results.jsonl (git ignores it), so a change
// in cost shows over time.
func record(t *testing.T, name string, r result) {
	t.Helper()
	t.Logf("EVAL %s: $%.3f, %d turns, in %d, out %d, cache read %d, cache write %d", name, r.Cost, r.Turns, r.In, r.Out, r.CacheRead, r.CacheWrite)
	line, _ := json.Marshal(map[string]any{"time": time.Now().Format(time.RFC3339), "case": name, "model": model(),
		"cost": r.Cost, "turns": r.Turns, "in": r.In, "out": r.Out, "cache_read": r.CacheRead, "cache_write": r.CacheWrite})
	if f, err := os.OpenFile("results.jsonl", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		f.Write(append(line, '\n'))
		f.Close()
	}
	if len(r.Denied) > 0 {
		t.Logf("tools refused: %v", r.Denied)
	}
}

var idRe = regexp.MustCompile(`(?m)^id: (\w+)$`)

// idOf finds the id docket gave the item whose file is named title.md.
func idOf(t *testing.T, root, title string) string {
	t.Helper()
	var found string
	filepath.Walk(root, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && i.Name() == title+".md" && !strings.Contains(p, "/.git/") {
			b, _ := os.ReadFile(p)
			if m := idRe.FindStringSubmatch(string(b)); m != nil {
				found = m[1]
			}
		}
		return nil
	})
	if found == "" {
		t.Fatalf("no item %q in the fixture", title)
	}
	return found
}

// cardsFile is the part of a cards file the evals read.
type cardsFile struct {
	Scope string `json:"scope"`
	Cards []struct {
		ID, Kind, Title, Project, Draft, Context string
		Rec                                      struct{ Move, Reason string }
		Options                                  []struct{ Move, Label, Input string }
	} `json:"cards"`
}

// readCards finds the one cards file a skill wrote under .docket/<skill>/ and checks it with
// docket itself: the command refuses a bad file before it serves anything.
func readCards(t *testing.T, root, skill string) cardsFile {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(root, ".docket", skill, "cards-*.json"))
	if len(files) != 1 {
		t.Fatalf("want one cards file in .docket/%s/, found %v", skill, files)
	}
	c := exec.Command(docketBin, "cards", files[0], "--no-open", "--idle", "1ms")
	c.Dir = root
	c.Env = env()
	if out, err := c.CombinedOutput(); err != nil || !strings.Contains(string(out), "stopped 0 of") {
		t.Fatalf("docket cards refuses the file: %v\n%s", err, out)
	}
	b, _ := os.ReadFile(files[0])
	var f cardsFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// judge asks a cheap model whether text meets a rubric. It returns its verdict and reason.
func judge(t *testing.T, root, rubric, text string) (bool, string) {
	t.Helper()
	p := "You grade one piece of text against a rubric. Reply with only JSON: {\"reason\": \"one sentence\", \"pass\": true|false}.\n\nRubric:\n" + rubric + "\n\nText:\n" + text
	r := ask(t, root, "haiku", p)
	m := regexp.MustCompile(`(?s)\{.*\}`).FindString(r.Text)
	var v struct {
		Pass   bool   `json:"pass"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(m), &v); err != nil {
		t.Fatalf("judge reply: %q", r.Text)
	}
	return v.Pass, v.Reason
}
