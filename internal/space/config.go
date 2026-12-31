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
	// Name names the space's agent sessions: docket:<name>:chief and
	// docket:<name>:delegate:<id> (ADR 0062). Missing, it is derived from the folder name.
	Name               string `toml:"name"`
	DeadlineWindowDays int    `toml:"deadline_window_days"`
	StaleProjectDays   int    `toml:"stale_project_days"`
	WaitingDays        int    `toml:"waiting_days"`
	ChronicDeferCount  int    `toml:"chronic_defer_count"`
	// ScoutModel is the model docket scout passes to claude
	// (ADR 0027). Empty, Scout uses the user's default model.
	ScoutModel string `toml:"scout_model"`
	// ScoutTools lists the built-in Claude Code tools Scout gets, separated
	// by commas (ADR 0032). Empty, it gets them all. Connectors always stay.
	ScoutTools string `toml:"scout_tools"`
	// ScoutAutocompact is the context size, in tokens, at which Claude Code
	// compacts Scout (ADR 0032). 0, the default (ADR 0043), leaves it to the
	// user's own setting.
	ScoutAutocompact int `toml:"scout_autocompact"`
	// DelegateModel is the model docket delegate passes to claude unless
	// --model names another (ADR 0042). Empty, a delegate uses the user's
	// default model.
	DelegateModel string `toml:"delegate_model"`
	// TriageLaterDays is how far a Later answer in docket cards defers an
	// action (ADR 0045).
	TriageLaterDays int `toml:"triage_later_days"`
	// CardsPort is the port docket cards serves on unless --port names another
	// (ADR 0045). 0, the default, takes any free one.
	CardsPort int `toml:"cards_port"`
	// ReviewDays is how many days pass before Scout and the agenda suggest a
	// review; 0 stops the suggestion. Unset, they read `review:` in
	// .docket/scout.md, as before, and 14 when that is missing too.
	ReviewDays *int `toml:"review_days"`
	// ContextNudge is how many times its starting size a Chief session's
	// context may grow before Chief offers the user a fresh one (ADR 0049).
	ContextNudge float64 `toml:"context_nudge"`
}

// defaultScoutTools is what a pass needs: run commands, read and write its
// own files, load skills and connectors, message Chief, schedule a wake and
// give a big read to a subagent (ADR 0059). A subagent gets no built-in tool
// that is not in this list.
const defaultScoutTools = "Bash,Read,Write,Edit,Skill,ToolSearch,SendMessage,ListAgents,CronCreate,CronDelete,CronList,WebFetch,Agent"

// minAutocompact is the smallest window claude --autocompact accepts.
const minAutocompact = 100000

// DefaultConfig is the settings a space starts with.
func DefaultConfig() Config {
	return Config{DeadlineWindowDays: 3, StaleProjectDays: 30, WaitingDays: 7, ChronicDeferCount: 3, TriageLaterDays: 7, ContextNudge: 2.5,
		ScoutModel: "sonnet", ScoutTools: defaultScoutTools}
}

// configTemplate is the config.toml docket init writes, after nameLine. It
// sets nothing (ADR 0043): each line shows a setting at its default, for the
// user to uncomment and change.
const configTemplate = `# docket settings for this space. Each line below shows a default; uncomment it to change it.
# deadline_window_days = 3       # deadlines this close show in docket today
# stale_project_days   = 30      # docket review: projects untouched this long
# waiting_days         = 7       # docket review: waiting-fors this old
# chronic_defer_count  = 3       # docket review: actions deferred this often
# scout_model          = "sonnet"  # docket scout: a claude --model value; "" for your default model; --model overrides it
# delegate_model       = ""      # docket delegate: a claude --model value; "" for your default model; --model overrides it
# triage_later_days    = 7       # docket cards: how far Later defers an action
# cards_port           = 0       # docket cards: the page's port, such as 47615, so a browser rule can name its address; 0 for any free one; --port overrides it
# review_days          = 14      # Scout and the agenda suggest a review after this many days; 0 for never; unset, review: in .docket/scout.md applies
# context_nudge        = 2.5     # Chief offers a fresh session when its context is this many times its size at the start
# scout_autocompact    = 0       # docket scout: compact its context at this many tokens (100000 or more); 0 for your default
# scout_tools          = "..."   # docket scout: built-in Claude Code tools, separated by commas; "" for all; the default is the few Scout needs
`

// nameLine is config.toml's name setting.
func nameLine(name string) string {
	return "name = \"" + name + "\"   # names this space's agent sessions: " + ChiefSession(name) + ", " + DelegateSession(name, "<id>") + "\n"
}

// ValidModel tells whether m can follow claude --model: a name, never a
// flag. "" means no --model.
func ValidModel(m string) bool { return !strings.HasPrefix(m, "-") }

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

// validName keeps a space's name safe in a shell, a path and a prompt. It has
// no colon, which separates the parts of a session's name.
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
	if !ValidModel(c.ScoutModel) {
		return c, fmt.Errorf("read %s: scout_model %q: want a model name", p, c.ScoutModel)
	}
	if !ValidModel(c.DelegateModel) {
		return c, fmt.Errorf("read %s: delegate_model %q: want a model name", p, c.DelegateModel)
	}
	if strings.HasPrefix(c.ScoutTools, "-") {
		return c, fmt.Errorf("read %s: scout_tools %q: want tool names separated by commas", p, c.ScoutTools)
	}
	if c.ScoutAutocompact != 0 && c.ScoutAutocompact < minAutocompact {
		return c, fmt.Errorf("read %s: scout_autocompact %d: want 0, or %d or more", p, c.ScoutAutocompact, minAutocompact)
	}
	if c.TriageLaterDays < 1 {
		return c, fmt.Errorf("read %s: triage_later_days %d: want 1 or more", p, c.TriageLaterDays)
	}
	if c.CardsPort < 0 || c.CardsPort > 65535 {
		return c, fmt.Errorf("read %s: cards_port %d: want 0 to 65535", p, c.CardsPort)
	}
	if c.ContextNudge <= 1 {
		return c, fmt.Errorf("read %s: context_nudge %v: want more than 1", p, c.ContextNudge)
	}
	if c.ReviewDays != nil && *c.ReviewDays < 0 {
		return c, fmt.Errorf("read %s: review_days %d: want 0 or more", p, *c.ReviewDays)
	}
	for _, n := range []int{c.DeadlineWindowDays, c.StaleProjectDays, c.WaitingDays, c.ChronicDeferCount} {
		if n < 0 {
			return c, fmt.Errorf("read %s: settings must be 0 or more", p)
		}
	}
	return c, nil
}
