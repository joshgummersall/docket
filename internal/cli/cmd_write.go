package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshgummersall/docket/internal/store"
	"github.com/spf13/cobra"
)

func (a *App) newCaptureCommand() *cobra.Command {
	var (
		kind, via, url, note string
		tags                 []string
	)
	cmd := &cobra.Command{
		Use:   "capture <text>|-",
		Short: "Add something to the inbox",
		Long: `Add an item to the inbox without deciding what it is. With -, read stdin:
the first line is the title and the rest is the body.

docket records where the capture came from: the working directory, its git
repo and branch, and --via, --url and --note when given.

Output: "Captured [<short id>] <title>".`,
		Example: `  docket capture 'Call plumber about kitchen leak'
  docket capture 'Renew passport' --tag @errands
  pbpaste | docket capture - --url https://example.com/article
  docket capture 'Follow up on review' --actor claude --via claude --note 'was fixing search'`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, body := args[0], ""
			if title == "-" {
				b, err := io.ReadAll(a.stdin)
				if err != nil {
					return err
				}
				title, body = splitTitle(string(b))
			}
			if err := checkSecrets(a.force, title, body, note); err != nil {
				return err
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			src := a.source()
			src.Via, src.URL, src.Note = via, url, note
			it, err := s.CaptureItem(store.Capture{
				Kind: kind, Title: title, Body: body, Tags: tags, Source: src,
			}, a.meta())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(a.stdout, "Captured %s\n", line(it))
			return err
		},
	}
	f := cmd.Flags()
	f.StringVar(&kind, "kind", store.KindAction, "action, note or decision")
	f.StringSliceVar(&tags, "tag", nil, "tag to add, such as @calls (repeatable)")
	f.StringVar(&via, "via", "cli", "capture surface: cli, claude, drop, alfred")
	f.StringVar(&url, "url", "", "URL the capture came from")
	f.StringVar(&note, "note", "", "what you were doing, to recall the context later")
	return cmd
}

// splitTitle splits text into its first non-empty line and the rest.
func splitTitle(text string) (string, string) {
	title, body, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(title), strings.TrimSpace(body)
}

// source fills in the working directory and its git repo and branch.
// Failures leave fields empty: a capture never fails for want of context.
func (a *App) source() store.Source {
	var src store.Source
	cwd, err := a.getwd()
	if err != nil {
		return src
	}
	src.Cwd = cwd
	if repo, err := a.git(cwd, "rev-parse", "--show-toplevel"); err == nil {
		src.Repo = repo
		if branch, err := a.git(cwd, "branch", "--show-current"); err == nil {
			src.Branch = branch
		}
	}
	return src
}

// ingestDrop turns each file in the drop folder into an inbox item, then
// moves the file into .ingested/ there. A text file becomes an item from
// its text; any other file (PDF, image) becomes an item titled with its
// name whose body and source record its path under .ingested/ (ADR 0009).
// Hidden files (including iCloud's not-yet-downloaded placeholders) are
// skipped.
func (a *App) ingestDrop() error {
	cfg, err := a.config()
	if err != nil || cfg.DropDir == "" {
		return err
	}
	entries, err := os.ReadDir(cfg.DropDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dropDir, err := filepath.Abs(cfg.DropDir)
	if err != nil {
		return err
	}
	done := filepath.Join(dropDir, ".ingested")
	n := 0
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || strings.HasPrefix(name, ".") {
			continue
		}
		// Claim the file by moving it out of the drop folder before
		// capturing it. The rename is atomic, so when two docket processes
		// race, one wins and the other sees it gone. If capturing fails,
		// the file goes back for the next run.
		path := filepath.Join(dropDir, name)
		if err := os.MkdirAll(done, 0o700); err != nil {
			return err
		}
		claimed := filepath.Join(done, a.now().UTC().Format("20060102T150405Z")+"-"+name)
		if err := os.Rename(path, claimed); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		c, err := dropCapture(name, claimed)
		if err != nil {
			os.Rename(claimed, path)
			return err
		}
		m := store.Meta{Actor: store.ActorUser, Reason: "drop folder", Now: a.now()}
		if _, err := a.store.CaptureItem(c, m); err != nil {
			os.Rename(claimed, path)
			return fmt.Errorf("%s: %w", name, err)
		}
		n++
	}
	if n > 0 {
		a.wrote = true
		fmt.Fprintf(a.stderr, "Captured %d item(s) from the drop folder\n", n)
	}
	return nil
}

