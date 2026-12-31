package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// stdoutIsTerminal tells whether a person can use a session opened here.
func stdoutIsTerminal() bool {
	st, err := os.Stdout.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// needTerminal refuses to open a session where nobody could see it, such as
// in an agent's shell tool, where claude would work the prompt headless.
func (a *App) needTerminal(command string) error {
	if a.terminal() {
		return nil
	}
	return fmt.Errorf("nothing changed; %s opens a Claude session, so it needs a terminal: run it in a new one, not in an agent's shell", command)
}

// openSession replaces docket with claude as session, with prompt as its first
// message. flags go before the rest: --tools takes every word up to the next
// flag, so it must not come right before the prompt.
func (a *App) openSession(root, session, prompt string, resume bool, flags ...string) error {
	args, err := space.SessionArgs(root, session, prompt, resume)
	if err != nil {
		return err
	}
	return a.claude(root, append(append(flags, args...), prompt))
}

// openDelegate opens session on its brief: in the space, or in dir, a folder
// of another repo (ADR 0067).
func (a *App) openDelegate(sp *space.Space, it *space.Item, session, dir string, resume bool, flags ...string) error {
	prompt := sp.DelegatePrompt(it, dir)
	if dir == "" {
		return a.openSession(sp.Root, session, prompt, resume, flags...)
	}
	args, err := space.SessionArgs(sp.Root, session, prompt, resume, sp.DelegateAllow(it)...)
	if err != nil {
		return err
	}
	return a.claude(dir, append(append(flags, args...), prompt))
}

// delegateDir returns the folder outside the space that a delegate opens in,
// or "" for the space: in, from --in, else the one session opened in before.
// session is "" when the item is not delegated yet.
func delegateDir(root, cwd, session, in string, resume bool) (string, error) {
	last := ""
	if session != "" {
		var err error
		if last, err = space.SessionDir(root, session); err != nil {
			return "", err
		}
	}
	dir := last
	if in != "" {
		if dir = filepath.Clean(in); !filepath.IsAbs(dir) {
			dir = filepath.Join(cwd, dir)
		}
		// Claude Code goes by the real path, so the prompt should too.
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			dir = real
		}
		if resume && dir != last {
			was := last
			if was == "" {
				was = "the space"
			}
			return "", fmt.Errorf("nothing changed: %s last opened in %s, and its conversation stays there. Leave out --in to return to it, or leave out --resume to start a new session in %s", session, was, dir)
		}
	}
	if dir == "" {
		return "", nil
	}
	return dir, space.CheckWorkDir(root, dir)
}

// newSessionCommand makes chief or scout: a command that opens one of the
// space's two standing sessions, as open does.
func (a *App) newSessionCommand(name, short, long string, open func(root string, cfg space.Config, resume bool) error) *cobra.Command {
	var resume bool
	c := &cobra.Command{
		Use:   name,
		Short: short,
		Long:  long,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := a.needTerminal("docket " + name); err != nil {
				return err
			}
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
			return open(root, cfg, resume)
		},
	}
	c.Flags().BoolVar(&resume, "resume", false, "return to the last session instead of starting a new one")
	return c
}

func (a *App) newChiefCommand() *cobra.Command {
	return a.newSessionCommand("chief",
		"Open Chief (docket:<name>:chief), the session you talk to, in this terminal; --resume returns to it",
		`chief replaces docket with claude in the space folder, as a new session
named docket:<name>:chief, where name is the name in .docket/config.toml (the
folder name when it has none). Its first prompt has the agent read
the docket skill, AGENTS.md and .docket/space.md and give the agenda:
reports ready, what is due, the inbox, and a line per area. After a
crash or restart, chief --resume returns to its latest conversation, with the
same prompt. A hook keeps that conversation's ID in .docket/sessions/, which
git ignores.`,
		func(root string, cfg space.Config, resume bool) error {
			return a.openSession(root, space.ChiefSession(cfg.Name), space.ChiefPrompt(cfg.Name, resume), resume)
		})
}

func (a *App) newScoutCommand() *cobra.Command {
	var model string
	var c *cobra.Command
	c = a.newSessionCommand("scout",
		"Open Scout (docket:<name>:scout), which watches your sources, in this terminal; --resume returns to it",
		`scout replaces docket with claude in the space folder, as a session named
docket:<name>:scout that loops over the sources in .docket/scout.md, reads only, and
messages Chief what needs the user (the scout skill). The agenda asks
whether to open it when it is not running; scout --resume returns to it. It runs on
--model, else on scout_model in .docket/config.toml: sonnet unless you change
it. --resume keeps the model Scout opened with unless --model names another.
scout_tools and scout_autocompact there keep its context small.`,
		func(root string, cfg space.Config, resume bool) error {
			var flags []string
			if cfg.ScoutTools != "" {
				flags = append(flags, "--tools", cfg.ScoutTools)
			}
			if cfg.ScoutAutocompact != 0 {
				flags = append(flags, "--autocompact", strconv.Itoa(cfg.ScoutAutocompact))
			}
			session := space.ScoutSession(cfg.Name)
			m, err := chooseModel(root, session, resume, c.Flags().Changed("model"), model, cfg.ScoutModel)
			if err != nil {
				return err
			}
			return a.openSession(root, session, space.ScoutPrompt(cfg.Name), resume, append(flags, m...)...)
		})
	c.Flags().StringVar(&model, "model", "", "the claude --model for this session (default: scout_model in .docket/config.toml; on --resume, the session's own)")
	return c
}

