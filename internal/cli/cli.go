// Package cli wires the fourteen docket commands (ADR 0011, revised by ADRs
// 0012, 0029, 0033 and 0045).
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joshgummersall/docket/internal/space"
	"github.com/spf13/cobra"
)

var version = "dev"

type App struct {
	stdout io.Writer
	now    func() time.Time
	getwd  func() (string, error)
	// claude replaces docket with claude in dir. Tests swap it so they never
	// launch claude.
	claude func(dir string, args []string) error
	// terminal tells whether docket runs in a terminal; tests swap it.
	terminal func() bool

	version string // this docket's; tests set it

	dir   string // -C
	actor string
	force bool
}

func NewApp(stdout io.Writer) *App {
	return &App{stdout: stdout, now: time.Now, getwd: os.Getwd, claude: execClaude, terminal: stdoutIsTerminal, version: version}
}

func Run(args []string, stdout io.Writer) error { return NewApp(stdout).run(args) }

func (a *App) run(args []string) error {
	root := a.newRootCommand()
	root.SetArgs(args)
	root.SetOut(a.stdout)
	return root.Execute()
}

const longHelp = `docket keeps a space: a git folder of markdown files. An agent edits the
files directly; docket keeps the rules, the dates and the checks.

A tracked file has YAML frontmatter with kind: area, project, action or
decision. An area is a folder with area.md, a project a folder with
project.md; one action or decision per file. The file (or folder) name is
the title. Every other file is plain content: notes, PDFs, screenshots.

Frontmatter fields:
  kind           area | project | action | decision
  id             assigned by docket commit; link to an item as [k3f9]
  tags           a list: [home, "@calls"] (quote tags that start with @)
  state          active (default) | someday | done | canceled
  start          YYYY-MM-DD: the action is hidden until then
  deadline       YYYY-MM-DD: when the action or project must be finished
  revisit        YYYY-MM-DD: when a decision comes back up
  waiting_on     the person or session an action waits on, or an item: [m9eg];
                 done or cancel on that item clears it
  waiting_since  filled by docket commit
  repeat         every [N] day|week|month|year [from schedule|completion]
  completed      set by done and cancel
  deferred       counted by defer

Edit files, then run docket commit "<reason>". Use done, cancel and defer
for state changes: they archive files into _archive/, start the next
repeat and count deferrals. History is git log; undo is git revert.

Three commands open a Claude Code session in this terminal: docket chief, the
one you talk to; docket scout, which watches your sources; and docket delegate
<id>, which works one action's brief. --resume returns to one.

docket finds the space by walking up from the working directory to
.docket/, or from -C <path>.`

func (a *App) newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "docket",
		Short:         "Docket: a GTD + PARA space of markdown files in git",
		Long:          longHelp,
		Version:       a.version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	pf := root.PersistentFlags()
	pf.StringVarP(&a.dir, "dir", "C", "", "run as if docket was started in this folder")
	pf.StringVar(&a.actor, "actor", space.ActorUser, "who is making the change: user or agent (claude is read as agent)")
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) (err error) {
		a.actor, err = space.ParseActor(a.actor)
		return err
	}
	root.AddCommand(
		a.newInitCommand(),
		a.newUpgradeCommand(),
		a.newCommitCommand(),
		a.newListCommand("today", "Deadlines due soon, started actions, decisions to revisit, and Anytime",
			func(v *space.View) string { return v.TodayList() }),
		a.newUpcomingCommand(),
		a.newListCommand("waiting", "Actions waiting on someone, longest first",
			func(v *space.View) string { return v.Waiting() }),
		a.newReviewCommand(),
		a.newCloseCommand("done", space.StateDone),
		a.newCloseCommand("cancel", space.StateCanceled),
		a.newDeferCommand(),
		a.newChiefCommand(),
		a.newScoutCommand(),
		a.newDelegateCommand(),
		a.newCardsCommand(),
	)
	return root
}

func (a *App) cwd() (string, error) {
	wd, err := a.getwd()
	if err != nil {
		return "", err
	}
	if a.dir != "" {
		if filepath.IsAbs(a.dir) {
			return a.dir, nil
		}
		return filepath.Join(wd, a.dir), nil
	}
	return wd, nil
}

func (a *App) load() (*space.Space, string, error) {
	cwd, err := a.cwd()
	if err != nil {
		return nil, "", err
	}
	root, err := space.Find(cwd)
	if err != nil {
		return nil, "", err
	}
	sp, err := space.Load(root)
	return sp, cwd, err
}

