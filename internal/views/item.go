package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/joshgummersall/docket/internal/store"
)

// Ref formats an item reference: [k3f9] Title.
func (sn *Snapshot) Ref(id string) string {
	if it := sn.ByID[id]; it != nil {
		return fmt.Sprintf("[%s] %s", it.ShortID, it.Title)
	}
	return "[" + id + "]"
}

// Meta is a one-line summary of an item's fields.
func (sn *Snapshot) Meta(it *store.Item) string {
	parts := []string{it.Kind, it.State}
	if it.State == store.StateOpen {
		parts = append(parts, it.Bucket)
	}
	if chain := sn.groupName(it); chain != "No project" {
		parts = append(parts, "in "+chain)
	}
	if len(it.Tags) > 0 {
		parts = append(parts, "#"+strings.Join(it.Tags, " #"))
	}
	if it.StartDate != "" {
		label := "starts "
		if it.Kind == store.KindDecision {
			label = "revisit "
		}
		parts = append(parts, label+it.StartDate)
	}
	if it.Deadline != "" {
		parts = append(parts, "deadline "+it.Deadline)
	}
	if it.WaitingOn != "" {
		parts = append(parts, "waiting on "+it.WaitingOn+" since "+it.WaitingSince)
	}
	if it.RepeatRule != "" {
		parts = append(parts, "repeats "+it.RepeatRule)
	}
	if it.Heading != "" {
		parts = append(parts, "heading "+it.Heading)
	}
	if by := sn.supersededBy(it); by != nil {
		parts = append(parts, "**superseded by ["+by.ShortID+"]**")
	}
	return strings.Join(parts, " · ")
}

// Item renders one item in full: fields, body, contents, links and history.
func (sn *Snapshot) Item(it *store.Item, events []store.Event) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# [%s] %s\n\n%s\n\n", it.ShortID, it.Title, sn.Meta(it))
	if strings.TrimSpace(it.Body) != "" {
		b.WriteString(strings.TrimSpace(it.Body) + "\n\n")
	}
	if store.IsContainer(it.Kind) {
		sn.writeContents(&b, it)
	}
	if links := sn.linkLines(it); len(links) > 0 {
		section(&b, "Links", links, "")
	}
	if len(events) > 0 {
		var h []string
		start := 0
		if len(events) > 15 {
			start = len(events) - 15
			h = append(h, fmt.Sprintf("- _%d earlier event(s): docket log %s_", start, it.ShortID))
		}
		for _, e := range events[start:] {
			h = append(h, "- "+sn.DescribeEvent(e, false))
		}
		section(&b, "History", h, "")
	}
	return b.String()
}

func (sn *Snapshot) writeContents(b *strings.Builder, c *store.Item) {
	groups := map[string][]string{}
	for _, ch := range sn.Children[c.ID] {
		var g string
		switch {
		case store.IsContainer(ch.Kind):
			g = "Projects and resources"
		case ch.Kind == store.KindAction && open(ch):
			g = "Open actions"
		case ch.Kind == store.KindAction:
			continue
		case sn.supersededBy(ch) != nil || !open(ch):
			g = "Superseded and closed notes"
		default:
			g = "Notes and decisions"
		}
		groups[g] = append(groups[g], sn.Line(ch, false))
	}
	for _, g := range []string{"Projects and resources", "Open actions", "Notes and decisions", "Superseded and closed notes"} {
		if len(groups[g]) > 0 {
			section(b, g, groups[g], "")
		}
	}
}

// linkLines lists the item's links. A link to a done, canceled or archived item
// stays listed, since it still explains history (a resolved blocker, an
// older note in a supersedes chain), but carries that state.
func (sn *Snapshot) linkLines(it *store.Item) []string {
	var out []string
	for _, l := range sn.Links {
		switch it.ID {
		case l.FromID:
			out = append(out, fmt.Sprintf("- %s %s", strings.ReplaceAll(l.Relation, "_", " "), sn.linkRef(l.ToID)))
		case l.ToID:
			rel := map[string]string{"supersedes": "superseded by", "blocked_by": "blocks", "relates_to": "related to"}[l.Relation]
			out = append(out, fmt.Sprintf("- %s %s", rel, sn.linkRef(l.FromID)))
		}
	}
	return out
}