func (a *App) newDelegateCommand() *cobra.Command {
	var reason, model, in string
	var resume bool
	c := &cobra.Command{
		Use:     "delegate <id|path>",
		Aliases: []string{"handoff"},
		Short:   "Hand an action's brief to a delegate (docket:<name>:delegate:<id>) and open it in this terminal; --resume returns to it",
		Long: `The action's body is the brief: the goal, the context, what is settled,
and what done looks like. delegate names the session docket:<name>:delegate:<id>, sets
waiting_on to that name and commits. Then it replaces docket with claude in
the space folder, as that session, with a first prompt that names the brief
and the rules every delegate follows, .docket/delegate.md. Without that file
it opens nothing; docket upgrade writes it.

For code in another repo, --in <folder> opens the session in a worktree of that
repo, so it gets the repo's instructions, skills and settings. Create the
worktree first; docket does not. The session may read all of the space and edit
only its brief there; your Claude Code permissions decide the rest.

Run it again on a delegated action to open a new session on the same brief, or
with --resume to return to the last one; neither changes the space. Both open
in the folder that --in gave before.

The session runs on --model, else on delegate_model in .docket/config.toml,
else on your default model. --resume keeps the model the session opened with
unless --model names another.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.needTerminal("docket delegate"); err != nil {
				return err
			}
			if !space.ValidModel(model) {
				return fmt.Errorf("--model %q: want a model name", model)
			}
			sp, cwd, err := a.load()
			if err != nil {
				return err
			}
			it, err := sp.Lookup(args[0], cwd)
			if err != nil {
				return err
			}
			if err := space.CheckDelegateRules(sp.Root); err != nil {
				return err
			}
			session := sp.Delegated(it)
			if cmd.Flags().Changed("in") && in == "" {
				return fmt.Errorf("nothing changed: --in is empty; give the worktree's folder")
			}
			dir, err := delegateDir(sp.Root, cwd, session, in, resume)
			if err != nil {
				return err
			}
			if session == "" {
				if resume {
					return fmt.Errorf("%s is not an open delegated action: run docket delegate without --resume", it.Path)
				}
				if session, err = a.delegate(sp, it, reason); err != nil {
					return err
				}
			}
			if dir != "" {
				if err := space.SaveSessionDir(sp.Root, session, dir); err != nil {
					return err
				}
			}
			flags, err := chooseModel(sp.Root, session, resume, cmd.Flags().Changed("model"), model, sp.Cfg.DelegateModel)
			if err != nil {
				return err
			}
			return a.openDelegate(sp, it, session, dir, resume, flags...)
		},
	}
	c.Flags().StringVarP(&reason, "reason", "m", "", "why, for the commit message (default: delegate: <title> to <session>)")
	c.Flags().StringVar(&in, "in", "", "open in this folder, a worktree of the repo whose code the brief changes (default: the space)")
	c.Flags().StringVar(&model, "model", "", "the claude --model for this session (default: delegate_model in .docket/config.toml; on --resume, the session's own)")
	c.Flags().BoolVar(&resume, "resume", false, "return to the delegate's last session instead of starting a new one")
	return c
}

// chooseModel returns the claude flags for session's model (ADR 0042): the
// --model given, else on resume the one it last opened with, else setting.
// It saves the choice, so the next resume keeps it.
func chooseModel(root, session string, resume, given bool, model, setting string) ([]string, error) {
	if !space.ValidModel(model) {
		return nil, fmt.Errorf("--model %q: want a model name", model)
	}
	if !given {
		model = setting
		if resume {
			m, ok, err := space.SessionModel(root, session)
			if err != nil {
				return nil, err
			}
			if ok {
				model = m
			}
		}
	}
	if err := space.SaveSessionModel(root, session, model); err != nil {
		return nil, err
	}
	if model == "" {
		return nil, nil
	}
	return []string{"--model", model}, nil
}

// delegate makes it a Waiting for on its delegate, commits that, and returns
// the session's name.
func (a *App) delegate(sp *space.Space, it *space.Item, reason string) (string, error) {
	if errs := sp.Validate(); len(errs) > 0 {
		return "", fmt.Errorf("nothing changed; fix these first:\n  %s", strings.Join(errs, "\n  "))
	}
	if err := a.refusePending(sp, reason, it); err != nil {
		return "", err
	}
	session, err := sp.Delegate(it, a.now().Local())
	if err != nil {
		return "", err
	}
	if reason == "" {
		reason = "delegate: " + it.Title + " to " + session
	}
	return session, a.reloadAndCommit(sp.Root, reason)
}
