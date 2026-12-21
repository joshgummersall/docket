package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// calendarPart runs the agenda's script and returns its "# Calendar" part, "" with none.
func calendarPart(t *testing.T, root string, args ...string) (part, all string) {
	t.Helper()
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "docket"), []byte("#!/bin/sh\necho \"ran docket $1\"\n"), 0o755)
	c := exec.Command("sh", append([]string{filepath.Join(root, ".claude/skills/agenda/gather.sh")}, args...)...)
	c.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, rest, ok := strings.Cut(string(out), "# Calendar\n")
	if !ok {
		return "", string(out)
	}
	part, _, _ = strings.Cut(rest, "\n# ")
	return strings.TrimSpace(part), string(out)
}

func calDay(n int) string { return time.Now().AddDate(0, 0, n).Format("2006-01-02") }

// The script shows what is not over yet, in one format, and never passes off a failed read or an
// old cache as an empty day (ADR 0054).
func TestAgendaCalendar(t *testing.T) {
	root := newTestSpace(t, "sp")
	if part, all := calendarPart(t, root); part != "" || strings.Contains(all, "alendar") {
		t.Errorf("no calendar is set up:\n%s", all)
	}

	// A script on this machine.
	keep := []string{
		"- " + calDay(-2) + " to " + calDay(0) + " Trip (Family)", "- " + calDay(-1) + " 23:59-23:58 Sleepover (Family)", "- " + calDay(0) + " all day Holiday (Family)",
		"- " + calDay(0) + " 23:58-00:30 Red-eye (Travel)",
	}
	later := []string{"- " + calDay(1) + " all day Day off (Home)", "- " + calDay(2) + " 08:10-09:00 Physical (Home)", "- " + calDay(7) + " to " + calDay(9) + " Offsite (Work)"}
	tooFar := []string{"- " + calDay(8) + " all day Far (Home)", "- " + calDay(8) + " 10:00-11:00 Far (Home)", "- " + calDay(8) + " to " + calDay(9) + " Far (Home)"}
	drop := []string{"- " + calDay(-3) + " to " + calDay(-1) + " Old trip (Family)", "- " + calDay(-1) + " all day Old day (Family)", "- " + calDay(-1) + " 23:00-00:00 Over at midnight (Home)", "- " + calDay(-1) + " 10:00-23:59 Yesterday (Home)", "- " + calDay(0) + " 00:00-00:00 Over (Home)"}
	writeFile(t, root, ".docket/calendar.sh", "cat <<'E'\n"+strings.Join(slices.Concat(drop, keep, later, tooFar), "\n")+"\nE\n")
	if got, _ := calendarPart(t, root); got != strings.Join(keep, "\n") {
		t.Errorf("events:\n%s\nwant:\n%s", got, strings.Join(keep, "\n"))
	}
	// The week adds the next 7 days, and leaves the agenda's comparison alone (ADR 0055).
	week := slices.Concat(keep, later)
	if got, _ := calendarPart(t, root, "--week"); got != strings.Join(week, "\n") {
		t.Errorf("week:\n%s\nwant:\n%s", got, strings.Join(week, "\n"))
	}
	if _, all := calendarPart(t, root, "--if-changed"); !strings.HasPrefix(all, "unchanged:") {
		t.Errorf("after a week:\n%s", all)
	}
	for script, want := range map[string]string{
		"true\n": "calendar: read, nothing left today",
		"echo 'Error: authorization denied' >&2; exit 1\n": "calendar: could not be read: Error: authorization denied",
		"echo 'lunch at noon'\n":                           "calendar: a line is not in the format; check .docket/calendar.sh: lunch at noon",
	} {
		writeFile(t, root, ".docket/calendar.sh", script)
		if got, _ := calendarPart(t, root); got != want {
			t.Errorf("%q: got %q, want %q", script, got, want)
		}
	}
	writeFile(t, root, ".docket/calendar.sh", "true\n")
	if got, _ := calendarPart(t, root, "--week"); got != "calendar: read, no events through "+calDay(7) {
		t.Errorf("empty week: %q", got)
	}
	os.Remove(filepath.Join(root, ".docket/calendar.sh"))

	// A cache Chief writes from a connector.
	writeFile(t, root, ".docket/calendar.md", "# Calendar\n")
	again := "; for the agenda, read it now as .docket/calendar.md says"
	if got, _ := calendarPart(t, root); got != "calendar: not read yet"+again {
		t.Errorf("no cache: %q", got)
	}
	event := "- " + calDay(0) + " 23:58-00:30 Weekly sync (Ana, repeats)"
	cache := func(at time.Time, body string) {
		writeFile(t, root, ".docket/agenda/calendar.md", "read at "+at.Format("2006-01-02T15:04:05-07:00")+"\n"+body+"\n")
	}
	now := time.Now()
	for name, c := range map[string]struct {
		at         time.Time
		body, want string
	}{
		"fresh":       {now, event, event},
		"fresh empty": {now, "", "calendar: read, nothing left today"},
		"later":       {now, "- " + calDay(1) + " all day Offsite", "calendar: read, nothing left today"},
		"old":         {now.Add(-61 * time.Minute), event, "calendar: out of date" + again},
		"yesterday":   {now.AddDate(0, 0, -1), event, "calendar: out of date" + again},
		"the future":  {now.Add(2 * time.Hour), event, "calendar: out of date" + again},
		"other form":  {now, "## Today\n" + event, "calendar: a line is not in the format" + again + ": ## Today"},
	} {
		cache(c.at, c.body)
		if got, _ := calendarPart(t, root); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
	writeFile(t, root, ".docket/agenda/calendar.md", event+"\n")
	if got, _ := calendarPart(t, root); got != "calendar: out of date"+again {
		t.Errorf("no time in the cache: %q", got)
	}

	// The cache may hold today alone, so the week is read again even when the cache is fresh.
	cache(now, event)
	if got, _ := calendarPart(t, root, "--week"); got != "calendar: for the week, read it now through "+calDay(7)+" as .docket/calendar.md says, whatever number of days it gives" {
		t.Errorf("week from a connector: %q", got)
	}

	// Reading the same events again is no change; a new event is.
	cache(now, event)
	calendarPart(t, root)
	cache(now.Add(time.Second), event)
	if _, all := calendarPart(t, root, "--if-changed"); !strings.HasPrefix(all, "unchanged:") {
		t.Errorf("only the read time changed:\n%s", all)
	}
	cache(now, event+"\n- "+calDay(0)+" all day Offsite")
	if _, all := calendarPart(t, root, "--if-changed"); !strings.Contains(all, "Offsite") {
		t.Errorf("a new event:\n%s", all)
	}
	if got := gitOut(t, root, "status", "--porcelain"); strings.Contains(got, "agenda") {
		t.Errorf("git sees the cache: %q", got)
	}
}

// The Apple recipe's own script, run on a made-up database with the columns macOS uses.
func TestAppleCalendarRecipe(t *testing.T) {
	if out, err := exec.Command("sqlite3", ":memory:", "select unixepoch()").CombinedOutput(); err != nil {
		t.Skipf("needs sqlite3 3.38 or later: %v %s", err, out)
	}
	root := newTestSpace(t, "sp")
	recipe := readFile(t, root, ".claude/skills/agenda/calendars/apple.md")
	m := regexp.MustCompile("(?s)```sh\n(#!/bin/sh\n.*?)```").FindStringSubmatch(recipe)
	if m == nil {
		t.Fatal("no script in the recipe")
	}
	writeFile(t, root, ".docket/calendar.sh", strings.NewReplacer("SKIP", "'Birthdays','Dana''s'").Replace(m[1]))

	home := t.TempDir()
	db := filepath.Join(home, "Library/Group Containers/group.com.apple.calendar/Calendar.sqlitedb")
	os.MkdirAll(filepath.Dir(db), 0o755)
	t.Setenv("HOME", home)
	if got, _ := calendarPart(t, root); !strings.HasPrefix(got, "calendar: could not be read: ") {
		t.Errorf("no database: %q", got)
	}
	at := func(day int, clock string) string {
		return "unixepoch('" + calDay(day) + " " + clock + "','utc')-978307200"
	}
	sql := `create table Calendar(ROWID integer primary key, title text);
create table CalendarItem(ROWID integer primary key, summary text, all_day int, has_recurrences int, calendar_id int);
create table OccurrenceCache(day int, event_id int, calendar_id int, occurrence_date int, occurrence_start_date int, occurrence_end_date int);
insert into Calendar values (1,'Home'),(2,'Birthdays'),(3,'Dana''s');
insert into CalendarItem values (1,'Physical',0,0,1),(2,'Trip',1,0,1),(3,'Day off',1,0,1),(4,'Swim
lesson',0,1,1),(5,'A birthday',1,1,2),(6,'Not mine',0,0,3),(7,'Too far',0,0,1),(8,'Past',0,0,1),(9,'Last day',0,0,1),(10,null,1,0,1);
`
	add := func(id int, start, end string) {
		sql += "insert into OccurrenceCache values (0," + string(rune('0'+id%10)) + ",1," + start + "," + start + "," + end + ");\n"
	}
	add(1, at(2, "08:10"), at(2, "09:00"))
	add(2, at(3, "00:00"), at(6, "00:00"))
	add(2, at(3, "00:00"), at(6, "00:00")) // a cache row for each day of a long event
	add(3, at(1, "00:00"), at(1, "23:59:59"))
	add(4, at(2, "16:00"), at(2, "16:30"))
	add(5, at(1, "00:00"), at(2, "00:00"))
	add(6, at(1, "10:00"), at(1, "11:00"))
	add(7, at(8, "00:00"), at(8, "01:00"))
	add(8, at(-1, "10:00"), at(-1, "11:00"))
	add(9, at(7, "22:00"), at(7, "23:00"))
	sql += "insert into OccurrenceCache values (0,10,1," + at(4, "00:00") + ",null,null);\n"
	if out, err := exec.Command("sqlite3", db, sql).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := strings.Join([]string{
		"- " + calDay(1) + " all day Day off (Home)",
		"- " + calDay(2) + " 08:10-09:00 Physical (Home)",
		"- " + calDay(2) + " 16:00-16:30 Swim lesson (Home, repeats)",
		"- " + calDay(3) + " to " + calDay(5) + " Trip (Home)",
		"- " + calDay(4) + " all day (no title) (Home)",
		"- " + calDay(7) + " 22:00-23:00 Last day (Home)",
	}, "\n")
	if got, _ := calendarPart(t, root, "--week"); got != want {
		t.Errorf("events:\n%s\nwant:\n%s", got, want)
	}
}
