package space

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config is .docket/config.toml. A key left out keeps its default.
type Config struct {
	DeadlineWindowDays int `toml:"deadline_window_days"`
	StaleProjectDays   int `toml:"stale_project_days"`
	WaitingDays        int `toml:"waiting_days"`
	ChronicDeferCount  int `toml:"chronic_defer_count"`
}

// DefaultConfig is the settings a space starts with.
func DefaultConfig() Config {
	return Config{DeadlineWindowDays: 3, StaleProjectDays: 30, WaitingDays: 7, ChronicDeferCount: 3}
}

// configTemplate is the config.toml docket init writes.
const configTemplate = `# docket settings for this space. Delete a line to use its default.
deadline_window_days = 3   # deadlines this close show in docket today
stale_project_days   = 30  # docket review: projects untouched this long
waiting_days         = 7   # docket review: waiting-fors this old
chronic_defer_count  = 3   # docket review: actions deferred this often
`

func loadConfig(root string) (Config, error) {
	c := DefaultConfig()
	p := filepath.Join(root, MarkerDir, "config.toml")
	if _, err := toml.DecodeFile(p, &c); err != nil && !os.IsNotExist(err) {
		return c, fmt.Errorf("read %s: %w", p, err)
	}
	for _, n := range []int{c.DeadlineWindowDays, c.StaleProjectDays, c.WaitingDays, c.ChronicDeferCount} {
		if n < 0 {
			return c, fmt.Errorf("read %s: settings must be 0 or more", p)
		}
	}
	return c, nil
}
