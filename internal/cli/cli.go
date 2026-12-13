// Package cli wires the docket cobra commands.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/joshgummersall/docket/internal/store"
	"github.com/spf13/cobra"
)

var version = "dev"

// dataDirEnvVar overrides the data directory (tests, a second instance).
const dataDirEnvVar = "DOCKET_DATA_DIR"

type App struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	getenv func(string) string
	home   func() (string, error)
	now    func() time.Time
	getwd  func() (string, error)
	// git runs git in dir and returns trimmed stdout; replaced in tests.
	git func(dir string, args ...string) (string, error)
	// editor edits a file in place; replaced in tests.
	editor func(path string) error
	// mdfind returns the paths Spotlight finds for query under dirs;
	// replaced in tests.
	mdfind func(dirs []string, query string) ([]string, error)

	actor  string
	reason string
	force  bool

	store *store.Store
	cfg   *Config
	// wrote is set by write commands so views are rendered after them.
	wrote bool
}

func NewApp(stdin io.Reader, stdout, stderr io.Writer) *App {
	a := &App{
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
		getenv: os.Getenv,
		home:   os.UserHomeDir,
		now:    time.Now,
		getwd:  os.Getwd,
		git:    runGit,
		mdfind: runMdfind,
	}
	a.editor = a.runEditor
	return a
}

func Run(args []string, stdout io.Writer) error {
	return NewApp(os.Stdin, stdout, os.Stderr).run(args)
}

func (a *App) run(args []string) error {
	defer a.closeStore()
	root := a.newRootCommand()
	root.SetArgs(args)
	root.SetIn(a.stdin)
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)
	if err := root.Execute(); err != nil {
		return err
	}
	if a.wrote {
		return a.render()
	}
	return nil
}

func (a *App) newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "docket",
		Short:         "Docket: capture, clarify and review your commitments",
		SilenceUsage:  true,
		SilenceErrors: true,
		Long: `docket is a GTD + PARA system kept in a local SQLite database. Every change
is recorded as an event with who made it, why, and a batch ID for undo.

Items have short IDs ([k3f9]) that never change; pass them to other
commands. Kinds: area, project, resource (containers); action, note,
decision (leaves).

  docket capture 'Call plumber about leak'   add to the inbox
  docket inbox                               what needs clarifying
  docket today                               what to do now
  docket review                              the weekly review checks

After every change docket rewrites markdown views (today.md, inbox.md, ...)
in $XDG_STATE_HOME/docket/views; open them in a markdown viewer that reloads.

The database is $XDG_DATA_HOME/docket/docket.db (~/.local/share/docket/docket.db
when $XDG_DATA_HOME is unset) unless $` + dataDirEnvVar + ` names another folder.
The config is $XDG_CONFIG_HOME/docket/config.toml; docket init writes one.`,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	pf := root.PersistentFlags()
	pf.StringVar(&a.actor, "actor", store.ActorUser, "who is making the change: user or claude")
	pf.StringVar(&a.reason, "reason", "", "why, recorded on every event of the change")
	pf.BoolVar(&a.force, "force", false, "skip safety checks: text that looks like a secret, closing a container "+
		"that holds open items, an undo that would overwrite later changes")

	root.AddGroup(
		&cobra.Group{ID: "capture", Title: "Capture and change:"},
		&cobra.Group{ID: "view", Title: "Views:"},
		&cobra.Group{ID: "inspect", Title: "Inspect and search:"},
		&cobra.Group{ID: "admin", Title: "History and admin:"},
	)
	add := func(group string, cmds ...*cobra.Command) {
		for _, c := range cmds {
			c.GroupID = group
			root.AddCommand(c)
		}
	}
	add("capture",
		a.newCaptureCommand(),
		a.newNewCommand(),
		a.newStateCommand("done", "Mark items done", store.StateDone, ""),
		a.newStateCommand("cancel", "Mark items canceled (dropped)", store.StateCanceled, ""),
		a.newStateCommand("archive", "Archive areas, projects or resources", store.StateArchived, ""),
		a.newStateCommand("reopen", "Set items back to open", store.StateOpen, ""),
		a.newStateCommand("someday", "Move items to Someday", "", store.BucketSomeday),
		a.newStateCommand("activate", "Move items to active (out of the inbox or Someday)", "", store.BucketActive),
		a.newDeferCommand(),
		a.newWaitCommand(),
		a.newSetCommand(),
		a.newEditCommand(),
		a.newLinkCommand("link", true),
		a.newLinkCommand("unlink", false),
		a.newApplyCommand(),
	)
	add("view", a.viewCommands()...)
	add("inspect",
		a.newShowCommand(),
		a.newContextCommand(),
		a.newSearchCommand(),
		a.newReviewCommand(),
	)
	add("admin",
		a.newLogCommand(),
		a.newUndoCommand(),
		a.newRenderCommand(),
		a.newBackupCommand(),
		a.newInitCommand(),
		a.newVersionCommand(),
	)
	return root
}

