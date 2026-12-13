package space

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
	bad := fmt.Errorf("repeat %q: want \"every [N] day|week|month|year [from schedule|completion]\"", rule)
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
