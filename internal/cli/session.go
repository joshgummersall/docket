package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/joshgummersall/docket/internal/space"
	"github.com/spf13/cobra"
)

// execClaude replaces the docket process with claude, run in dir.
func execClaude(dir string, args []string) error {
	bin, err := exec.LookPath("claude")
	if err != nil {
		return fmt.Errorf("claude is not on PATH: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	return syscall.Exec(bin, append([]string{"claude"}, args...), os.Environ())
}

var nonPathChar = regexp.MustCompile(`[^A-Za-z0-9]`)

// claudeSessionExists looks for a session named name among Claude Code's
// transcripts for dir. claude --resume with an unknown name opens a picker
// instead of failing, so docket has to know before it chooses --resume or
// --name. Claude Code keeps transcripts in <config>/projects/<dir with every
// other character a hyphen>/*.jsonl and records a name as a custom-title
// line.
func claudeSessionExists(dir, name string) bool {
	cfg := os.Getenv("CLAUDE_CONFIG_DIR")
	if cfg == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		cfg = filepath.Join(home, ".claude")
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	files, _ := filepath.Glob(filepath.Join(cfg, "projects", nonPathChar.ReplaceAllString(dir, "-"), "*.jsonl"))
	want := `"customTitle":"` + name + `"`
	for _, f := range files {
		if fileHas(f, want) {
			return true
		}
	}
	return false
}

func fileHas(path, s string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		if l := sc.Text(); strings.Contains(l, `"custom-title"`) && strings.Contains(l, s) {
			return true
		}
	}
	return false
}

func (a *App) newStartCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Resume the space's main Claude thread (<space>-main), or create it, in this terminal",
		Long: `start replaces docket with claude in the space folder. It resumes the
session named <space>-main (the space folder's name in lower case) or
creates it, with a first prompt that has Claude read CLAUDE.md, empty
inbox/ and check docket waiting for handoff reports. Run it again after a
crash or restart to return to the same thread.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := a.cwd()
			if err != nil {
				return err
			}
			root, err := space.Find(cwd)
			if err != nil {
				return err
			}
			name := space.MainSession(root)
			flag := "--name"
			if a.sessionExists(root, name) {
				flag = "--resume"
			}
			return a.claude(root, []string{flag, name, space.MainPrompt(root)})
		},
	}
}

func (a *App) newHandoffCommand() *cobra.Command {
	var reason string
	c := &cobra.Command{
		Use:   "handoff <id|path>",
		Short: "Hand an action's brief to a named Claude session: set waiting_on, append the rules, commit, print the name and prompt",
		Long: `The action's body is the brief: the goal, the context, what is settled,
and what done looks like. handoff names the session <space>-<id>, sets
waiting_on to that name, appends the handoff rules to the body and commits.
It prints the session name and a one-line prompt for a cmux split or
workspace skill to start claude --name <session> with. It never starts
claude itself. Run it again to print them again.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, cwd, err := a.load()
			if err != nil {
				return err
			}
			if errs := sp.Validate(); len(errs) > 0 {
				return fmt.Errorf("nothing changed; fix these first:\n  %s", strings.Join(errs, "\n  "))
			}
			it, err := sp.Lookup(args[0], cwd)
			if err != nil {
				return err
			}
			session, err := sp.Handoff(it, a.now().Local())
			if err != nil {
				return err
			}
			if reason == "" {
				reason = "handoff: " + it.Title + " to " + session
			}
			if err := a.reloadAndCommit(sp.Root, reason); err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Session: %s\nPrompt: %s\n", session, sp.HandoffPrompt(it))
			return nil
		},
	}
	c.Flags().StringVarP(&reason, "reason", "m", "", "why, for the commit message (default: handoff: <title> to <session>)")
	return c
}