func (a *App) newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CLI version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(a.stdout, "docket %s\n", version)
			return err
		},
	}
}

// meta is the Meta for a write by this invocation.
func (a *App) meta() store.Meta {
	a.wrote = true
	return store.Meta{Actor: a.actor, Reason: a.reason, Now: a.now(), Force: a.force}
}

func (a *App) today() time.Time { return a.now().Local() }

// xdgDir returns $<env>/docket, or ~/<fallback>/docket when the variable
// is unset or relative (the XDG spec says to ignore a relative path).
func (a *App) xdgDir(env string, fallback ...string) (string, error) {
	base := a.getenv(env)
	if !filepath.IsAbs(base) {
		home, err := a.home()
		if err != nil {
			return "", fmt.Errorf("find home dir: %w", err)
		}
		base = filepath.Join(append([]string{home}, fallback...)...)
	}
	return filepath.Join(base, "docket"), nil
}

func (a *App) dataDir() (string, error) {
	if d := a.getenv(dataDirEnvVar); d != "" {
		return d, nil
	}
	return a.xdgDir("XDG_DATA_HOME", ".local", "share")
}

func (a *App) configDir() (string, error) {
	return a.xdgDir("XDG_CONFIG_HOME", ".config")
}

// stateDir holds generated files: views and the body mirror. With
// $DOCKET_DATA_DIR set, it is a subfolder of that, so a second instance
// never overwrites the first one's views.
func (a *App) stateDir() (string, error) {
	if d := a.getenv(dataDirEnvVar); d != "" {
		return filepath.Join(d, "state"), nil
	}
	return a.xdgDir("XDG_STATE_HOME", ".local", "state")
}

func (a *App) dbPath() (string, error) {
	dir, err := a.dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "docket.db"), nil
}

// openStore opens the database on first use, so help and version never
// create it, then ingests the drop folder.
func (a *App) openStore() (*store.Store, error) {
	if a.store != nil {
		return a.store, nil
	}
	path, err := a.dbPath()
	if err != nil {
		return nil, err
	}
	s, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	a.store = s
	if err := a.ingestDrop(); err != nil {
		fmt.Fprintf(a.stderr, "warning: drop folder: %v\n", err)
	}
	return s, nil
}

func (a *App) closeStore() {
	if a.store != nil {
		a.store.Close()
		a.store = nil
	}
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// errNoMdfind means Spotlight is not available on this machine.
var errNoMdfind = errors.New("mdfind not found")

func runMdfind(dirs []string, query string) ([]string, error) {
	bin, err := exec.LookPath("mdfind")
	if err != nil {
		return nil, errNoMdfind
	}
	var args []string
	for _, d := range dirs {
		args = append(args, "-onlyin", d)
	}
	out, err := exec.Command(bin, append(args, query)...).Output()
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, l := range strings.Split(string(out), "\n") {
		if l != "" {
			paths = append(paths, l)
		}
	}
	return paths, nil
}

func (a *App) runEditor(path string) error {
	ed := a.getenv("VISUAL")
	if ed == "" {
		ed = a.getenv("EDITOR")
	}
	if ed == "" {
		ed = "vi"
	}
	// Like git, run $EDITOR through the shell: it often holds arguments
	// ("code --wait"). The path is passed as $1, never spliced into the
	// command text.
	cmd := exec.Command("sh", "-c", ed+` "$1"`, "sh", path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// line formats an item for lists: [k3f9] Title.
func line(it store.Item) string {
	return fmt.Sprintf("[%s] %s", it.ShortID, it.Title)
}

// printResults reports a write: one line per item, then the batch for undo.
func (a *App) printResults(verb string, res []store.Result, batch string) {
	any := false
	for _, r := range res {
		if !r.Changed {
			fmt.Fprintf(a.stdout, "Unchanged %s\n", line(r.Item))
			continue
		}
		any = true
		v := verb
		if r.Verb != "" {
			v = r.Verb
		}
		fmt.Fprintf(a.stdout, "%s %s\n", v, line(r.Item))
		if v == "Next repeat" && r.Item.StartDate != "" {
			fmt.Fprintf(a.stdout, "  starts %s\n", r.Item.StartDate)
		}
	}
	if any {
		fmt.Fprintf(a.stdout, "(batch %s: docket undo %s)\n", batch, batch)
	}
}
