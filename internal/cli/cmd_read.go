package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/joshgummersall/docket/internal/store"
	"github.com/joshgummersall/docket/internal/views"
	"github.com/spf13/cobra"
)

func (a *App) snapshot() (*views.Snapshot, error) {
	s, err := a.openStore()
	if err != nil {
		return nil, err
	}
	cfg, err := a.config()
	if err != nil {
		return nil, err
	}
	home, _ := a.home()
	return views.Load(s, a.now(), views.Config{
		Home:               home,
		DeadlineWindowDays: cfg.DeadlineWindowDays,
		StaleProjectDays:   cfg.StaleProjectDays,
		WaitingDays:        cfg.WaitingDays,
		ChronicDeferCount:  cfg.ChronicDeferCount,
	})
}

var viewHelp = map[string]string{
	"inbox":    "Items waiting to be clarified, oldest first",
	"today":    "Deadlines in the next few days and actions whose start date has arrived",
	"upcoming": "Future start dates and deadlines, by date",
	"anytime":  "Next actions: active, started, not waiting or blocked (filter with a tag)",
	"waiting":  "Actions waiting on someone, longest first, and blocked actions",
	"someday":  "Parked items, by area",
	"projects": "Areas with their projects, open actions and resources",
	"logbook":  "Items completed or canceled in the last 30 days",
}

func (a *App) viewCommands() []*cobra.Command {
	var out []*cobra.Command
	for _, name := range views.Names {
		if name == "review" {
			continue
		}
		name := name
		cmd := &cobra.Command{
			Use:   name,
			Short: viewHelp[name],
			Long:  viewHelp[name] + ". Prints the same markdown docket writes to views/" + name + ".md.",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				return a.printView(name, "")
			},
		}
		if name == "anytime" {
			cmd.Use = "anytime [tag]"
			cmd.Args = cobra.MaximumNArgs(1)
			cmd.RunE = func(cmd *cobra.Command, args []string) error {
				tag := ""
				if len(args) == 1 {
					tag = strings.ToLower(strings.TrimPrefix(args[0], "#"))
				}
				return a.printView(name, tag)
			}
		}
		out = append(out, cmd)
	}
	return out
}

func (a *App) printView(name, tag string) error {
	sn, err := a.snapshot()
	if err != nil {
		return err
	}
	md, err := sn.Render(name, tag)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(a.stdout, md)
	return err
}

func (a *App) newReviewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "review",
		Short: "Run the ten weekly review checks",
		Long: `Print the weekly review checks: inbox, projects with no next action,
long waits, deadlines, chronic deferrals, stale projects, decisions due for
review, a Someday sample, each area, and file paths in open items that no
longer exist. Thresholds come from config.toml.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.printView("review", "")
		},
	}
}

func (a *App) newShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show an item in full: fields, body, contents, links, history",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			it, err := s.Get(args[0])
			if err != nil {
				return err
			}
			sn, err := a.snapshot()
			if err != nil {
				return err
			}
			evs, err := s.Events(it.ID)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(a.stdout, sn.Item(sn.ByID[it.ID], evs))
			return err
		},
	}
}

// stopwords are left out of related-item searches.
var stopwords = map[string]bool{
	"about": true, "after": true, "again": true, "from": true, "have": true, "into": true,
	"that": true, "this": true, "with": true, "what": true, "when": true, "where": true,
	"will": true, "your": true, "their": true, "there": true, "then": true, "them": true,
	"call": true, "email": true, "follow": true, "check": true, "make": true, "send": true,
}

var wordRE = regexp.MustCompile(`[\p{L}\p{N}]+`)

func (a *App) newContextCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "context <id>",
		Short: "Everything docket knows that bears on a decision about an item",
		Long: `Print the decision context for one item: its fields and body, where it was