func (a *App) newInitCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "init [dir]",
		Short: "Create a space: a git repo with .docket/, Inbox/, _archive/, Resources/, .gitignore, AGENTS.md and skills",
		Long: `init creates a space in dir (the current folder by default) and commits
it, with the docket skills in .claude/skills/. A file that already exists in
the folder is kept and committed, so init refuses a folder with text that looks
like a secret unless --force, and one with an AGENTS.md of your own; .claude/settings.json gains the keys it lacks, so that Claude
Code opens in focus view, shows no diff for each file a docket command moves,
keeps no memory outside the space, offers files git ignores in its @ picker,
and leaves out its own git instructions. On an existing space, init changes
nothing: use docket upgrade.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := a.cwd()
			if err != nil {
				return err
			}
			if len(args) == 1 {
				if filepath.IsAbs(args[0]) {
					dir = args[0]
				} else {
					dir = filepath.Join(dir, args[0])
				}
			} else if root, err := space.Find(dir); err == nil {
				dir = root // refused below, rather than a space inside a space
			}
			root, err := space.Init(dir, a.actor, a.version, a.force)
			if err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Created a docket space in %s\nNext, in that folder: docket chief. It starts by asking what is on your mind.\n", root)
			return nil
		},
	}
	c.Flags().BoolVar(&a.force, "force", false, "commit files in the folder that look like they hold a secret")
	return c
}

func (a *App) newUpgradeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "upgrade",
		Short: "Bring the space up to the installed docket, commit, and print what changed",
		Long: `upgrade updates the space, not docket itself: install the new docket first,
the way you installed the old one. It rewrites AGENTS.md and the docket
skills (the folders named after them, and those of older versions), adds the
.gitignore lines and .claude/settings.json keys the space lacks, writes
missing scaffold files, moves files from where older versions kept them,
records the version in .docket/version, and commits only those files. The old
versions stay in git history.

It keeps the user's files: .docket/config.toml, .docket/space.md,
.docket/scout.md, their own skills and any setting they made.

Then it prints the changelog for each version the space skipped, with what to
do next; git show on the commit shows it again. docket today says when an
upgrade is due.`,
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
			hash, notes, err := space.Update(root, a.actor, a.version)
			if err != nil {
				return err
			}
			if hash == "" {
				fmt.Fprintln(a.stdout, "The space is already current.")
				return nil
			}
			fmt.Fprintf(a.stdout, "Committed %s: Upgrade space to docket %s\n", hash, strings.TrimPrefix(a.version, "v"))
			if notes != "" {
				fmt.Fprintf(a.stdout, "\n%s", notes)
			}
			return nil
		},
	}
}

func (a *App) commit(sp *space.Space, reason string) error {
	res, err := sp.Commit(space.Commit{Reason: reason, Actor: a.actor, Force: a.force, Today: a.now().Local()})
	for _, f := range res.Fixes {
		fmt.Fprintf(a.stdout, "Assigned %s\n", f)
	}
	if err != nil {
		return err
	}
	if res.Hash == "" {
		fmt.Fprintln(a.stdout, "Nothing to commit.")
		return nil
	}
	fmt.Fprintf(a.stdout, "Committed %s: %s\n", res.Hash, firstLine(reason))
	return nil
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

func (a *App) newCommitCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "commit <reason>",
		Short: "Assign missing IDs, validate the space, refuse secrets, and commit every change",
		Long: `commit checks every tracked file (fields, dates, repeat rules, IDs, where
areas and projects sit) and every [id] link in every markdown file, then
assigns IDs to new items, fills waiting_since, and commits all changes in
the space with the reason and actor in the message. It refuses a reason or
added text that looks like a secret or an identifier (an SSN) unless --force.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, _, err := a.load()
			if err != nil {
				return err
			}
			return a.commit(sp, args[0])
		},
	}
	c.Flags().BoolVar(&a.force, "force", false, "commit text that looks like a secret")
	return c
}

func (a *App) newListCommand(name, short string, render func(*space.View) string) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, _, err := a.load()
			if err != nil {
				return err
			}
			if name == "today" {
				if n := space.VersionNotice(sp.Root, a.version); n != "" {
					fmt.Fprintf(a.stdout, "**%s**\n\n", n)
				}
			}
			_, err = fmt.Fprint(a.stdout, render(space.NewView(sp, a.now())))
			return err
		},
	}
}

func (a *App) newUpcomingCommand() *cobra.Command {
	var all bool
	c := a.newListCommand("upcoming", fmt.Sprintf("Start, deadline and revisit dates in the next %d days, by date; --all for every one", space.UpcomingDays),
		func(v *space.View) string { return v.Upcoming(all) })
	c.Flags().BoolVar(&all, "all", false, "list every future date")
	return c
}

