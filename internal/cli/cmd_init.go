package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

const defaultConfig = `# docket config. Paths may start with ~.

# A folder whose files become inbox items on the next run, such as one
# an iOS Shortcut writes to in iCloud Drive. Leave empty to turn off.
drop_dir = ""

# Where docket backup writes snapshots. Keep the live database out
# of synced folders; snapshots are safe to sync.
backup_dir = ""

# Folders docket search also asks Spotlight (mdfind) about, listing matching
# files that no item mentions yet. Leave empty to turn off.
file_search_dirs = []

deadline_window_days = 3   # deadlines this close appear in Today
stale_project_days   = 30  # review flags projects with no event for this long
waiting_days         = 7   # review flags waiting-fors older than this
chronic_defer_count  = 3   # review flags actions deferred this many times
`

func (a *App) newInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create the database and a commented config",
		Long: `Create the database and, if absent, a commented config.toml. Safe to run
again: an existing config is left alone.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := a.openStore(); err != nil {
				return err
			}
			db, _ := a.dbPath()
			fmt.Fprintf(a.stdout, "Database %s\n", db)

			dir, err := a.configDir()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			path := filepath.Join(dir, "config.toml")
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if errors.Is(err, fs.ErrExist) {
				fmt.Fprintf(a.stdout, "Config %s (exists, unchanged)\n", path)
				return nil
			}
			if err != nil {
				return err
			}
			if _, err := f.WriteString(defaultConfig); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Config %s (created)\n", path)
			return nil
		},
	}
}
