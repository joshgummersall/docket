package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/joshgummersall/docket/internal/store"
)

const dateHelp = `Dates: YYYY-MM-DD, today, tomorrow, a weekday (mon, friday: the next one
after today), next-week (next Monday), +3d, +2w, +1m, or none to clear.`

// parseDate turns a date expression into YYYY-MM-DD, relative to today.
// "none" and "" clear the date.
func parseDate(s string, today time.Time) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	f := func(t time.Time) (string, error) { return t.Format(store.DateLayout), nil }
	switch s {
	case "", "none", "clear":
		return "", nil
	case "today":
		return f(today)
	case "tomorrow", "tom":
		return f(today.AddDate(0, 0, 1))
	case "next-week", "nextweek":
		return f(nextWeekday(today, time.Monday))
	}
	if t, err := time.Parse(store.DateLayout, s); err == nil {
		return f(t)
	}
	if strings.HasPrefix(s, "+") && len(s) >= 3 {
		n, err := strconv.Atoi(s[1 : len(s)-1])
		if err == nil && n >= 0 {
			switch s[len(s)-1] {
			case 'd':
				return f(today.AddDate(0, 0, n))
			case 'w':
				return f(today.AddDate(0, 0, 7*n))
			case 'm':
				return f(store.AddMonths(today, n))
			}
		}
	}
	for d := time.Sunday; d <= time.Saturday; d++ {
		name := strings.ToLower(d.String())
		if s == name || s == name[:3] {
			return f(nextWeekday(today, d))
		}
	}
	return "", fmt.Errorf("can't read date %q. %s", s, dateHelp)
}

// nextWeekday is the first d strictly after today.
func nextWeekday(today time.Time, d time.Weekday) time.Time {
	n := (int(d) - int(today.Weekday()) + 7) % 7
	if n == 0 {
		n = 7
	}
	return today.AddDate(0, 0, n)
}