captured, its history (with the reasons given for past changes), its parents
and their other open actions, current notes and decisions, links, others
waiting on the same person, and related items by keyword. Claude's skills
read this before asking the user anything about an item.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			it, err := s.Get(args[0])
			if err != nil {
				return err
			}
			sn, err := a.snapshot()
			if err != nil {
				return err
			}
			var in views.ContextInput
			if in.Events, err = s.Events(it.ID); err != nil {
				return err
			}
			if it.ParentID != "" {
				ids := []string{it.ParentID}
				for _, ch := range sn.Children[it.ParentID] {
					if ch.ID != it.ID {
						ids = append(ids, ch.ID)
					}
				}
				var evs []store.Event
				for _, id := range ids {
					e, err := s.Events(id)
					if err != nil {
						return err
					}
					evs = append(evs, e...)
				}
				sort.Slice(evs, func(i, j int) bool { return evs[i].Seq > evs[j].Seq })
				if len(evs) > 8 {
					evs = evs[:8]
				}
				in.ParentEvents = evs
			}
			var words []string
			for _, w := range wordRE.FindAllString(strings.ToLower(it.Title), -1) {
				if len([]rune(w)) >= 4 && !stopwords[w] {
					words = append(words, w)
				}
			}
			if len(words) > 0 {
				if in.Related, err = s.Search(strings.Join(words, " "), true, 10); err != nil {
					return err
				}
			}
			_, err = fmt.Fprint(a.stdout, sn.Context(sn.ByID[it.ID], in))
			return err
		},
	}
}

