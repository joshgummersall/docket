package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is config.toml. A key left out keeps its default; an explicit 0
// is kept as 0.
type Config struct {
	DropDir            string `toml:"drop_dir"`
	BackupDir          string `toml:"backup_dir"`
	DeadlineWindowDays int    `toml:"deadline_window_days"`
	StaleProjectDays   int    `toml:"stale_project_days"`
	WaitingDays        int    `toml:"waiting_days"`
	ChronicDeferCount  int    `toml:"chronic_defer_count"`
	// FileSearchDirs are the folders docket search asks Spotlight about.
	FileSearchDirs []string `toml:"file_search_dirs"`
}

func defaults() Config {
	return Config{DeadlineWindowDays: 3, StaleProjectDays: 30, WaitingDays: 7, ChronicDeferCount: 3}
}

// config loads config.toml once. A missing file means all defaults.
func (a *App) config() (Config, error) {
	if a.cfg != nil {
		return *a.cfg, nil
	}
	c := defaults()
	dir, err := a.configDir()
	if err != nil {
		return c, err
	}
	path := filepath.Join(dir, "config.toml")
	if _, err := toml.DecodeFile(path, &c); err != nil && !os.IsNotExist(err) {
		return c, fmt.Errorf("read %s: %w", path, err)
	}
	for _, n := range []int{c.DeadlineWindowDays, c.StaleProjectDays, c.WaitingDays, c.ChronicDeferCount} {
		if n < 0 {
			return c, fmt.Errorf("read %s: thresholds must be 0 or more", path)
		}
	}
	if c.DropDir, err = a.expandHome(c.DropDir); err != nil {
		return c, err
	}
	if c.BackupDir, err = a.expandHome(c.BackupDir); err != nil {
		return c, err
	}
	for i, d := range c.FileSearchDirs {
		if c.FileSearchDirs[i], err = a.expandHome(d); err != nil {
			return c, err
		}
	}
	a.cfg = &c
	return c, nil
}

func (a *App) expandHome(p string) (string, error) {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p, nil
	}
	home, err := a.home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~")), nil
}
