package space

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// View renders lists from a space at one moment.
type View struct {
	Sp    *Space
	Today time.Time // midnight UTC of the local date
}

// NewView takes today from a local clock reading.
func NewView(sp *Space, now time.Time) *View {
	l := now.Local()
	return &View{Sp: sp, Today: time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC)}
}

func (v *View) days(d string) int {
	t, err := time.Parse(DateLayout, d)
	if err != nil {
		return 0
	}
	return int(t.Sub(v.Today).Hours() / 24)
}

func (v *View) arrived(d string) bool { return d != "" && v.days(d) <= 0 }

// live: an open item outside Inbox/ and _archive/, in an active project.
func live(it *Item) bool {
	return !it.Archived && !it.InInbox && it.State == StateActive &&
		(it.Project == nil || it.Project.State == StateActive)
}

// next: a live action not waiting on anyone.
func next(it *Item) bool { return it.Kind == KindAction && live(it) && it.WaitingOn == "" }

func (v *View) filter(pred func(*Item) bool) []*Item {
	var out []*Item
	for _, it := range v.Sp.Items {
		if pred(it) {
			out = append(out, it)
		}
	}
	return out
}

func sortBy(items []*Item, key func(*Item) string) []*Item {
	sort.SliceStable(items, func(i, j int) bool { return key(items[i]) < key(items[j]) })
	return items
}

// Line formats an item: - [k3f9] Title · Project · #tags · dates · `path`.
func (v *View) Line(it *Item) string {
	id := it.ID
	if id == "" {
		id = "new"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "- [%s] %s", id, it.Title)
	if it.Kind != KindAction {
		fmt.Fprintf(&b, " _(%s)_", it.Kind)
	}
	var extra []string
	if it.Project != nil && it.Kind != KindProject {
		extra = append(extra, it.Project.Title)
	} else if it.Area != nil {
		extra = append(extra, it.Area.Title)
	}
	if len(it.Tags) > 0 {
		extra = append(extra, "#"+strings.Join(it.Tags, " #"))
	}
	if it.Deadline != "" {
		extra = append(extra, "**"+v.due(it.Deadline)+"**")
	}
	if it.WaitingOn != "" {
		on := it.WaitingOn
		if b := v.Sp.ByID[it.WaitsOnItem()]; b != nil {
			on += " " + b.Title
		}
		extra = append(extra, "waiting on "+on+v.since(it.WaitingSince))
	}
	if it.Start != "" && !v.arrived(it.Start) {
		extra = append(extra, "starts "+v.date(it.Start))
	}
	if it.Revisit != "" {
		extra = append(extra, "revisit "+v.date(it.Revisit))
	}
	if it.Repeat != "" {
		extra = append(extra, "↻ "+it.Repeat)
	}
	extra = append(extra, "`"+it.Path+"`")
	b.WriteString(" · " + strings.Join(extra, " · "))
	return b.String()
}

// date is "2026-12-18 Fri".
func (v *View) date(d string) string {
	t, err := time.Parse(DateLayout, d)
	if err != nil {
		return d
	}
	return d + " " + t.Weekday().String()[:3]
}

func (v *View) due(d string) string {
	switch n := v.days(d); {
	case n < 0:
		return fmt.Sprintf("overdue %dd (%s)", -n, v.date(d))
	case n == 0:
		return "due today"
	case n == 1:
		return "due tomorrow"
	default:
		return fmt.Sprintf("due %s (%dd)", v.date(d), n)
	}
}

func (v *View) since(d string) string {
	switch n := -v.days(d); {
	case d == "":
		return ""
	case n <= 0:
		return " since today"
	case n == 1:
		return " for 1 day"
	default:
		return fmt.Sprintf(" for %d days", n)
	}
}

func (v *View) header(title string) string {
	return fmt.Sprintf("# %s\n\n_Today is %s._\n\n", title, v.date(v.Today.Format(DateLayout)))
}

// section writes a heading and its lines, or the empty message; nothing
// when both are empty.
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

func (v *View) lines(items []*Item, suffix func(*Item) string) []string {
	var out []string
	for _, it := range items {
		l := v.Line(it)
		if suffix != nil {
			l += suffix(it)
		}
		out = append(out, l)
	}
	return out
}

