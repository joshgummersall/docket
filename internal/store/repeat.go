package store

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Repeat is a parsed repeat rule: "every [N] day|week|month|year[s]
// [from schedule|completion]". From schedule (the default), the next
// occurrence is dated from the previous one; from completion, from the day
// it was done.
type Repeat struct {
	N              int
	Unit           string // day, week, month, year
	FromCompletion bool
}

// ParseRepeat parses a repeat rule.
func ParseRepeat(rule string) (Repeat, error) {
	bad := invalid(fmt.Sprintf("repeat %q: want \"every [N] day|week|month|year [from schedule|completion]\"", rule))
	f := strings.Fields(strings.ToLower(rule))
	if len(f) < 2 || f[0] != "every" {
		return Repeat{}, bad
	}
	r := Repeat{N: 1}
	f = f[1:]
	if n, err := strconv.Atoi(f[0]); err == nil {
		if n < 1 || n > 999 || len(f) < 2 {
			return Repeat{}, bad
		}
		r.N = n
		f = f[1:]
	}
	switch strings.TrimSuffix(f[0], "s") {
	case "day", "week", "month", "year":
		r.Unit = strings.TrimSuffix(f[0], "s")
	default:
		return Repeat{}, bad
	}
	f = f[1:]
	switch {
	case len(f) == 0:
	case len(f) == 2 && f[0] == "from" && f[1] == "schedule":
	case len(f) == 2 && f[0] == "from" && f[1] == "completion":
		r.FromCompletion = true
	default:
		return Repeat{}, bad
	}
	return r, nil
}

func (r Repeat) add(t time.Time, times int) time.Time {
	n := r.N * times
	switch r.Unit {
	case "day":
		return t.AddDate(0, 0, n)
	case "week":
		return t.AddDate(0, 0, 7*n)
	case "month":
		return AddMonths(t, n)
	default:
		return AddMonths(t, 12*n)
	}
}

// AddMonths adds n months, clamping to the last day of the target month:
// January 31 plus one month is February 28 (or 29), not March 3.
func AddMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

// Next returns the next occurrence's anchor date, given the anchor of the
// one just completed (zero if it had none) and the completion day. From
// schedule it skips occurrences already past, so a late completion does
// not leave a backlog.
func (r Repeat) Next(anchor, done time.Time) time.Time {
	if r.FromCompletion || anchor.IsZero() {
		return r.add(done, 1)
	}
	next := r.add(anchor, 1)
	for k := 2; !next.After(done); k++ {
		next = r.add(anchor, k)
	}
	return next
}

// repeat creates the next instance of a completed repeating action. The
// anchor is the start date, else the deadline; the other date keeps its
// offset from it.
func (w *writer) repeat(done Item) error {
	r, err := ParseRepeat(done.RepeatRule)
	if err != nil {
		return err
	}
	// An item repeats once: completing it again after a reopen must not
	// start a second series while the first next instance is still live.
	var live int
	if err := w.tx.QueryRow(`SELECT count(*) FROM events e JOIN items i ON i.id = e.item_id
		WHERE e.type = 'item.create' AND json_extract(e.payload, '$.repeat_of') = ? AND i.state != 'canceled'`,
		done.ID).Scan(&live); err != nil {
		return err
	}
	if live > 0 {
		return nil
	}
	today, _ := time.Parse(DateLayout, w.meta.today())
	parse := func(s string) time.Time {
		t, _ := time.Parse(DateLayout, s)
		return t
	}
	start, deadline := parse(done.StartDate), parse(done.Deadline)
	anchor := start
	if anchor.IsZero() {
		anchor = deadline
	}
	next := r.Next(anchor, today)
	set := map[string]string{"parent_id": done.ParentID, "heading": done.Heading, "repeat_rule": done.RepeatRule}
	switch {
	case !start.IsZero():
		set["start_date"] = next.Format(DateLayout)
		if !deadline.IsZero() {
			set["deadline"] = next.Add(deadline.Sub(start)).Format(DateLayout)
		}
	case !deadline.IsZero():
		set["deadline"] = next.Format(DateLayout)
	default:
		set["start_date"] = next.Format(DateLayout)
	}
	meta := w.meta
	w.meta.Actor, w.meta.Reason = ActorSystem, "repeat of ["+done.ShortID+"]"
	defer func() { w.meta = meta }()
	_, err = w.create(Create{Kind: KindAction, Title: done.Title, Body: done.Body, Bucket: BucketActive, Set: set,
		Tags: done.Tags, repeatOf: done.ID})
	return err
}
