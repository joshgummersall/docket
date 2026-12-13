// Package cli wires the docket cobra commands.
package cli

import (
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

	store *store.Store
}

func NewApp(stdin io.Reader, stdout, stderr io.Writer) *App {
	return &App{
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
		getenv: os.Getenv,
		home:   os.UserHomeDir,
		now:    time.Now,
		getwd:  os.Getwd,
		git:    runGit,
	}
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
	return root.Execute()
}

func (a *App) newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "docket",
		Short:         "Docket: capture, clarify and review your commitments",
		SilenceUsage:  true,
		SilenceErrors: true,
		Long: `docket is a GTD + PARA system kept in a local SQLite database. Every change
is recorded as an event with who made it and why.

  docket capture 'Call plumber about leak'   add to the inbox
  docket inbox                               list what needs clarifying

Items have short IDs ([k3f9]) that never change; pass them to other commands.

The database is $XDG_DATA_HOME/docket/docket.db (~/.local/share/docket/docket.db
when $XDG_DATA_HOME is unset) unless $` + dataDirEnvVar + ` names another folder.
The config is $XDG_CONFIG_HOME/docket/config.toml.`,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(
		a.newInitCommand(),
		a.newCaptureCommand(),
		a.newInboxCommand(),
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

func (a *App) dbPath() (string, error) {
	dir, err := a.dataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "docket.db"), nil
}

// openStore opens the database on first use, so help and version never
// create it.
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