// Today lists deadlines inside the window, actions whose start date has
// arrived, decisions due for revisit, then Anytime: next actions with no
// start date.
func (v *View) TodayList() string {
	var b strings.Builder
	b.WriteString(v.header("Today"))
	shown := map[*Item]bool{}
	mark := func(items []*Item) []*Item {
		for _, it := range items {
			shown[it] = true
		}
		return items
	}
	due := mark(sortBy(v.filter(func(it *Item) bool {
		return live(it) && it.Deadline != "" && v.days(it.Deadline) <= v.Sp.Cfg.DeadlineWindowDays
	}), func(it *Item) string { return it.Deadline }))
	section(&b, "Deadlines", v.lines(due, nil), "")
	started := mark(sortBy(v.filter(func(it *Item) bool {
		return next(it) && v.arrived(it.Start) && !shown[it]
	}), func(it *Item) string { return it.Start }))
	section(&b, "Started", v.lines(started, nil), "")
	revisit := mark(sortBy(v.filter(func(it *Item) bool {
		return it.Kind == KindDecision && live(it) && v.arrived(it.Revisit)
	}), func(it *Item) string { return it.Revisit }))
	section(&b, "Decisions to revisit", v.lines(revisit, nil), "")
	if len(due)+len(started)+len(revisit) == 0 {
		b.WriteString("_Nothing is due or scheduled to start. Pick from Anytime._\n\n")
	}
	anytime := sortBy(v.filter(func(it *Item) bool {
		return next(it) && it.Start == "" && !shown[it]
	}), func(it *Item) string { return it.Path })
	section(&b, "Anytime", v.lines(anytime, nil), "No next actions without a start date.")
	return b.String()
}

// UpcomingDays is how far ahead Upcoming looks unless asked for all.
const UpcomingDays = 30