// linkRef is Ref with the state of a closed item appended.
func (sn *Snapshot) linkRef(id string) string {
	ref := sn.Ref(id)
	if it := sn.ByID[id]; it != nil && !open(it) {
		ref += " _(" + it.State + ")_"
	}
	return ref
}

// DescribeEvent renders an event in GTD terms: completed, deferred, filed
// under, and so on. With withItem, it names the item too.
func (sn *Snapshot) DescribeEvent(e store.Event, withItem bool) string {
	var what []string
	switch e.Type {
	case "item.create":
		it := sn.ByID[e.ItemID]
		desc := "created"
		if it != nil {
			desc = "created as " + it.Kind
		}
		if src, ok := e.CreateSource(); ok {
			desc += " " + DescribeSource(src)
		}
		what = append(what, desc)
	case "item.update":
		set, prev, add, remove := e.UpdateSet()
		what = describeChanges(sn, set, prev)
		for _, t := range add {
			what = append(what, "+#"+t)
		}
		for _, t := range remove {
			what = append(what, "-#"+t)
		}
	case "link.add", "link.remove":
		rel, to := e.LinkTarget()
		verb := "linked"
		if e.Type == "link.remove" {
			verb = "unlinked"
		}
		what = append(what, fmt.Sprintf("%s: %s %s", verb, strings.ReplaceAll(rel, "_", " "), sn.Ref(to)))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", e.TS.Local().Format("2006-01-02 15:04"), e.Actor)
	if withItem {
		b.WriteString(" " + sn.Ref(e.ItemID))
	}
	b.WriteString(": " + strings.Join(what, ", "))
	if e.Reason != "" {
		fmt.Fprintf(&b, " · _%q_", e.Reason)
	}
	if e.Batch != "" {
		fmt.Fprintf(&b, " · batch %s", e.Batch)
	}
	return b.String()
}

// DescribeSource summarizes where a capture came from.
func DescribeSource(s store.Source) string {
	var parts []string
	if s.Via != "" {
		parts = append(parts, "via "+s.Via)
	}
	if s.Repo != "" {
		r := "in repo " + s.Repo
		if s.Branch != "" {
			r += " (" + s.Branch + ")"
		}
		parts = append(parts, r)
	} else if s.Cwd != "" {
		parts = append(parts, "in "+s.Cwd)
	}
	if s.File != "" {
		parts = append(parts, "from file "+s.File)
	}
	if s.URL != "" {
		parts = append(parts, "from "+s.URL)
	}
	if s.Note != "" {
		parts = append(parts, fmt.Sprintf("while %q", s.Note))
	}
	return strings.Join(parts, ", ")
}

func describeChanges(sn *Snapshot, set, prev map[string]string) []string {
	var keys []string
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		v, was := set[k], prev[k]
		switch k {
		case "state":
			out = append(out, map[string]string{"done": "completed", "canceled": "canceled", "open": "reopened", "archived": "archived"}[v])
		case "bucket":
			out = append(out, "moved to "+v)
		case "start_date":
			switch {
			case v == "":
				out = append(out, "start date cleared")
			case was != "" && v > was:
				out = append(out, fmt.Sprintf("deferred to %s (was %s)", v, was))
			case was != "":
				out = append(out, fmt.Sprintf("start moved up to %s (was %s)", v, was))
			default:
				out = append(out, "starts "+v)
			}
		case "deadline":
			switch {
			case v == "":
				out = append(out, "deadline cleared")
			case was != "":
				out = append(out, fmt.Sprintf("deadline %s (was %s)", v, was))
			default:
				out = append(out, "deadline "+v)
			}
		case "parent_id":
			if v == "" {
				out = append(out, "removed from "+sn.Ref(was))
			} else {
				out = append(out, "filed under "+sn.Ref(v))
			}
		case "waiting_on":
			if v == "" {
				out = append(out, "no longer waiting on "+was)
			} else {
				out = append(out, "waiting on "+v)
			}
		case "title":
			out = append(out, fmt.Sprintf("renamed from %q", was))
		case "body":
			out = append(out, "body edited")
		case "repeat_rule":
			if v == "" {
				out = append(out, "stopped repeating")
			} else {
				out = append(out, "repeats "+v)
			}
		case "heading":
			out = append(out, "heading "+v)
		}
	}
	return out
}

// ContextInput is what docket context gathers beyond the snapshot.
type ContextInput struct {
	Events       []store.Event // the item's history
	ParentEvents []store.Event // recent events of the parent and its children
	Related      []store.Item  // keyword matches on the title
}