func (a *App) newReviewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "review",
		Short: "The review checks, and a warning if changes are uncommitted",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, _, err := a.load()
			if err != nil {
				return err
			}
			if st, err := space.Git(sp.Root, "", "status", "--porcelain"); err == nil && st != "" {
				fmt.Fprintln(a.stdout, "_Uncommitted changes: run docket commit \"<reason>\" first._")
				fmt.Fprintln(a.stdout)
			}
			last := func(dir string) string {
				d, _ := space.Git(sp.Root, "", "log", "-1", "--format=%cs", "--", dir)
				return d
			}
			_, err = fmt.Fprint(a.stdout, space.NewView(sp, a.now()).Review(last))
			return err
		},
	}
}

func (a *App) newCloseCommand(name, state string) *cobra.Command {
	var reason string
	c := &cobra.Command{
		Use:   name + " <id|path>...",
		Short: map[string]string{"done": "Mark items done, archive them, and start the next repeat; then commit", "cancel": "Mark items canceled and archive them; then commit"}[name],
		Long: `An action or decision moves to _archive/ in its own folder; a project's
folder moves to the top-level _archive/. A project that still holds open
items is refused unless --force. A repeating action marked done gets its
next occurrence at its old path. Then the change is committed. Pending
changes to other files are refused: commit them with their own reason first.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, cwd, err := a.load()
			if err != nil {
				return err
			}
			if errs := sp.Validate(); len(errs) > 0 {
				return fmt.Errorf("nothing changed; fix these first:\n  %s", strings.Join(errs, "\n  "))
			}
			var items []*space.Item
			var titles []string
			for _, ref := range args {
				it, err := sp.Lookup(ref, cwd)
				if err != nil {
					return err
				}
				items = append(items, it)
				titles = append(titles, it.Title)
			}
			if err := a.refusePending(sp, reason, items...); err != nil {
				return err
			}
			lines, err := sp.Close(items, state, a.now().Local(), a.force)
			for _, l := range lines {
				fmt.Fprintln(a.stdout, l)
			}
			if err != nil {
				return err
			}
			if reason == "" {
				reason = name + ": " + strings.Join(titles, ", ")
			}
			return a.reloadAndCommit(sp.Root, reason)
		},
	}
	c.Flags().StringVarP(&reason, "reason", "m", "", "why, for the commit message (default: "+name+": <titles>)")
	c.Flags().BoolVar(&a.force, "force", false, "close a project that still holds open items; commit text that looks like a secret")
	return c
}

// refusePending stops a state command while changes outside its items are
// uncommitted: its commit would carry them under its own reason (ADR 0017).
// It also refuses a secret in the reason or in the items' own pending edits,
// which the commit would refuse only after the change (ADR 0060).
func (a *App) refusePending(sp *space.Space, reason string, items ...*space.Item) error {
	others, err := sp.PendingOutside(items)
	if err != nil {
		return err
	}
	if len(others) == 0 {
		if a.force {
			return nil
		}
		return sp.CheckSecrets(reason)
	}
	return fmt.Errorf("nothing changed; other changes are pending and need their own reason:\n  %s\ncommit them first: docket commit \"<reason>\"", strings.Join(others, "\n  "))
}

func (a *App) reloadAndCommit(root, reason string) error {
	sp, err := space.Load(root)
	if err != nil {
		return err
	}
	return a.commit(sp, reason)
}

func (a *App) newDeferCommand() *cobra.Command {
	var reason string
	c := &cobra.Command{
		Use:   "defer <id|path> <date>",
		Short: "Move an action's start (or a decision's revisit) date and count the deferral; then commit",
		Long: `Dates: YYYY-MM-DD, tomorrow, a weekday (mon, friday: the next one after
today), next-week (next Monday), +3d, +2w, +1m. The date must be after
today and not after the action's deadline.`,
		Args: cobra.ExactArgs(2),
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
			today := a.now().Local()
			date, err := space.ParseDate(args[1], today)
			if err != nil {
				return err
			}
			if date == "" {
				return fmt.Errorf("defer needs a date")
			}
			if err := a.refusePending(sp, reason, it); err != nil {
				return err
			}
			line, err := sp.Defer(it, date, today)
			if err != nil {
				return err
			}
			fmt.Fprintln(a.stdout, line)
			if reason == "" {
				reason = "defer: " + it.Title + " to " + date
			}
			return a.reloadAndCommit(sp.Root, reason)
		},
	}
	c.Flags().StringVarP(&reason, "reason", "m", "", "why, for the commit message")
	return c
}
