package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is config.toml. Zero values mean the defaults.
type Config struct {
	DropDir            string `toml:"drop_dir"`
	BackupDir          string `toml:"backup_dir"`
	DeadlineWindowDays int    `toml:"deadline_window_days"`
	StaleProjectDays   int    `toml:"stale_project_days"`
	WaitingDays        int    `toml:"waiting_days"`
	ChronicDeferCount  int    `toml:"chronic_defer_count"`
}

func (c *Config) defaults() {
	if c.DeadlineWindowDays == 0 {
		c.DeadlineWindowDays = 3
	}
	if c.StaleProjectDays == 0 {
		c.StaleProjectDays = 30
	}
	if c.WaitingDays == 0 {
		c.WaitingDays = 7
	}
	if c.ChronicDeferCount == 0 {
		c.ChronicDeferCount = 3
	}
}

// config loads config.toml once. A missing file means all defaults.
func (a *App) config() (Config, error) {
	if a.cfg != nil {
		return *a.cfg, nil
	}
	var c Config
	dir, err := a.configDir()
	if err != nil {
		return c, err
	}
	path := filepath.Join(dir, "config.toml")
	if _, err := toml.DecodeFile(path, &c); err != nil && !os.IsNotExist(err) {
		return c, fmt.Errorf("read %s: %w", path, err)
	}
	c.defaults()
	if c.DropDir, err = a.expandHome(c.DropDir); err != nil {
		return c, err
	}
	if c.BackupDir, err = a.expandHome(c.BackupDir); err != nil {
		return c, err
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