// contextLimit caps the bundle so it stays cheap to read.
const contextLimit = 12000

// Context renders the decision context for one item: everything docket
// knows that bears on deciding what to do with it.
func (sn *Snapshot) Context(it *store.Item, in ContextInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Context for [%s] %s\n\n%s\n\n", it.ShortID, it.Title, sn.Meta(it))
	if body := strings.TrimSpace(it.Body); body != "" {
		b.WriteString(truncate(body, 1500) + "\n\n")
	}
	shown := map[string]bool{it.ID: true}

	// Where it came from.
	for _, e := range in.Events {
		if src, ok := e.CreateSource(); ok {
			fmt.Fprintf(&b, "## Captured\n\n%s by %s %s\n\n", e.TS.Local().Format("2006-01-02 15:04"), e.Actor, DescribeSource(src))
		}
	}

	// The item's own history, including the user's past answers (reasons).
	if len(in.Events) > 0 {
		var h []string
		for _, e := range in.Events {
			h = append(h, "- "+sn.DescribeEvent(e, false))
		}
		if d := sn.Activity[it.ID].Defers; d > 0 {
			h = append(h, fmt.Sprintf("- _deferred %d time(s) in total_", d))
		}
		section(&b, "History", h, "")
	}

	// Parent chain and the parent's state.
	if p := sn.ByID[it.ParentID]; p != nil {
		var lines []string
		for a := p; a != nil; a = sn.ByID[a.ParentID] {
			lines = append(lines, fmt.Sprintf("- [%s] %s · %s", a.ShortID, a.Title, sn.Meta(a)))
		}
		section(&b, "Parents", lines, "")
		var sib []string
		var notes []string
		for _, ch := range sn.Children[p.ID] {
			if shown[ch.ID] || !open(ch) {
				continue
			}
			shown[ch.ID] = true
			switch {
			case ch.Kind == store.KindAction:
				sib = append(sib, sn.Line(ch, false))
			case (ch.Kind == store.KindNote || ch.Kind == store.KindDecision) && sn.supersededBy(ch) == nil:
				l := sn.Line(ch, false)
				if body := strings.TrimSpace(ch.Body); body != "" {
					l += "\n  > " + strings.ReplaceAll(truncate(body, 300), "\n", "\n  > ")
				}
				notes = append(notes, l)
			}
		}
		section(&b, "Other open actions in "+p.Title, sib, "")
		section(&b, "Current notes and decisions in "+p.Title, notes, "")
		if len(in.ParentEvents) > 0 {
			var h []string
			for _, e := range in.ParentEvents {
				h = append(h, "- "+sn.DescribeEvent(e, true))
			}
			section(&b, "Recent activity in "+p.Title, h, "")
		}
	}

	// Links.
	if links := sn.linkLines(it); len(links) > 0 {
		section(&b, "Links", links, "")
		for _, l := range sn.Links {
			if l.FromID == it.ID || l.ToID == it.ID {
				shown[l.FromID], shown[l.ToID] = true, true
			}
		}
	}

	// Others waiting on the same person.
	if it.WaitingOn != "" {
		var w []string
		for _, o := range sn.filter(func(o *store.Item) bool {
			return o.ID != it.ID && open(o) && strings.EqualFold(o.WaitingOn, it.WaitingOn)
		}) {
			w = append(w, sn.Line(o, true))
		}
		section(&b, "Also waiting on "+it.WaitingOn, w, "")
	}

	// Related by keyword, including closed items.
	var rel []string
	for _, r := range in.Related {
		if shown[r.ID] {
			continue
		}
		shown[r.ID] = true
		ri := sn.ByID[r.ID]
		if ri == nil {
			continue
		}
		l := sn.Line(ri, true)
		if !open(ri) {
			l += " · _" + ri.State + "_"
		}
		rel = append(rel, l)
	}
	section(&b, "Related (keyword match)", rel, "")

	out := b.String()
	if len(out) > contextLimit {
		out = strings.ToValidUTF8(out[:contextLimit], "") + "\n\n_(context truncated)_\n"
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := strings.LastIndex(s[:n], " ")
	if cut < n/2 {
		cut = n
	}
	return strings.ToValidUTF8(s[:cut], "") + " …"
}
