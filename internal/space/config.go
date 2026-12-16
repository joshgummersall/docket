package space

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is .docket/config.toml. A key left out keeps its default.
type Config struct {
	// Name names the space's agent sessions: <name>-chief and <name>-delegate-<id>
	// (ADR 0012). Missing, it is derived from the folder name.
	Name               string `toml:"name"`
	DeadlineWindowDays int    `toml:"deadline_window_days"`
	StaleProjectDays   int    `toml:"stale_project_days"`
	WaitingDays        int    `toml:"waiting_days"`
	ChronicDeferCount  int    `toml:"chronic_defer_count"`
	// ScoutModel is the model docket start --scout passes to claude
	// (ADR 0027). Empty, Scout uses the user's default model.
	ScoutModel string `toml:"scout_model"`
	// ScoutTools lists the built-in Claude Code tools Scout gets, separated
	// by commas (ADR 0032). Empty, it gets them all. Connectors always stay.
	ScoutTools string `toml:"scout_tools"`
	// ScoutAutocompact is the context size, in tokens, at which Claude Code
	// compacts Scout (ADR 0032). 0 leaves it to the user's own setting.
	ScoutAutocompact int `toml:"scout_autocompact"`
}

// defaultScoutTools is what a pass needs: run commands, read and write its
// own files, load skills and connectors, message Chief and schedule a wake.
const defaultScoutTools = "Bash,Read,Write,Edit,Skill,ToolSearch,SendMessage,ListAgents,CronCreate,CronDelete,CronList,WebFetch"

// minAutocompact is the smallest window claude --autocompact accepts.
const minAutocompact = 100000

// DefaultConfig is the settings a space starts with.
func DefaultConfig() Config {
	return Config{DeadlineWindowDays: 3, StaleProjectDays: 30, WaitingDays: 7, ChronicDeferCount: 3,
		ScoutModel: "sonnet", ScoutTools: defaultScoutTools, ScoutAutocompact: minAutocompact}
}

// configTemplate is the config.toml docket init writes, after nameLine.
const configTemplate = `# docket settings for this space. Delete a line to use its default.
deadline_window_days = 3   # deadlines this close show in docket today
stale_project_days   = 30  # docket review: projects untouched this long
waiting_days         = 7   # docket review: waiting-fors this old
chronic_defer_count  = 3   # docket review: actions deferred this often
scout_model          = "sonnet"  # docket start --scout: a claude --model value; "" for your default model
scout_autocompact    = 100000    # docket start --scout: compact its context at this many tokens (100000 or more); 0 for your default
# scout_tools = ""  # docket start --scout: built-in Claude Code tools, separated by commas; "" for all; without this line, the few Scout needs
`

// nameLine is config.toml's name setting.
func nameLine(name string) string {
	return "name = \"" + name + "\"   # names this space's agent sessions: " + name + "-chief, " + name + "-delegate-<id>\n"
}

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

// validName keeps a session name safe in a shell and in a prompt.
var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// DerivedName is the space folder's name in lower case, with any run of
// other characters made one hyphen.
func DerivedName(root string) string {
	n := strings.Trim(nonName.ReplaceAllString(strings.ToLower(filepath.Base(root)), "-"), "-")
	if n == "" {
		return "docket"
	}
	return n
}

// LoadConfig reads .docket/config.toml.
func LoadConfig(root string) (Config, error) { return loadConfig(root) }

func loadConfig(root string) (Config, error) {
	c := DefaultConfig()
	p := filepath.Join(root, MarkerDir, "config.toml")
	if _, err := toml.DecodeFile(p, &c); err != nil && !os.IsNotExist(err) {
		return c, fmt.Errorf("read %s: %w", p, err)
	}
	if c.Name == "" {
		c.Name = DerivedName(root)
	} else if !validName.MatchString(c.Name) {
		return c, fmt.Errorf("read %s: name %q: use letters, digits, '.', '_' and '-', starting with a letter or digit", p, c.Name)
	}
	if strings.HasPrefix(c.ScoutModel, "-") {
		return c, fmt.Errorf("read %s: scout_model %q: want a model name", p, c.ScoutModel)
	}
	if strings.HasPrefix(c.ScoutTools, "-") {
		return c, fmt.Errorf("read %s: scout_tools %q: want tool names separated by commas", p, c.ScoutTools)
	}
	if c.ScoutAutocompact != 0 && c.ScoutAutocompact < minAutocompact {
		return c, fmt.Errorf("read %s: scout_autocompact %d: want 0, or %d or more", p, c.ScoutAutocompact, minAutocompact)
	}
	for _, n := range []int{c.DeadlineWindowDays, c.StaleProjectDays, c.WaitingDays, c.ChronicDeferCount} {
		if n < 0 {
			return c, fmt.Errorf("read %s: settings must be 0 or more", p)
		}
	}
	return c, nil
}