// Upcoming lists future start, deadline and revisit dates by date: those in
// the next UpcomingDays and a count of the later ones, or with all, every one.
// It ends with the earliest of the listed dates in each area.
func (v *View) Upcoming(all bool) string {
	var b strings.Builder
	b.WriteString(v.header("Upcoming"))
	byDate := map[string][]string{}
	first := map[*Item]string{} // by area
	add := func(it *Item, d, what string) {
		byDate[d] = append(byDate[d], v.Line(it)+" _("+what+")_")
		if (all || v.days(d) <= UpcomingDays) && (first[it.Area] == "" || d < first[it.Area]) {
			first[it.Area] = d
		}
	}
	for _, it := range v.filter(live) {
		if it.Start != "" && !v.arrived(it.Start) {
			add(it, it.Start, "starts")
		}
		if it.Deadline != "" && v.days(it.Deadline) > v.Sp.Cfg.DeadlineWindowDays {
			add(it, it.Deadline, "deadline")
		}
		if it.Revisit != "" && !v.arrived(it.Revisit) {
			add(it, it.Revisit, "revisit")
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
	for i, d := range dates {
		if !all && v.days(d) > UpcomingDays {
			later := 0
			for _, d := range dates[i:] {
				later += len(byDate[d])
			}
			if i == 0 {
				fmt.Fprintf(&b, "_Nothing in the next %d days._\n\n", UpcomingDays)
			}
			fmt.Fprintf(&b, "_Later than %d days: %d, the first on %s. `docket upcoming --all` lists them._\n\n", UpcomingDays, later, v.date(d))
			break
		}
		section(&b, fmt.Sprintf("%s (in %dd)", v.date(d), v.days(d)), byDate[d], "")
	}
	var areas []string
	for _, a := range sortBy(v.filter(func(it *Item) bool { return first[it] != "" }), func(it *Item) string { return it.Title }) {
		areas = append(areas, "- "+a.Title+": "+v.date(first[a]))
	}
	section(&b, "Next date by area", areas, "")
	return b.String()
}

// Waiting lists actions waiting on someone, longest first.
func (v *View) Waiting() string {
	var b strings.Builder
	b.WriteString(v.header("Waiting"))
	w := sortBy(v.filter(func(it *Item) bool {
		return it.Kind == KindAction && live(it) && it.WaitingOn != ""
	}), func(it *Item) string { return it.WaitingSince })
	section(&b, "Waiting for", v.lines(w, nil), "Nothing waiting on anyone.")
	return b.String()
}

// Review runs the review checks. Each is deterministic; the review
// skill walks them with the user one finding at a time. lastChange returns
// the date of the last commit touching a folder ("" if none).
func (v *View) Review(lastChange func(dir string) string) string {
	var b strings.Builder
	b.WriteString(v.header("Review"))
	cfg := v.Sp.Cfg

	// 1. Inbox: any file, tracked or not.
	var inbox []string
	entries, _ := os.ReadDir(filepath.Join(v.Sp.Root, InboxDir))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		l := "- `" + InboxDir + "/" + e.Name() + "`"
		if fi, err := e.Info(); err == nil {
			if n := -v.days(fi.ModTime().Local().Format(DateLayout)); n > 0 {
				l += fmt.Sprintf(" · %dd old", n)
			}
		}
		inbox = append(inbox, l)
	}
	section(&b, fmt.Sprintf("1. Inbox (%d to file)", len(inbox)), inbox, "Inbox zero.")

	projects := v.filter(func(it *Item) bool { return it.Kind == KindProject && live(it) })

	// 2. Projects with no next action.
	var stuck []*Item
	for _, p := range projects {
		has := false
		for _, it := range v.Sp.Items {
			if it.Project == p && it.Kind == KindAction && live(it) {
				has = true
				break
			}
		}
		if !has {
			stuck = append(stuck, p)
		}
	}
	section(&b, "2. Projects with no next action", v.lines(stuck, nil), "Every active project has a next action.")

	// 3. Waiting too long.
	waiting := sortBy(v.filter(func(it *Item) bool {
		return it.Kind == KindAction && live(it) && it.WaitingOn != "" && -v.days(it.WaitingSince) >= cfg.WaitingDays
	}), func(it *Item) string { return it.WaitingSince })
	section(&b, fmt.Sprintf("3. Waiting %d+ days", cfg.WaitingDays), v.lines(waiting, nil), "Nothing has waited too long.")

	// 4. Deadlines: overdue and the next 14 days.
	deadlines := sortBy(v.filter(func(it *Item) bool {
		return live(it) && it.Deadline != "" && v.days(it.Deadline) <= 14
	}), func(it *Item) string { return it.Deadline })
	section(&b, "4. Deadlines (overdue and next 14 days)", v.lines(deadlines, nil), "No deadlines in the next two weeks.")

	// 5. Chronic deferral.
	deferred := v.filter(func(it *Item) bool { return live(it) && it.Deferred >= cfg.ChronicDeferCount })
	section(&b, fmt.Sprintf("5. Deferred %d+ times (drop it, break it down, or decide)", cfg.ChronicDeferCount),
		v.lines(deferred, func(it *Item) string { return fmt.Sprintf(" · deferred %d times", it.Deferred) }),
		"Nothing is being put off repeatedly.")

	// 6. Stale projects.
	var stale []string
	for _, p := range projects {
		last := lastChange(p.Dir())
		if last == "" {
			continue
		}
		if n := -v.days(last); n >= cfg.StaleProjectDays {
			stale = append(stale, v.Line(p)+fmt.Sprintf(" · untouched %d days", n))
		}
	}
	section(&b, fmt.Sprintf("6. Projects untouched %d+ days", cfg.StaleProjectDays), stale, "Every active project moved recently.")

	// 7. Decisions due for review.
	decisions := v.filter(func(it *Item) bool { return it.Kind == KindDecision && live(it) && v.arrived(it.Revisit) })
	section(&b, "7. Decisions due for review", v.lines(decisions, nil), "No decisions due for review.")

	// 8. Someday: all of it, since a card each is quick (ADR 0046).
	some := v.filter(func(it *Item) bool {
		return !it.Archived && !it.InInbox && it.State == StateSomeday &&
			(it.Project == nil || it.Project.State != StateSomeday)
	})
	section(&b, fmt.Sprintf("8. Someday (%d): activate, keep, or cancel", len(some)),
		v.lines(some, nil), "Nothing is parked in Someday.")

	// 9. Areas.
	var areas []string
	for _, a := range v.filter(func(it *Item) bool { return it.Kind == KindArea && !it.Archived }) {
		np, na := 0, 0
		for _, it := range v.Sp.Items {
			if it.Area != a || !live(it) {
				continue
			}
			switch {
			case it.Kind == KindProject:
				np++
			case next(it):
				na++
			}
		}
		l := v.Line(a) + " · " + strconv.Itoa(np) + " active project(s), " + strconv.Itoa(na) + " next action(s)"
		if np == 0 && na == 0 {
			l += " · **nothing active: anything missing?**"
		}
		areas = append(areas, l)
	}
	section(&b, "9. Areas: is anything missing?", areas, "No areas yet. An area is an ongoing responsibility: a folder with area.md.")
	return b.String()
}
