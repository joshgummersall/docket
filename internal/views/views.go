// Package views derives docket's lists (Today, Anytime, the review, ...)
// from a snapshot of every item and renders them as markdown. Nothing here
// writes to the database.
package views

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/joshgummersall/docket/internal/store"
)

// Config holds the thresholds views and the review use.
type Config struct {
	DeadlineWindowDays int
	StaleProjectDays   int
	WaitingDays        int
	ChronicDeferCount  int
	// Home expands ~/ in file references; when empty, ~/ paths go unchecked.
	Home string
}

// Snapshot is every item, link and activity summary at one moment.
type Snapshot struct {
	Items    []store.Item
	ByID     map[string]*store.Item
	Children map[string][]*store.Item
	Links    []store.Link
	Activity map[string]store.Activity
	Today    time.Time // midnight UTC of the local date
	Now      time.Time
	Cfg      Config
}

// Load reads a snapshot from the store.
func Load(s *store.Store, now time.Time, cfg Config) (*Snapshot, error) {
	items, err := s.All()
	if err != nil {
		return nil, err
	}
	links, err := s.Links()
	if err != nil {
		return nil, err
	}
	act, err := s.Activity()
	if err != nil {
		return nil, err
	}
	return New(items, links, act, now, cfg), nil
}

// New builds a snapshot.
func New(items []store.Item, links []store.Link, act map[string]store.Activity, now time.Time, cfg Config) *Snapshot {
	l := now.Local()
	sn := &Snapshot{
		Items:    items,
		ByID:     map[string]*store.Item{},
		Children: map[string][]*store.Item{},
		Links:    links,
		Activity: act,
		Today:    time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC),
		Now:      now,
		Cfg:      cfg,
	}
	for i := range sn.Items {
		it := &sn.Items[i]
		sn.ByID[it.ID] = it
	}
	for i := range sn.Items {
		it := &sn.Items[i]
		if it.ParentID != "" {
			sn.Children[it.ParentID] = append(sn.Children[it.ParentID], it)
		}
	}
	return sn
}

func (sn *Snapshot) date(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(store.DateLayout, s)
	return t, err == nil
}

func (sn *Snapshot) days(s string) int {
	t, ok := sn.date(s)
	if !ok {
		return 0
	}
	return int(t.Sub(sn.Today).Hours() / 24)
}

func (sn *Snapshot) todayStr() string { return sn.Today.Format(store.DateLayout) }

// --- Predicates ---

func open(it *store.Item) bool { return it.State == store.StateOpen }

// liveParent reports whether every ancestor is open and active, so the
// item's own state decides whether it shows.
func (sn *Snapshot) liveParent(it *store.Item) bool {
	for p := sn.ByID[it.ParentID]; p != nil; p = sn.ByID[p.ParentID] {
		if p.State != store.StateOpen || p.Bucket == store.BucketSomeday {
			return false
		}
	}
	return true
}

// blockers lists open items it is blocked_by.
func (sn *Snapshot) blockers(it *store.Item) []*store.Item {
	var out []*store.Item
	for _, l := range sn.Links {
		if l.FromID == it.ID && l.Relation == "blocked_by" {
			if b := sn.ByID[l.ToID]; b != nil && open(b) {
				out = append(out, b)
			}
		}
	}
	return out
}

func (sn *Snapshot) started(it *store.Item) bool {
	t, ok := sn.date(it.StartDate)
	return !ok || !t.After(sn.Today)
}

// activeAction is an open, active action whose parents are live.
func (sn *Snapshot) activeAction(it *store.Item) bool {
	return it.Kind == store.KindAction && open(it) && it.Bucket == store.BucketActive && sn.liveParent(it)
}

// Startable is an active action that has started and is not waiting or
// blocked: a next action.
func (sn *Snapshot) Startable(it *store.Item) bool {
	return sn.activeAction(it) && sn.started(it) && it.WaitingOn == "" && len(sn.blockers(it)) == 0
}

// supersededBy returns the item that supersedes it, if any.
func (sn *Snapshot) supersededBy(it *store.Item) *store.Item {
	for _, l := range sn.Links {
		if l.ToID == it.ID && l.Relation == "supersedes" {
			return sn.ByID[l.FromID]
		}
	}
	return nil
}

// --- Formatting ---

