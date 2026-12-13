package space

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Close marks items done or canceled and archives them: an action or
// decision moves to _archive/ in its own folder, a project's folder moves
// to the top-level _archive/. A repeating action marked done starts its
// next occurrence at the old path. It returns one line per change. It does
// not commit.
func (sp *Space) Close(items []*Item, state string, today time.Time, force bool) ([]string, error) {
	for _, it := range items {
		switch {
		case it.Kind == KindArea:
			return nil, fmt.Errorf("[%s] %s is an area: areas have no end. To retire one, move its folder into %s/ and commit", it.ID, it.Title, ArchiveDir)
		case it.Archived:
			return nil, fmt.Errorf("%s is already in %s/", it.Path, ArchiveDir)
		case it.InInbox:
			return nil, fmt.Errorf("%s is in %s/: file it first, or delete it", it.Path, InboxDir)
		case it.Kind == KindProject && !force:
			if open := sp.openIn(it); len(open) > 0 {
				return nil, fmt.Errorf("[%s] %s still holds %d open item(s), such as %s. Close or move them first, or pass --force to archive them with it",
					it.ID, it.Title, len(open), open[0].Path)
			}
		}
	}
	out, err := sp.release(items, state)
	if err != nil {
		return out, err
	}
	date := today.Format(DateLayout)
	for _, it := range items {
		doc, err := sp.ReadDoc(it)
		if err != nil {
			return out, err
		}
		next := doc
		next.Front = append([]string(nil), doc.Front...)
		doc.Set("state", state)
		doc.Set("completed", date)
		if err := sp.WriteDoc(it.Path, doc); err != nil {
			return out, err
		}
		from, to := it.Path, ""
		if it.Kind == KindProject {
			from = it.Dir()
			to = sp.free(path.Join(ArchiveDir, path.Base(from)), it.ID)
		} else {
			to = sp.free(path.Join(it.Dir(), ArchiveDir, path.Base(from)), it.ID)
		}
		if err := sp.move(from, to); err != nil {
			return out, err
		}
		out = append(out, fmt.Sprintf("%s [%s] %s → %s", map[string]string{StateDone: "Done", StateCanceled: "Canceled"}[state], it.ID, it.Title, to))
		if state == StateDone && it.Kind == KindAction && it.Repeat != "" {
			line, err := sp.repeat(it, next, today)
			if err != nil {
				return out, err
			}
			out = append(out, line)
		}
	}
	return out, nil
}

// release clears waiting_on on the open actions that wait on the items
// being closed, so they become next actions (ADR 0018). It returns one line
// per action released.
func (sp *Space) release(items []*Item, state string) ([]string, error) {
	closing := map[string]bool{}
	for _, it := range items {
		if it.ID != "" {
			closing[it.ID] = true
		}
	}
	var out []string
	for _, it := range sp.Items {
		id := it.WaitsOnItem()
		if !closing[id] || it.Archived || closing[it.ID] {
			continue
		}
		doc, err := sp.ReadDoc(it)
		if err != nil {
			return out, err
		}
		doc.Delete("waiting_on")
		doc.Delete("waiting_since")
		if err := sp.WriteDoc(it.Path, doc); err != nil {
			return out, err
		}
		if state == StateDone {
			out = append(out, fmt.Sprintf("Now a next action: [%s] %s (was waiting on [%s])", it.ID, it.Title, id))
		} else {
			out = append(out, fmt.Sprintf("No longer waits on canceled [%s]: [%s] %s; check it still applies", id, it.ID, it.Title))
		}
	}
	return out, nil
}

// openIn lists open items inside a project's folder.
func (sp *Space) openIn(p *Item) []*Item {
	var out []*Item
	for _, it := range sp.Items {
		if it != p && !it.Archived && strings.HasPrefix(it.Path, p.Dir()+"/") &&
			(it.State == StateActive || it.State == StateSomeday) && it.Kind != KindArea {
			out = append(out, it)
		}
	}
	return out
}

// free returns rel, or rel with the ID added when rel is taken.
func (sp *Space) free(rel, id string) string {
	if !sp.exists(rel) {
		return rel
	}
	ext := path.Ext(rel)
	return strings.TrimSuffix(rel, ext) + " (" + id + ")" + ext
}

func (sp *Space) move(from, to string) error {
	dst := filepath.Join(sp.Root, filepath.FromSlash(to))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Rename(filepath.Join(sp.Root, filepath.FromSlash(from)), dst)
}

// repeat writes the next occurrence of a completed repeating action at its
// old path. The anchor is the start date, else the deadline; the other
// date keeps its offset from it. The new file gets its ID at commit.
func (sp *Space) repeat(done *Item, doc Doc, today time.Time) (string, error) {
	r, err := ParseRepeat(done.Repeat)
	if err != nil {
		return "", err
	}
	parse := func(s string) time.Time {
		t, _ := time.Parse(DateLayout, s)
		return t
	}
	start, deadline := parse(done.Start), parse(done.Deadline)
	anchor := start
	if anchor.IsZero() {
		anchor = deadline
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	next := r.Next(anchor, day)
	for _, k := range []string{"id", "state", "completed", "deferred", "waiting_on", "waiting_since"} {
		doc.Delete(k)
	}
	switch {
	case !start.IsZero():
		doc.Set("start", next.Format(DateLayout))
		if !deadline.IsZero() {
			doc.Set("deadline", next.Add(deadline.Sub(start)).Format(DateLayout))
		}
	case !deadline.IsZero():
		doc.Set("deadline", next.Format(DateLayout))
	default:
		doc.Set("start", next.Format(DateLayout))
	}
	if err := sp.WriteDoc(done.Path, doc); err != nil {
		return "", err
	}
	return fmt.Sprintf("Next repeat %s from %s", done.Path, next.Format(DateLayout)), nil
}

// Defer moves an action's start date, or a decision's revisit date, to
// date and counts the deferral for the review. It does not commit.
func (sp *Space) Defer(it *Item, date string, today time.Time) (string, error) {
	if it.Archived {
		return "", fmt.Errorf("%s is in %s/", it.Path, ArchiveDir)
	}
	field := "start"
	switch it.Kind {
	case KindAction:
		if it.Deadline != "" && date > it.Deadline {
			return "", fmt.Errorf("[%s] %s is due %s, before %s: move the deadline first (ask the user: a deadline is a commitment)", it.ID, it.Title, it.Deadline, date)
		}
	case KindDecision:
		field = "revisit"
	default:
		return "", fmt.Errorf("[%s] %s is a %s: only actions and decisions defer", it.ID, it.Title, it.Kind)
	}
	if date <= today.Format(DateLayout) {
		return "", fmt.Errorf("defer to a date after today, not %s", date)
	}
	doc, err := sp.ReadDoc(it)
	if err != nil {
		return "", err
	}
	doc.Set(field, date)
	doc.Set("deferred", strconv.Itoa(it.Deferred+1))
	if err := sp.WriteDoc(it.Path, doc); err != nil {
		return "", err
	}
	return fmt.Sprintf("Deferred [%s] %s to %s (deferrals: %d)", it.ID, it.Title, date, it.Deferred+1), nil
}
