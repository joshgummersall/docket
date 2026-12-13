package space

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// allowed lists the frontmatter fields each kind may set, besides kind,
// id and tags, which every kind may set.
var allowed = map[string][]string{
	KindArea:     {},
	KindProject:  {"state", "deadline", "completed"},
	KindAction:   {"state", "start", "deadline", "waiting_on", "waiting_since", "repeat", "completed", "deferred"},
	KindDecision: {"state", "revisit", "completed", "deferred"},
}

// Validate returns every problem in the space, one line each, prefixed with
// the file's path. Missing IDs and waiting_since are not problems: commit
// fills them.
func (sp *Space) Validate() []string {
	var errs []string
	add := func(it *Item, f string, a ...any) {
		errs = append(errs, it.Path+": "+fmt.Sprintf(f, a...))
	}
	dirs := map[string]string{} // container folder -> kind
	for _, it := range sp.Items {
		if it.Kind == KindArea || it.Kind == KindProject {
			dirs[it.Dir()] = it.Kind
		}
	}
	seen := map[string]string{}
	for _, it := range sp.Items {
		if it.fieldErr != nil {
			add(it, "%v", it.fieldErr)
			continue
		}
		fields, ok := allowed[it.Kind]
		if !ok {
			add(it, "kind %q: want area, project, action or decision", it.Kind)
			continue
		}
		for _, k := range it.order {
			if k == "kind" || k == "id" || k == "tags" || contains(fields, k) {
				continue
			}
			add(it, "%s: not a field of kind %s (allowed: %s)", k, it.Kind, strings.Join(append([]string{"kind", "id", "tags"}, fields...), ", "))
		}
		for _, k := range it.order {
			if v := it.fields[k]; v.List && k != "tags" && !(k == "waiting_on" && it.WaitsOnItem() != "") {
				add(it, "%s: must be one value, not a list", k)
			}
		}
		if it.ID != "" {
			if !validID(it.ID) {
				add(it, "id %q: docket assigns IDs; delete the line and commit to get a new one", it.ID)
			} else if other, dup := seen[it.ID]; dup {
				add(it, "id %s is also used by %s; delete one id line (a copied file needs its own ID)", it.ID, other)
			} else {
				seen[it.ID] = it.Path
			}
		}
		for _, k := range []string{"start", "deadline", "revisit", "waiting_since", "completed"} {
			if v := it.fields[k].S; v != "" {
				if _, err := time.Parse(DateLayout, v); err != nil {
					add(it, "%s: %q is not a YYYY-MM-DD date", k, v)
				}
			}
		}
		if it.Start != "" && it.Deadline != "" && it.Start > it.Deadline {
			add(it, "start %s is after deadline %s", it.Start, it.Deadline)
		}
		if it.Repeat != "" {
			if _, err := ParseRepeat(it.Repeat); err != nil {
				add(it, "%v", err)
			}
		}
		if v, ok := it.fields["deferred"]; ok {
			if n, err := strconv.Atoi(v.S); err != nil || n < 0 {
				add(it, "deferred: %q is not a count", v.S)
			}
		}
		if t, ok := it.fields["tags"]; ok && !t.List {
			add(it, "tags: must be a list, like tags: [home, \"@calls\"]")
		}
		if _, ok := it.fields["state"]; ok && it.Kind != KindArea {
			switch it.State {
			case StateActive, StateSomeday:
			case StateDone, StateCanceled:
				if !it.Archived {
					add(it, "state %s outside %s/: run docket %s instead, which archives the file and starts the next repeat",
						it.State, ArchiveDir, strings.TrimSuffix(it.State, "ed"))
				}
			default:
				add(it, "state %q: want active, someday, done or canceled", it.State)
			}
		}
		base := path.Base(it.Path)
		switch it.Kind {
		case KindArea, KindProject:
			if base != it.Kind+".md" {
				add(it, "a %s is a folder with %s.md; move this file to <folder>/%s.md", it.Kind, it.Kind, it.Kind)
			} else if it.Dir() == "." {
				add(it, "a %s is a folder; move %s.md into a folder named for it", it.Kind, it.Kind)
			}
			for d := path.Dir(it.Dir()); d != "."; d = path.Dir(d) {
				if k := dirs[d]; k == KindProject || (k == KindArea && it.Kind == KindArea) {
					add(it, "a %s cannot sit inside a %s (%s)", it.Kind, k, d)
					break
				}
			}
		default:
			if base == "area.md" || base == "project.md" {
				add(it, "%s must have kind: %s", base, strings.TrimSuffix(base, ".md"))
			}
		}
	}
	// Links resolve by ID, wherever the file moved.
	ids := map[string]bool{}
	for _, it := range sp.Items {
		ids[it.ID] = true
	}
	// An action waiting on an item needs an open item to wait on (ADR 0018).
	for _, it := range sp.Items {
		id := it.WaitsOnItem()
		if id == "" || it.Archived {
			continue
		}
		switch blocker := sp.ByID[id]; {
		case blocker == nil:
			add(it, "waiting_on [%s] matches no item; fix the ID", id)
		case blocker == it:
			add(it, "waiting_on [%s] is this item itself", id)
		case blocker.Archived:
			add(it, "waiting_on [%s]: %s is already closed; remove waiting_on", id, blocker.Title)
		}
	}
	files := append([]string(nil), sp.Plain...)
	for _, it := range sp.Items {
		files = append(files, it.Path)
	}
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(sp.Root, filepath.FromSlash(f)))
		if err != nil {
			errs = append(errs, f+": "+err.Error())
			continue
		}
		for _, id := range Links(SplitDoc(string(b)).Body) {
			if !ids[id] {
				errs = append(errs, fmt.Sprintf("%s: link [%s] matches no item; fix the ID, or put it in backticks if it is not a link", f, id))
			}
		}
	}
	return errs
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