// Line formats an item for a list: [k3f9] Title · Project · #tags · notes.
func (sn *Snapshot) Line(it *store.Item, showParent bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- [%s] %s", it.ShortID, it.Title)
	if it.Kind != store.KindAction {
		fmt.Fprintf(&b, " _(%s)_", it.Kind)
	}
	var extra []string
	if showParent {
		if p := sn.ByID[it.ParentID]; p != nil {
			extra = append(extra, p.Title)
		}
	}
	if len(it.Tags) > 0 {
		extra = append(extra, "#"+strings.Join(it.Tags, " #"))
	}
	if it.Deadline != "" && open(it) {
		extra = append(extra, "**"+sn.relDeadline(it.Deadline)+"**")
	}
	if it.WaitingOn != "" && open(it) {
		extra = append(extra, fmt.Sprintf("waiting on %s %s", it.WaitingOn, sn.ago(it.WaitingSince)))
	}
	if it.StartDate != "" && open(it) && !sn.started(it) {
		label := "starts "
		if it.Kind == store.KindDecision {
			label = "revisit "
		}
		extra = append(extra, label+it.StartDate)
	}
	if it.RepeatRule != "" {
		extra = append(extra, "↻ "+it.RepeatRule)
	}
	if bl := sn.blockers(it); len(bl) > 0 {
		var ids []string
		for _, x := range bl {
			ids = append(ids, "["+x.ShortID+"]")
		}
		extra = append(extra, "blocked by "+strings.Join(ids, " "))
	}
	if len(extra) > 0 {
		b.WriteString(" · " + strings.Join(extra, " · "))
	}
	return b.String()
}

func (sn *Snapshot) relDeadline(d string) string {
	n := sn.days(d)
	switch {
	case n < 0:
		return fmt.Sprintf("overdue %dd (%s)", -n, d)
	case n == 0:
		return "due today"
	case n == 1:
		return "due tomorrow"
	default:
		return fmt.Sprintf("due %s (%dd)", d, n)
	}
}

// age is " · 3d old" for an item captured before today, else "".
func (sn *Snapshot) age(it *store.Item) string {
	if n := -sn.days(it.CreatedAt.Local().Format(store.DateLayout)); n > 0 {
		return fmt.Sprintf(" · %dd old", n)
	}
	return ""
}

func (sn *Snapshot) ago(d string) string {
	if d == "" {
		return ""
	}
	n := -sn.days(d)
	switch {
	case n <= 0:
		return "since today"
	case n == 1:
		return "for 1 day"
	default:
		return fmt.Sprintf("for %d days", n)
	}
}

func header(title, today string) string {
	return fmt.Sprintf("# %s\n\n_%s · updated by docket; edit with docket commands, not here_\n\n", title, today)
}

