// Package space reads and writes a docket space: a git folder of markdown
// files whose frontmatter says what they are (ADR 0011).
package space

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Kinds of tracked files.
const (
	KindArea     = "area"
	KindProject  = "project"
	KindAction   = "action"
	KindDecision = "decision"
)

// States. A file without state: is active. Areas have no state.
const (
	StateActive   = "active"
	StateSomeday  = "someday"
	StateDone     = "done"
	StateCanceled = "canceled"
)

// Folder and file names with meaning.
const (
	MarkerDir  = ".docket"
	InboxDir   = "Inbox"
	ArchiveDir = "_archive"
	// ResourcesDir holds topics that are not commitments (ADR 0019).
	ResourcesDir = "Resources"
)

// DateLayout is the only date format in frontmatter.
const DateLayout = "2006-01-02"

// Item is a tracked file: one whose frontmatter has kind:.
type Item struct {
	Path  string // slash path relative to the space root
	Title string // the file name, or the folder name for area.md and project.md
	Kind  string
	ID    string
	State string // never empty: missing means active

	Start, Deadline, Revisit string
	WaitingOn, WaitingSince  string
	Repeat, Completed        string
	Deferred                 int
	Tags                     []string
	Project, Area            *Item // nearest enclosing containers
	Archived, InInbox        bool
	fields                   map[string]Value
	order                    []string
	fieldErr                 error
}

// WaitsOnItem returns the ID of the item an action waits on, when its
// waiting_on is a link ([m9eg]) and not a person or session (ADR 0018).
func (it *Item) WaitsOnItem() string {
	if s := it.WaitingOn; len(s) > 2 && s[0] == '[' && s[len(s)-1] == ']' && validID(s[1:len(s)-1]) {
		return s[1 : len(s)-1]
	}
	return ""
}

// Dir is the folder an area or project stands for, or the folder a leaf
// sits in.
func (it *Item) Dir() string { return path.Dir(it.Path) }

// Space is every tracked file in a space, read at one moment.
type Space struct {
	Root  string
	Items []*Item
	ByID  map[string]*Item
	// Plain lists the markdown files without kind:, for link checks.
	Plain []string
	Cfg   Config
}

// Find walks up from dir to the folder holding .docket/, as git finds .git.
func Find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := dir; ; d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, MarkerDir)); err == nil && fi.IsDir() {
			return d, nil
		}
		if filepath.Dir(d) == d {
			return "", fmt.Errorf("not in a docket space (no %s/ in %s or any parent); cd into one, pass -C <path>, or create one with docket init <dir>", MarkerDir, dir)
		}
	}
}

// Load reads every markdown file under root. Files that fail to parse are
// kept with their error, for Validate to report.
func Load(root string) (*Space, error) {
	cfg, err := loadConfig(root)
	if err != nil {
		return nil, err
	}
	sp := &Space{Root: root, ByID: map[string]*Item{}, Cfg: cfg}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, ".") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		it := parseItem(rel, string(b))
		if it == nil {
			sp.Plain = append(sp.Plain, rel)
			return nil
		}
		sp.Items = append(sp.Items, it)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(sp.Items, func(i, j int) bool { return sp.Items[i].Path < sp.Items[j].Path })
	for _, it := range sp.Items {
		if it.ID != "" && sp.ByID[it.ID] == nil {
			sp.ByID[it.ID] = it
		}
	}
	sp.resolveContainers()
	return sp, nil
}

