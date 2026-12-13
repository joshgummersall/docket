package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/spf13/cobra"
)

// backupName matches the files docket backup writes, and only those, so
// --keep never removes anything else in the folder.
var backupName = regexp.MustCompile(`^docket-\d{8}T\d{6}Z\.db$`)

func (a *App) newBackupCommand() *cobra.Command {
	var keep int
	cmd := &cobra.Command{
		Use:   "backup [dir]",
		Short: "Write a snapshot of the database to a folder",
		Long: `Write a consistent snapshot of the database to dir, or to backup_dir from
config.toml, named by the time in UTC (docket-20261212T030000Z.db).

A snapshot is one self-contained file, safe to keep in a synced folder such
as iCloud Drive. Keep the live database out of synced folders: it is
several files that must change together. To restore, copy a snapshot to the
database path while no docket command runs.

To run it daily, schedule docket backup --keep 60 with your job runner.`,
		Example: `  docket backup
  docket backup ~/Library/Mobile\ Documents/com~apple~CloudDocs/docket-backups --keep 60`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if keep < 0 {
				return errors.New("--keep must be 0 or more")
			}
			cfg, err := a.config()
			if err != nil {
				return err
			}
			dir := cfg.BackupDir
			if len(args) == 1 {
				dir = args[0]
			}
			if dir == "" {
				return errors.New("no backup folder: pass one, or set backup_dir in config.toml")
			}
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			name := "docket-" + a.now().UTC().Format("20060102T150405Z") + ".db"
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", path)
			}
			// Write under a temporary name and rename, so a sync client
			// never uploads a half-written snapshot.
			tmp := filepath.Join(dir, "."+name+".tmp")
			os.Remove(tmp)
			if err := s.Backup(tmp); err != nil {
				os.Remove(tmp)
				return err
			}
			if err := os.Rename(tmp, path); err != nil {
				os.Remove(tmp)
				return err
			}
			fmt.Fprintf(a.stdout, "Wrote %s\n", path)
			if keep == 0 {
				return nil
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return err
			}
			var snaps []string
			for _, e := range entries {
				if backupName.MatchString(e.Name()) {
					snaps = append(snaps, e.Name())
				}
			}
			sort.Strings(snaps)
			for len(snaps) > keep {
				p := filepath.Join(dir, snaps[0])
				if err := os.Remove(p); err != nil {
					return err
				}
				fmt.Fprintf(a.stdout, "Removed %s\n", p)
				snaps = snaps[1:]
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&keep, "keep", 0, "keep only the newest N snapshots (0 keeps all)")
	return cmd
}