// section writes a heading and its lines. With no lines it writes the
// empty message, or nothing at all when that is empty too.
func section(b *strings.Builder, title string, lines []string, empty string) {
	if len(lines) == 0 && empty == "" {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", title)
	if len(lines) == 0 {
		fmt.Fprintf(b, "_%s_\n\n", empty)
		return
	}
	b.WriteString(strings.Join(lines, "\n") + "\n\n")
}

// sorted returns items sorted by key, then creation order.
func sorted(items []*store.Item, key func(*store.Item) string) []*store.Item {
	out := append([]*store.Item(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

func (sn *Snapshot) filter(pred func(*store.Item) bool) []*store.Item {
	var out []*store.Item
	for i := range sn.Items {
		if pred(&sn.Items[i]) {
			out = append(out, &sn.Items[i])
		}
	}
	return out
}

// --- Views ---

// Names lists the views docket renders, in order.
var Names = []string{"inbox", "today", "upcoming", "anytime", "waiting", "someday", "projects", "logbook", "review"}

// Render returns the markdown of a named view.
func (sn *Snapshot) Render(name, tag string) (string, error) {
	switch name {
	case "inbox":
		return sn.Inbox(), nil
	case "today":
		return sn.TodayView(), nil
	case "upcoming":
		return sn.Upcoming(), nil
	case "anytime":
		return sn.Anytime(tag), nil
	case "waiting":
		return sn.Waiting(), nil
	case "someday":
		return sn.Someday(), nil
	case "projects":
		return sn.Projects(), nil
	case "logbook":
		return sn.Logbook(), nil
	case "review":
		return sn.Review(), nil
	}
	return "", fmt.Errorf("unknown view %q", name)
}

// Inbox lists items waiting to be clarified, oldest first.
func (sn *Snapshot) Inbox() string {
	var b strings.Builder
	b.WriteString(header("Inbox", sn.todayStr()))
	var lines []string
	for _, it := range sn.filter(func(it *store.Item) bool { return open(it) && it.Bucket == store.BucketInbox }) {
		lines = append(lines, sn.Line(it, false)+sn.age(it))
	}
	section(&b, fmt.Sprintf("To clarify (%d)", len(lines)), lines, "Inbox zero.")
	return b.String()
}

// TodayView lists deadlines inside the window and actions whose start date
// has arrived.
func (sn *Snapshot) TodayView() string {
	var b strings.Builder
	b.WriteString(header("Today", sn.todayStr()))
	due := sorted(sn.filter(func(it *store.Item) bool {
		return open(it) && it.Bucket != store.BucketSomeday && it.Deadline != "" &&
			sn.liveParent(it) && sn.days(it.Deadline) <= sn.Cfg.DeadlineWindowDays
	}), func(it *store.Item) string { return it.Deadline })
	shown := map[string]bool{}
	var dl []string
	for _, it := range due {
		shown[it.ID] = true
		dl = append(dl, sn.Line(it, true))
	}
	section(&b, "Deadlines", dl, "")
	var st []string
	for _, it := range sorted(sn.filter(func(it *store.Item) bool {
		return sn.activeAction(it) && it.StartDate != "" && sn.started(it) && !shown[it.ID]
	}), func(it *store.Item) string { return it.StartDate }) {
		st = append(st, sn.Line(it, true))
	}
	section(&b, "Started", st, "Nothing scheduled to start. Pick from docket anytime, or ask Claude to /today.")
	return b.String()
}

// Upcoming lists future start dates and deadlines by date.
func (sn *Snapshot) Upcoming() string {
	var b strings.Builder
	b.WriteString(header("Upcoming", sn.todayStr()))
	byDate := map[string][]string{}
	for _, it := range sn.filter(func(it *store.Item) bool {
		return open(it) && it.Bucket == store.BucketActive && sn.liveParent(it)
	}) {
		if !sn.started(it) {
			byDate[it.StartDate] = append(byDate[it.StartDate], sn.Line(it, true))
		}
		if it.Deadline != "" && sn.days(it.Deadline) > sn.Cfg.DeadlineWindowDays && it.Deadline != it.StartDate {
			byDate[it.Deadline] = append(byDate[it.Deadline], sn.Line(it, true)+" _(deadline)_")
		}
	}
	var dates []string
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	if len(dates) == 0 {
		b.WriteString("_Nothing scheduled._\n")
	}
	for _, d := range dates {
		t, _ := sn.date(d)
		section(&b, fmt.Sprintf("%s (%s, in %dd)", d, t.Weekday().String()[:3], sn.days(d)), byDate[d], "")
	}
	return b.String()
}

// Anytime lists next actions grouped by area and project, optionally only
// those with tag.
func (sn *Snapshot) Anytime(tag string) string {
	var b strings.Builder
	title := "Anytime"
	if tag != "" {
		title += " #" + tag
	}
	b.WriteString(header(title, sn.todayStr()))
	acts := sn.filter(func(it *store.Item) bool {
		if !sn.Startable(it) {
			return false
		}
		if tag == "" {
			return true
		}
		for _, t := range it.Tags {
			if t == tag {
				return true
			}
		}
		return false
	})
	if len(acts) == 0 {
		b.WriteString("_No next actions._\n")
		return b.String()
	}
	groups := map[string][]string{}
	var order []string
	for _, it := range acts {
		g := sn.groupName(it)
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], sn.Line(it, false))
	}
	sort.Strings(order)
	for _, g := range order {
		section(&b, g, groups[g], "")
	}
	return b.String()
}

// groupName is "Area / Project" for an item's parents, or "No project".
func (sn *Snapshot) groupName(it *store.Item) string {
	var parts []string
	for p := sn.ByID[it.ParentID]; p != nil; p = sn.ByID[p.ParentID] {
		parts = append([]string{p.Title}, parts...)
	}
	if len(parts) == 0 {
		return "No project"
	}
	return strings.Join(parts, " / ")
}

// Waiting lists actions waiting on someone, longest first, then blocked
// actions.
func (sn *Snapshot) Waiting() string {
	var b strings.Builder
	b.WriteString(header("Waiting", sn.todayStr()))
	var w []string
	for _, it := range sorted(sn.filter(func(it *store.Item) bool {
		return sn.activeAction(it) && it.WaitingOn != ""
	}), func(it *store.Item) string { return it.WaitingSince }) {
		w = append(w, sn.Line(it, true))
	}
	section(&b, "Waiting for", w, "Nothing waiting on anyone.")
	var bl []string
	for _, it := range sn.filter(func(it *store.Item) bool {
		return sn.activeAction(it) && it.WaitingOn == "" && len(sn.blockers(it)) > 0
	}) {
		bl = append(bl, sn.Line(it, true))
	}
	section(&b, "Blocked", bl, "")
	return b.String()
}

// Someday lists parked items by area.
func (sn *Snapshot) Someday() string {
	var b strings.Builder
	b.WriteString(header("Someday", sn.todayStr()))
	items := sn.filter(func(it *store.Item) bool { return open(it) && it.Bucket == store.BucketSomeday })
	if len(items) == 0 {
		b.WriteString("_Nothing parked._\n")
	}
	groups := map[string][]string{}
	var order []string
	for _, it := range items {
		g := sn.groupName(it)
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], sn.Line(it, false))
	}
	sort.Strings(order)
	for _, g := range order {
		section(&b, g, groups[g], "")
	}
	return b.String()
}

