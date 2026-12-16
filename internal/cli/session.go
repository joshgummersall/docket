package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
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

func (a *App) newStartCommand() *cobra.Command {
	var resume, scout bool
	c := &cobra.Command{
		Use:   "start",
		Short: "Start the space's Chief (<name>-chief), or with --scout its Scout (<name>-scout), in this terminal; --resume returns to it",
		Long: `start replaces docket with claude in the space folder, as a new session
named <name>-chief, where name is the name in .docket/config.toml (the
folder name when it has none). Its first prompt has the agent read
AGENTS.md and .docket/space.md and give the agenda (the agenda skill):
reports ready, what is due, the inbox, and a line per area. After a
crash or restart, start --resume returns to the same thread, with the same
prompt. docket does not check whether the thread exists.

start --scout starts Scout instead, a session named <name>-scout that
loops over the sources in .docket/scout.md, reads only, and messages the main
thread what needs the user (the scout skill). Chief opens
it at start when .docket/scout.md lists sources; --scout --resume returns to it.
Scout runs on scout_model in .docket/config.toml: sonnet unless you change it.
scout_tools and scout_autocompact there keep its context small.`,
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
			cfg, err := space.LoadConfig(root)
			if err != nil {
				return err
			}
			flag := "--name"
			if resume {
				flag = "--resume"
			}
			if scout {
				var claudeArgs []string
				if cfg.ScoutTools != "" {
					claudeArgs = append(claudeArgs, "--tools", cfg.ScoutTools)
				}
				if cfg.ScoutAutocompact != 0 {
					claudeArgs = append(claudeArgs, "--autocompact", strconv.Itoa(cfg.ScoutAutocompact))
				}
				if cfg.ScoutModel != "" {
					claudeArgs = append(claudeArgs, "--model", cfg.ScoutModel)
				}
				// The name goes last: --tools takes every word up to the next
				// flag, so it must not come right before the prompt.
				return a.claude(root, append(claudeArgs, flag, space.ScoutSession(cfg.Name), space.ScoutPrompt(cfg.Name)))
			}
			return a.claude(root, []string{flag, space.ChiefSession(cfg.Name), space.ChiefPrompt(cfg.Name, resume)})
		},
	}
	c.Flags().BoolVar(&resume, "resume", false, "resume the session instead of starting a new one")
	c.Flags().BoolVar(&scout, "scout", false, "start Scout (<name>-scout) instead of Chief")
	return c
}

func (a *App) newDelegateCommand() *cobra.Command {
	var reason string
	c := &cobra.Command{
		Use:     "delegate <id|path>",
		Aliases: []string{"handoff"},
		Short:   "Hand an action's brief to a named agent session: set waiting_on, append the rules, commit, print the name and prompt",
		Long: `The action's body is the brief: the goal, the context, what is settled,
and what done looks like. delegate names the session <name>-delegate-<id>, sets
waiting_on to that name, appends the delegate rules to the body and commits.
It prints the session name and a one-line prompt for a cmux split or
workspace skill to start the session with (claude --name <session>). It
never starts an agent itself. Run it again to print them again.`,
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
			if err := refusePending(sp, it); err != nil {
				return err
			}
			session, err := sp.Delegate(it, a.now().Local())
			if err != nil {
				return err
			}
			if reason == "" {
				reason = "delegate: " + it.Title + " to " + session
			}
			if err := a.reloadAndCommit(sp.Root, reason); err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Session: %s\nPrompt: %s\n", session, sp.DelegatePrompt(it))
			return nil
		},
	}
	c.Flags().StringVarP(&reason, "reason", "m", "", "why, for the commit message (default: delegate: <title> to <session>)")
	return c
}
