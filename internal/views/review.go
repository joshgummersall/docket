package views

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/joshgummersall/docket/internal/store"
)

// Review runs the ten weekly review checks. Each is deterministic; the
// /review skill walks through them with the user one finding at a time.
func (sn *Snapshot) Review() string {
	var b strings.Builder
	b.WriteString(header("Weekly review", sn.todayStr()))
	cfg := sn.Cfg

	// 1. Inbox.
	var inbox []string
	for _, it := range sn.filter(func(it *store.Item) bool { return open(it) && it.Bucket == store.BucketInbox }) {
		inbox = append(inbox, sn.Line(it, false)+sn.age(it))
	}
	section(&b, fmt.Sprintf("1. Inbox (%d to clarify)", len(inbox)), inbox, "Inbox zero.")

	// 2. Stuck projects.
	var stuck []string
	for _, p := range sn.filter(func(it *store.Item) bool {
		return it.Kind == store.KindProject && open(it) && it.Bucket == store.BucketActive && sn.liveParent(it) && sn.stuck(it)
	}) {
		stuck = append(stuck, sn.Line(p, true))
	}
	section(&b, "2. Projects with no next action", stuck, "Every active project has a next action.")

	// 3. Waiting too long.
	var waiting []string
	for _, it := range sorted(sn.filter(func(it *store.Item) bool {
		return sn.activeAction(it) && it.WaitingOn != "" && -sn.days(it.WaitingSince) >= cfg.WaitingDays
	}), func(it *store.Item) string { return it.WaitingSince }) {
		waiting = append(waiting, sn.Line(it, true))
	}
	section(&b, fmt.Sprintf("3. Waiting %d+ days", cfg.WaitingDays), waiting, "Nothing has waited too long.")

	// 4. Deadlines: overdue and the next 14 days.
	var deadlines []string
	for _, it := range sorted(sn.filter(func(it *store.Item) bool {
		return open(it) && it.Deadline != "" && it.Bucket != store.BucketInbox && sn.liveParent(it) && sn.days(it.Deadline) <= 14
	}), func(it *store.Item) string { return it.Deadline }) {
		deadlines = append(deadlines, sn.Line(it, true))
	}
	section(&b, "4. Deadlines (overdue and next 14 days)", deadlines, "No deadlines in the next two weeks.")

	// 5. Chronic deferral.
	var deferred []string
	for _, it := range sn.filter(func(it *store.Item) bool {
		return it.Kind == store.KindAction && open(it) && sn.Activity[it.ID].Defers >= cfg.ChronicDeferCount
	}) {
		deferred = append(deferred, sn.Line(it, true)+fmt.Sprintf(" · deferred %d times", sn.Activity[it.ID].Defers))
	}
	section(&b, fmt.Sprintf("5. Deferred %d+ times (drop it, break it down, or decide)", cfg.ChronicDeferCount), deferred, "Nothing is being put off repeatedly.")

	// 6. Stale projects.
	var stale []string
	for _, p := range sn.filter(func(it *store.Item) bool {
		return it.Kind == store.KindProject && open(it) && it.Bucket == store.BucketActive && sn.liveParent(it)
	}) {
		last := sn.Activity[p.ID].LastEvent
		for _, ch := range sn.Children[p.ID] {
			if t := sn.Activity[ch.ID].LastEvent; t.After(last) {
				last = t
			}
		}
		if days := int(sn.Now.Sub(last).Hours() / 24); days >= cfg.StaleProjectDays {
			stale = append(stale, sn.Line(p, true)+fmt.Sprintf(" · untouched %d days", days))
		}
	}
	section(&b, fmt.Sprintf("6. Projects untouched %d+ days", cfg.StaleProjectDays), stale, "Every active project moved recently.")

	// 7. Decisions due for review (a decision's start date is its revisit date).
	var decisions []string
	for _, it := range sn.filter(func(it *store.Item) bool {
		return it.Kind == store.KindDecision && open(it) && it.StartDate != "" && sn.started(it) && sn.supersededBy(it) == nil
	}) {
		decisions = append(decisions, sn.Line(it, true)+" · revisit was "+it.StartDate)
	}
	section(&b, "7. Decisions due for review", decisions, "No decisions due for review.")

	// 8. Someday sample: about ten, a different set each week.
	some := sn.filter(func(it *store.Item) bool { return open(it) && it.Bucket == store.BucketSomeday })
	year, week := sn.Today.ISOWeek()
	key := func(it *store.Item) uint64 {
		h := fnv.New64a()
		fmt.Fprintf(h, "%s/%d-%d", it.ID, year, week)
		return h.Sum64()
	}
	sort.SliceStable(some, func(i, j int) bool { return key(some[i]) < key(some[j]) })
	total := len(some)
	if len(some) > 10 {
		some = some[:10]
	}
	var sample []string
	for _, it := range some {
		sample = append(sample, sn.Line(it, true))
	}
	section(&b, fmt.Sprintf("8. Someday sample (%d of %d): activate, keep, or cancel", len(sample), total), sample, "Someday is empty.")

	// 9. Areas.
	var areas []string
	for _, a := range sn.filter(func(it *store.Item) bool { return it.Kind == store.KindArea && open(it) }) {
		projects, actions := 0, 0
		var walk func(*store.Item)
		walk = func(c *store.Item) {
			for _, ch := range sn.Children[c.ID] {
				if ch.Kind == store.KindProject && open(ch) && ch.Bucket == store.BucketActive {
					projects++
				}
				if sn.Startable(ch) {
					actions++
				}
				if store.IsContainer(ch.Kind) && open(ch) {
					walk(ch)
				}
			}
		}
		walk(a)
		l := fmt.Sprintf("- [%s] %s · %d active project(s), %d next action(s)", a.ShortID, a.Title, projects, actions)
		if projects == 0 && actions == 0 {
			l += " · **nothing active: anything missing?**"
		}
		areas = append(areas, l)
	}
	section(&b, "9. Areas: is anything missing?", areas, "No areas yet. Areas are your ongoing responsibilities: docket new area Home")

	// 10. File references that no longer exist (ADR 0009).
	var missing []string
	for _, it := range sn.filter(open) {
		for _, p := range FileRefs(it.Body) {
			full := p
			if strings.HasPrefix(p, "~/") {
				if cfg.Home == "" {
					continue
				}
				full = filepath.Join(cfg.Home, p[2:])
			}
			if _, err := os.Stat(full); errors.Is(err, fs.ErrNotExist) {
				missing = append(missing, sn.Line(it, true)+" · missing `"+p+"`")
			}
		}
	}
	section(&b, "10. Missing files (moved or deleted?)", missing, "Every file an open item names exists.")
	return b.String()
}

var (
	quotedRef = regexp.MustCompile("`(~?/[^`\n]+)`")
	bareRef   = regexp.MustCompile(`(?:^|[\s(])(~?/[^\s` + "`" + `()]+)`)
)

// FileRefs returns the absolute paths a body names: in backticks (which
// may hold spaces), or as a bare word starting with / or ~/. Trailing
// punctuation on a bare word is dropped.
func FileRefs(body string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p != "/" && p != "~/" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, m := range quotedRef.FindAllStringSubmatch(body, -1) {
		add(m[1])
	}
	rest := quotedRef.ReplaceAllString(body, " ")
	for _, m := range bareRef.FindAllStringSubmatch(rest, -1) {
		add(strings.TrimRight(m[1], ".,;:!?'\""))
	}
	return out
}