// Projects is the PARA tree: each area with its projects (and their open
// actions) and resources, then containers with no area.
func (sn *Snapshot) Projects() string {
	var b strings.Builder
	b.WriteString(header("Projects and areas", sn.todayStr()))
	areas := sn.filter(func(it *store.Item) bool { return it.Kind == store.KindArea && open(it) })
	for _, area := range areas {
		fmt.Fprintf(&b, "## %s [%s]\n\n", area.Title, area.ShortID)
		sn.writeContainerChildren(&b, area)
	}
	loose := sn.filter(func(it *store.Item) bool {
		return (it.Kind == store.KindProject || it.Kind == store.KindResource) && open(it) && it.ParentID == ""
	})
	if len(loose) > 0 {
		b.WriteString("## No area\n\n")
		for _, c := range loose {
			sn.writeContainer(&b, c)
		}
	}
	if len(areas) == 0 && len(loose) == 0 {
		b.WriteString("_No areas or projects yet. Create one: docket new area Home_\n")
	}
	return b.String()
}

func (sn *Snapshot) writeContainerChildren(b *strings.Builder, area *store.Item) {
	var leaves []string
	any := false
	for _, c := range sn.Children[area.ID] {
		if !open(c) {
			continue
		}
		if store.IsContainer(c.Kind) {
			sn.writeContainer(b, c)
			any = true
			continue
		}
		if c.Kind != store.KindAction || sn.activeAction(c) {
			leaves = append(leaves, sn.Line(c, false))
		}
	}
	if len(leaves) > 0 {
		fmt.Fprintf(b, "%s\n\n", strings.Join(leaves, "\n"))
	} else if !any {
		b.WriteString("_Nothing here yet._\n\n")
	}
}

func (sn *Snapshot) writeContainer(b *strings.Builder, c *store.Item) {
	var flags []string
	if c.Kind == store.KindResource {
		flags = append(flags, "resource")
	}
	if c.Bucket == store.BucketSomeday {
		flags = append(flags, "someday")
	}
	if c.Deadline != "" {
		flags = append(flags, sn.relDeadline(c.Deadline))
	}
	if c.Kind == store.KindProject && c.Bucket == store.BucketActive && sn.stuck(c) {
		flags = append(flags, "⚠ no next action")
	}
	suffix := ""
	if len(flags) > 0 {
		suffix = " · " + strings.Join(flags, " · ")
	}
	fmt.Fprintf(b, "### %s [%s]%s\n\n", c.Title, c.ShortID, suffix)
	var lines []string
	notes := 0
	for _, ch := range sn.Children[c.ID] {
		switch {
		case ch.Kind == store.KindAction && open(ch) && ch.Bucket != store.BucketInbox:
			l := sn.Line(ch, false)
			if ch.Heading != "" {
				l += " · _" + ch.Heading + "_"
			}
			if ch.Bucket == store.BucketSomeday {
				l += " · someday"
			}
			lines = append(lines, l)
		case (ch.Kind == store.KindNote || ch.Kind == store.KindDecision) && open(ch) && sn.supersededBy(ch) == nil:
			notes++
		}
	}
	if notes > 0 {
		lines = append(lines, fmt.Sprintf("- _%d note(s) and decision(s): docket show %s_", notes, c.ShortID))
	}
	if len(lines) > 0 {
		b.WriteString(strings.Join(lines, "\n") + "\n\n")
	}
}

// stuck reports an active project with no startable action.
func (sn *Snapshot) stuck(p *store.Item) bool {
	for _, ch := range sn.Children[p.ID] {
		if sn.Startable(ch) || (sn.activeAction(ch) && (ch.WaitingOn != "" || !sn.started(ch))) {
			return false
		}
	}
	return true
}

// Logbook lists items completed or canceled in the last 30 days, by day.
func (sn *Snapshot) Logbook() string {
	var b strings.Builder
	b.WriteString(header("Logbook (30 days)", sn.todayStr()))
	cutoff := sn.Now.AddDate(0, 0, -30)
	byDay := map[string][]string{}
	for _, it := range sn.filter(func(it *store.Item) bool {
		return (it.State == store.StateDone || it.State == store.StateCanceled) && it.CompletedAt != ""
	}) {
		t, err := time.Parse(time.RFC3339, it.CompletedAt)
		if err != nil || t.Before(cutoff) {
			continue
		}
		l := sn.Line(it, true)
		if it.State == store.StateCanceled {
			l += " · _canceled_"
		}
		d := t.Local().Format(store.DateLayout)
		byDay[d] = append(byDay[d], l)
	}
	var days []string
	for d := range byDay {
		days = append(days, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(days)))
	if len(days) == 0 {
		b.WriteString("_Nothing completed in the last 30 days._\n")
	}
	for _, d := range days {
		section(&b, d, byDay[d], "")
	}
	return b.String()
}