// dropCapture builds the capture for a drop file named name, now at
// claimed. Only .txt, .md and extensionless files are read as text.
func dropCapture(name, claimed string) (store.Capture, error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", "":
		b, err := os.ReadFile(claimed)
		if err != nil {
			return store.Capture{}, err
		}
		title, body := splitTitle(string(b))
		if title == "" {
			title = strings.TrimSuffix(name, filepath.Ext(name))
		}
		return store.Capture{Title: title, Body: body, Source: store.Source{Via: "drop", File: name}}, nil
	}
	return store.Capture{
		Title:  name,
		Body:   "File: `" + claimed + "`",
		Source: store.Source{Via: "drop", File: claimed},
	}, nil
}

func (a *App) newNewCommand() *cobra.Command {
	var (
		parent, start, deadline, body, heading, repeat, waiting string
		tags                                                    []string
		someday                                                 bool
	)
	cmd := &cobra.Command{
		Use:   "new <kind> <title>",
		Short: "Create an item directly, outside the inbox",
		Long: `Create an area, project, resource, action, note or decision that is already
clarified, so it skips the inbox. Use capture when you have not decided
what something is yet.

Parents: projects and resources go under an area; actions, notes and
decisions go under any area, project or resource.

` + dateHelp,
		Example: `  docket new area Home
  docket new project 'Kitchen repair' --parent h0me --deadline 2027-01-15
  docket new action 'Call Ace Plumbing' --parent k1tc --tag @calls --start tomorrow
  docket new action 'Water plants' --repeat 'every 5 days from completion' --start today`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkSecrets(a.force, args[1], body); err != nil {
				return err
			}
			set := map[string]string{}
			if parent != "" {
				set["parent_id"] = parent
			}
			for name, v := range map[string]string{"start_date": start, "deadline": deadline} {
				if v == "" {
					continue
				}
				d, err := parseDate(v, a.today())
				if err != nil {
					return err
				}
				set[name] = d
			}
			for name, v := range map[string]string{"heading": heading, "repeat_rule": repeat, "waiting_on": waiting} {
				if v != "" {
					set[name] = v
				}
			}
			bucket := store.BucketActive
			if someday {
				bucket = store.BucketSomeday
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			it, batch, err := s.CreateItem(store.Create{Kind: args[0], Title: args[1], Body: body,
				Bucket: bucket, Set: set, Tags: tags}, a.meta())
			if err != nil {
				return err
			}
			a.printResults("Created", []store.Result{{Item: it, Changed: true}}, batch)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&parent, "parent", "", "parent area, project or resource")
	f.StringVar(&start, "start", "", "start date: hidden until then")
	f.StringVar(&deadline, "deadline", "", "deadline")
	f.StringVar(&body, "body", "", "markdown body")
	f.StringVar(&heading, "heading", "", "heading within the project")
	f.StringVar(&repeat, "repeat", "", `repeat rule, such as "every 2 weeks" or "every 5 days from completion"`)
	f.StringVar(&waiting, "waiting", "", "person this action is waiting on")
	f.StringSliceVar(&tags, "tag", nil, "tag to add (repeatable)")
	f.BoolVar(&someday, "someday", false, "put it in Someday")
	return cmd
}

// newStateCommand makes done, cancel, someday and the like: one field set
// on each item named.
func (a *App) newStateCommand(name, short, state, bucket string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id>...",
		Short: short,
		Long: short + `, in one batch.

Completing a repeating action creates its next instance.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			set := map[string]string{}
			if state != "" {
				set["state"] = state
			}
			if bucket != "" {
				set["bucket"] = bucket
			}
			return a.update(strings.ToUpper(name[:1])+name[1:], args, store.Patch{Set: set})
		},
	}
}

func (a *App) update(verb string, refs []string, p store.Patch) error {
	s, err := a.openStore()
	if err != nil {
		return err
	}
	res, batch, err := s.Update(refs, p, a.meta())
	if err != nil {
		return err
	}
	a.printResults(verb, res, batch)
	return nil
}

func (a *App) newDeferCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "defer <id>... <date>",
		Short: "Hide items until a start date",
		Long: `Set the start date of each item: it leaves Today and Anytime and shows in
Upcoming until then. Items in the inbox become active.

` + dateHelp,
		Example: `  docket defer k3f9 friday
  docket defer k3f9 a8b2 +2w`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := parseDate(args[len(args)-1], a.today())
			if err != nil {
				return err
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			// One batch: set the date, and move inbox items to active. Someday
			// items stay in Someday.
			var changes []store.Change
			for _, ref := range args[:len(args)-1] {
				it, err := s.Get(ref)
				if err != nil {
					return err
				}
				set := map[string]string{"start_date": d}
				if it.Bucket == store.BucketInbox {
					set["bucket"] = store.BucketActive
				}
				changes = append(changes, store.Change{Op: "update", Item: it.ID, Create: store.Create{Set: set}})
			}
			res, batch, err := s.Apply(changes, a.meta())
			if err != nil {
				return err
			}
			for i := range res {
				if res[i].Verb == "Updated" {
					res[i].Verb = "" // say Deferred
				}
			}
			a.printResults("Deferred", res, batch)
			return nil
		},
	}
}

func (a *App) newWaitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "wait <id> <person>",
		Short: "Mark an action as waiting on someone",
		Long: `Set who an action is waiting on; the review flags it once it has waited
longer than waiting_days. Pass "none" as the person to clear it.`,
		Example: `  docket wait k3f9 'Dana'
  docket wait k3f9 none`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			who := args[1]
			if strings.EqualFold(who, "none") {
				who = ""
			}
			set := map[string]string{"waiting_on": who}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			it, err := s.Get(args[0])
			if err != nil {
				return err
			}
			if it.Bucket == store.BucketInbox && who != "" {
				set["bucket"] = store.BucketActive
			}
			return a.update("Waiting", []string{args[0]}, store.Patch{Set: set})
		},
	}
}

// setAliases are friendly names for columns in docket set.
var setAliases = map[string]string{
	"parent": "parent_id", "start": "start_date", "waiting": "waiting_on", "repeat": "repeat_rule",
}

func (a *App) newSetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set <id> <field=value|tag=x|untag=x|+tag>...",
		Short: "Change fields of an item",
		Long: `Change any field of an item in one batch. An empty value clears the field.

Fields: title, parent, bucket (inbox, active, someday), state (open, done,
canceled, archived), start, deadline, waiting, heading, repeat. tag=x (or
+x) adds a tag and untag=x removes one. Use docket edit for the body.

` + dateHelp,
		Example: `  docket set k3f9 parent=k1tc deadline=fri +@calls
  docket set k3f9 start= untag=@home
  docket set k3f9 repeat='every 2 weeks'`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := store.Patch{Set: map[string]string{}}
			for _, arg := range args[1:] {
				if strings.HasPrefix(arg, "+") {
					p.TagsAdd = append(p.TagsAdd, arg[1:])
					continue
				}
				k, v, ok := strings.Cut(arg, "=")
				if !ok {
					return fmt.Errorf("%q: want field=value, tag=x, untag=x or +tag", arg)
				}
				switch k {
				case "tag":
					p.TagsAdd = append(p.TagsAdd, v)
					continue
				case "untag":
					p.TagsRemove = append(p.TagsRemove, v)
					continue
				}
				if alias, ok := setAliases[k]; ok {
					k = alias
				}
				if k == "body" {
					return errors.New("use docket edit to change the body")
				}
				if k == "start_date" || k == "deadline" {
					d, err := parseDate(v, a.today())
					if err != nil {
						return err
					}
					v = d
				}
				p.Set[k] = v
			}
			if err := checkSecrets(a.force, p.Set["title"]); err != nil {
				return err
			}
			return a.update("Updated", args[:1], p)
		},
	}
}

func (a *App) newEditCommand() *cobra.Command {
	var (
		body, find, replace, title string
	)
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit an item's body (and title)",
		Long: `Edit an item's markdown body. With no flags, open it in $VISUAL or $EDITOR.

  --body TEXT            replace the whole body (- reads stdin)
  --find OLD --replace NEW
                         replace text that occurs exactly once
  --title TEXT           change the title too

Every edit stores the full new body in the history.`,
		Example: `  docket edit k3f9
  docket edit k3f9 --body - < notes.md
  docket edit k3f9 --find 'Dr. Lee' --replace 'Dr. Park'`,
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
			set := map[string]string{}
			if title != "" {
				set["title"] = title
			}
			bodyFlag := cmd.Flags().Changed("body")
			switch {
			case bodyFlag && find != "":
				return errors.New("use --body or --find, not both")
			case bodyFlag:
				if body == "-" {
					b, err := io.ReadAll(a.stdin)
					if err != nil {
						return err
					}
					body = string(b)
				}
				set["body"] = body
			case find != "":
				if n := strings.Count(it.Body, find); n != 1 {
					return fmt.Errorf("--find text occurs %d times in the body; it must occur exactly once", n)
				}
				set["body"] = strings.Replace(it.Body, find, replace, 1)
			case title == "":
				edited, err := a.editInEditor(it)
				if err != nil {
					return err
				}
				set["body"] = edited
			}
			if err := checkSecrets(a.force, set["title"], set["body"]); err != nil {
				return err
			}
			return a.update("Edited", args, store.Patch{Set: set})
		},
	}
	f := cmd.Flags()
	f.StringVar(&body, "body", "", "new body; - reads stdin")
	f.StringVar(&find, "find", "", "text to replace; must occur exactly once")
	f.StringVar(&replace, "replace", "", "replacement for --find")
	f.StringVar(&title, "title", "", "new title")
	return cmd
}

func (a *App) editInEditor(it store.Item) (string, error) {
	f, err := os.CreateTemp("", "docket-"+it.ShortID+"-*.md")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(it.Body); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := a.editor(f.Name()); err != nil {
		return "", fmt.Errorf("editor: %w", err)
	}
	b, err := os.ReadFile(f.Name())
	return string(b), err
}

func (a *App) newLinkCommand(name string, add bool) *cobra.Command {
	verb := "Linked"
	short := "Link two items"
	if !add {
		verb, short = "Unlinked", "Remove a link between two items"
	}
	return &cobra.Command{
		Use:   name + " <from> <relation> <to>",
		Short: short,
		Long: short + `. Relations:

  supersedes   <from> replaces <to> (same kind: a newer note or decision)
  blocked_by   <from> cannot start until <to> is done
  relates_to   a plain connection`,
		Example: "  docket " + name + " n3w1 supersedes 0ld1",
		Args:    cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			changed, batch, err := s.SetLink(args[0], args[1], args[2], add, a.meta())
			if err != nil {
				return err
			}
			from, _ := s.Get(args[0])
			to, _ := s.Get(args[2])
			if !changed {
				fmt.Fprintf(a.stdout, "Unchanged: %s %s %s\n", line(from), args[1], line(to))
				return nil
			}
			fmt.Fprintf(a.stdout, "%s %s %s %s\n(batch %s: docket undo %s)\n", verb, line(from), args[1], line(to), batch, batch)
			return nil
		},
	}
}

// applyFile is the input of docket apply.
type applyFile struct {
	Reason  string         `json:"reason"`
	Changes []store.Change `json:"changes"`
}

func (a *App) newApplyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "apply <file>|-",
		Short: "Apply a batch of changes atomically (how Claude writes approved proposals)",
		Long: `Apply a JSON batch of changes in one transaction: all succeed or none do.
This is how Claude applies a proposal after the user approves it.

  {
    "reason": "clarify inbox",
    "changes": [
      {"op": "create", "ref": "$kitchen", "kind": "project", "title": "Kitchen repair",
       "set": {"parent_id": "h0me", "deadline": "2027-01-15"}},
      {"op": "update", "item": "k3f9", "reason": "user: Ace quoted lowest",
       "set": {"title": "Call Ace Plumbing", "bucket": "active", "parent_id": "$kitchen"},
       "tags_add": ["@calls"]},
      {"op": "update", "item": "x9z2", "set": {"state": "canceled"}},
      {"op": "link", "from": "n3w1", "relation": "supersedes", "to": "0ld1"}
    ]
  }

create takes kind, title, body, bucket (default active, as with docket new;
use capture or "bucket": "inbox" for unclarified items), set and tags. update takes item, set, tags_add and tags_remove.
set keys are columns: title, body, parent_id, bucket, state, start_date,
deadline (YYYY-MM-DD), waiting_on, heading, repeat_rule. An empty value
clears. "$name" refers to an item created earlier in the batch. A change's
reason overrides the batch reason for its events.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var r io.Reader = a.stdin
			if args[0] != "-" {
				f, err := os.Open(args[0])
				if err != nil {
					return err
				}
				defer f.Close()
				r = f
			}
			var in applyFile
			dec := json.NewDecoder(r)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&in); err != nil {
				return fmt.Errorf("read batch: %w", err)
			}
			if len(in.Changes) == 0 {
				return errors.New("batch has no changes")
			}
			for _, c := range in.Changes {
				if err := checkSecrets(a.force, c.Title, c.Body, c.Set["body"], c.Set["title"]); err != nil {
					return err
				}
			}
			m := a.meta()
			if in.Reason != "" && m.Reason == "" {
				m.Reason = in.Reason
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			res, batch, err := s.Apply(in.Changes, m)
			if err != nil {
				return err
			}
			a.printResults("Applied", res, batch)
			return nil
		},
	}
}

func (a *App) newUndoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "undo <batch>",
		Short: "Reverse every change in a batch",
		Long: `Reverse a batch as a new batch: fields are set back, created items are
canceled (containers archived), and links are restored or removed. Every
write prints its batch ID; docket log shows them too.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			batch, n, err := s.Undo(args[0], a.meta())
			if err != nil {
				return err
			}
			fmt.Fprintf(a.stdout, "Reversed %d change(s) from batch %s (batch %s: docket undo %s)\n", n, args[0], batch, batch)
			return nil
		},
	}
}