func (a *App) newSearchCommand() *cobra.Command {
	var anyWord bool
	var limit int
	cmd := &cobra.Command{
		Use:   "search <words>",
		Short: "Find items by words in their title or body",
		Long: `Keyword search over titles and bodies, open and closed items alike, best
match first. Every word must match unless --any is given. End a word with *
to match a prefix (kitch*).

If file_search_dirs is set in config.toml, search also asks Spotlight
(mdfind) about those folders and lists matching files that no item's body
names yet, under "Unfiled files".`,
		Example: `  docket search dentist
  docket search 'kitchen leak' --any`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			res, err := s.Search(strings.Join(args, " "), anyWord, limit)
			if err != nil {
				return err
			}
			sn, err := a.snapshot()
			if err != nil {
				return err
			}
			files, err := a.unfiledFiles(sn, args, anyWord, limit)
			if err != nil {
				return err
			}
			if len(res) == 0 && len(files) == 0 {
				_, err := fmt.Fprintln(a.stdout, "No matches")
				return err
			}
			for _, r := range res {
				it := sn.ByID[r.ID]
				fmt.Fprintf(a.stdout, "%s · %s\n", strings.TrimPrefix(sn.Line(it, true), "- "), sn.Meta(it))
			}
			if len(files) > 0 {
				if len(res) > 0 {
					fmt.Fprintln(a.stdout)
				}
				fmt.Fprintln(a.stdout, "Unfiled files:")
				for _, f := range files {
					fmt.Fprintf(a.stdout, "- %s\n", f)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&anyWord, "any", false, "match items with any of the words")
	cmd.Flags().IntVar(&limit, "limit", 20, "most results")
	return cmd
}

// unfiledFiles asks Spotlight for files under file_search_dirs that match
// the words and that no item's body names, by absolute or ~/ path
// (ADR 0009). It returns nothing when the setting is empty or mdfind is
// missing, and warns rather than fails when mdfind errors.
func (a *App) unfiledFiles(sn *views.Snapshot, words []string, anyWord bool, limit int) ([]string, error) {
	cfg, err := a.config()
	if err != nil || len(cfg.FileSearchDirs) == 0 {
		return nil, err
	}
	var queries []string
	for _, w := range words {
		if w = strings.TrimSuffix(w, "*"); w != "" {
			queries = append(queries, w)
		}
	}
	if !anyWord {
		queries = []string{strings.Join(queries, " ")}
	}
	home, _ := a.home()
	var out []string
	seen := map[string]bool{}
	for _, q := range queries {
		paths, err := a.mdfind(cfg.FileSearchDirs, q)
		if errors.Is(err, errNoMdfind) {
			return nil, nil
		}
		if err != nil {
			fmt.Fprintf(a.stderr, "warning: Spotlight search: %v\n", err)
			return nil, nil
		}
		for _, p := range paths {
			if seen[p] || mentioned(sn, p, home) {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// mentioned reports whether any item's body names path, as given or with
// the home directory written as ~.
func mentioned(sn *views.Snapshot, path, home string) bool {
	forms := []string{path}
	if home != "" && strings.HasPrefix(path, home+"/") {
		forms = append(forms, "~"+strings.TrimPrefix(path, home))
	}
	for _, it := range sn.Items {
		for _, f := range forms {
			if strings.Contains(it.Body, f) {
				return true
			}
		}
	}
	return false
}

func (a *App) newLogCommand() *cobra.Command {
	var (
		actor, batch string
		limit        int
	)
	cmd := &cobra.Command{
		Use:   "log [id]",
		Short: "Show the history of changes",
		Long: `Show changes newest first, described in GTD terms (completed, deferred,
filed under...), with who made each, why, and its batch for docket undo.
With an id, that item's whole history, oldest first.`,
		Example: `  docket log
  docket log --actor claude
  docket log --by system
  docket log --batch q3k9xz
  docket log k3f9`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			var evs []store.Event
			switch {
			case len(args) == 1:
				it, err := s.Get(args[0])
				if err != nil {
					return err
				}
				evs, err = s.Events(it.ID)
				if err != nil {
					return err
				}
			case batch != "":
				evs, err = s.BatchEvents(batch)
			default:
				// --actor names who makes a change everywhere else; here
				// it filters, like --by.
				if actor == "" && cmd.Flags().Changed("actor") {
					actor = a.actor
				}
				evs, err = s.RecentEvents(actor, limit)
			}
			if err != nil {
				return err
			}
			if len(evs) == 0 {
				_, err := fmt.Fprintln(a.stdout, "No changes")
				return err
			}
			sn, err := a.snapshot()
			if err != nil {
				return err
			}
			for _, e := range evs {
				fmt.Fprintln(a.stdout, sn.DescribeEvent(e, len(args) == 0))
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&actor, "by", "", "only changes by this actor: user, claude or system (--actor works too)")
	f.StringVar(&batch, "batch", "", "only this batch")
	f.IntVar(&limit, "limit", 30, "most changes to show")
	return cmd
}

func (a *App) newRenderCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "render",
		Short: "Rewrite the markdown views and body mirror, and print where they are",
		Long: `docket rewrites its views after every change. Run render to refresh them
when the date changes (Today depends on it), or to find the folder. Views
are in <state>/views/*.md; every item with a body is mirrored read-only to
<state>/bodies/<id>-<slug>.md for reading, grepping or attaching. Change
bodies with docket edit, never in the mirror.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.render(); err != nil {
				return err
			}
			dir, err := a.stateDir()
			if err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Views  %s\nBodies %s\n", filepath.Join(dir, "views"), filepath.Join(dir, "bodies"))
			return nil
		},
	}
}

// render writes every view and the body mirror.
func (a *App) render() error {
	sn, err := a.snapshot()
	if err != nil {
		return err
	}
	dir, err := a.stateDir()
	if err != nil {
		return err
	}
	vdir := filepath.Join(dir, "views")
	if err := os.MkdirAll(vdir, 0o700); err != nil {
		return err
	}
	for _, name := range views.Names {
		md, err := sn.Render(name, "")
		if err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(vdir, name+".md"), md, 0o600); err != nil {
			return err
		}
	}
	return a.mirrorBodies(sn, filepath.Join(dir, "bodies"))
}

var slugRE = regexp.MustCompile(`[^a-z0-9]+`)

func slug(title string) string {
	s := strings.Trim(slugRE.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(s) > 50 {
		s = strings.TrimRight(s[:50], "-")
	}
	if s == "" {
		s = "item"
	}
	return s
}

// mirrorBodies writes each item with a body to <id>-<slug>.md, read-only,
// and removes mirror files for items that no longer have one.
func (a *App) mirrorBodies(sn *views.Snapshot, dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	want := map[string]bool{}
	for i := range sn.Items {
		it := &sn.Items[i]
		if strings.TrimSpace(it.Body) == "" {
			continue
		}
		name := it.ShortID + "-" + slug(it.Title) + ".md"
		want[name] = true
		content := fmt.Sprintf("<!-- docket mirror, read-only. Change with: docket edit %s -->\n# [%s] %s\n\n%s\n\n%s\n",
			it.ShortID, it.ShortID, it.Title, sn.Meta(it), strings.TrimSpace(it.Body))
		path := filepath.Join(dir, name)
		if old, err := os.ReadFile(path); err == nil && string(old) == content {
			continue
		}
		if err := writeAtomic(path, content, 0o444); err != nil {
			return err
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") && !want[e.Name()] {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	return nil
}

// writeAtomic writes through a temporary file and a rename, so a viewer
// that reloads never sees half a file. Renaming over a read-only file
// works because the folder is writable.
func writeAtomic(path, content string, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