// parseItem returns the item a file holds, or nil for a plain file.
func parseItem(rel, text string) *Item {
	doc := SplitDoc(text)
	if !doc.HasFM {
		return nil
	}
	it := &Item{Path: rel, State: StateActive}
	parts := strings.Split(rel, "/")
	it.InInbox = strings.EqualFold(parts[0], InboxDir) // inbox/ before ADR 0040
	for _, p := range parts[:len(parts)-1] {
		if p == ArchiveDir {
			it.Archived = true
		}
	}
	fields, order, err := doc.Fields()
	if err != nil {
		// Track it only if it plainly meant to be tracked.
		for _, l := range doc.Front {
			if keyOf(l) == "kind" {
				it.fieldErr = err
				it.Title = titleOf(rel)
				return it
			}
		}
		return nil
	}
	kind, ok := fields["kind"]
	if !ok {
		return nil
	}
	it.fields, it.order = fields, order
	it.Kind = kind.S
	it.Title = titleOf(rel)
	str := func(k string) string { return fields[k].S }
	it.ID = str("id")
	if s := str("state"); s != "" {
		it.State = s
	}
	it.Start, it.Deadline, it.Revisit = str("start"), str("deadline"), str("revisit")
	it.WaitingOn, it.WaitingSince = str("waiting_on"), str("waiting_since")
	// waiting_on: [m9eg] unquoted is a YAML list of one; read it as the link (ADR 0018).
	if v := fields["waiting_on"]; v.List && len(v.Items) == 1 && validID(v.Items[0]) {
		it.WaitingOn = "[" + v.Items[0] + "]"
	}
	it.Repeat, it.Completed = str("repeat"), str("completed")
	it.Deferred, _ = strconv.Atoi(str("deferred"))
	if t, ok := fields["tags"]; ok {
		it.Tags = t.Items
		if !t.List && t.S != "" {
			it.Tags = []string{t.S}
		}
	}
	return it
}

func titleOf(rel string) string {
	base := path.Base(rel)
	if base == "area.md" || base == "project.md" {
		if d := path.Dir(rel); d != "." {
			return path.Base(d)
		}
	}
	return strings.TrimSuffix(base, ".md")
}

// resolveContainers links each item to its nearest enclosing project and
// area.
func (sp *Space) resolveContainers() {
	projects, areas := map[string]*Item{}, map[string]*Item{}
	for _, it := range sp.Items {
		switch it.Kind {
		case KindProject:
			projects[it.Dir()] = it
		case KindArea:
			areas[it.Dir()] = it
		}
	}
	for _, it := range sp.Items {
		d := it.Dir()
		if it.Kind == KindProject || it.Kind == KindArea {
			d = path.Dir(d) // a container's own folder does not contain it
		}
		for ; ; d = path.Dir(d) {
			if it.Project == nil && it.Kind != KindArea {
				it.Project = projects[d]
			}
			if it.Area == nil {
				it.Area = areas[d]
			}
			if d == "." || d == "/" {
				break
			}
		}
	}
}

// Lookup finds an item by ID or by path (relative to the space root or to
// the working directory).
func (sp *Space) Lookup(ref, cwd string) (*Item, error) {
	ref = strings.Trim(ref, "[]")
	if it := sp.ByID[ref]; it != nil {
		return it, nil
	}
	cands := []string{ref}
	if abs, err := filepath.Abs(filepath.Join(cwd, ref)); err == nil {
		if rel, err := filepath.Rel(sp.Root, abs); err == nil {
			cands = append(cands, filepath.ToSlash(rel))
		}
	}
	if filepath.IsAbs(ref) {
		if rel, err := filepath.Rel(sp.Root, ref); err == nil {
			cands = append(cands, filepath.ToSlash(rel))
		}
	}
	for _, c := range cands {
		c = path.Clean(c)
		for _, it := range sp.Items {
			// A folder names its area or project.
			if it.Path == c || ((it.Kind == KindProject || it.Kind == KindArea) && it.Dir() == c) {
				return it, nil
			}
		}
	}
	return nil, fmt.Errorf("no item with ID or path %q", ref)
}

// Abs is an item's absolute file path.
func (sp *Space) Abs(it *Item) string { return filepath.Join(sp.Root, filepath.FromSlash(it.Path)) }

// ReadDoc reads an item's file.
func (sp *Space) ReadDoc(it *Item) (Doc, error) {
	b, err := os.ReadFile(sp.Abs(it))
	if err != nil {
		return Doc{}, err
	}
	return SplitDoc(string(b)), nil
}

// WriteDoc writes a doc to a path relative to the root, creating folders.
func (sp *Space) WriteDoc(rel string, d Doc) error {
	p := filepath.Join(sp.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(d.String()), 0o644)
}

// exists reports whether a path relative to the root exists.
func (sp *Space) exists(rel string) bool {
	_, err := os.Stat(filepath.Join(sp.Root, filepath.FromSlash(rel)))
	return !errors.Is(err, fs.ErrNotExist)
}
