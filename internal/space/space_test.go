package space

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local)

// isolateGit gives the test an identity and none of the user's git config.
func isolateGit(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
}

// newSpace creates a space in a temp folder, with git isolated from the
// user's config.
func newSpace(t *testing.T) string {
	t.Helper()
	isolateGit(t)
	root, err := Init(filepath.Join(t.TempDir(), "space"), ActorUser, "dev", false)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func write(t *testing.T, root, rel, text string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func load(t *testing.T, root string) *Space {
	t.Helper()
	sp, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return sp
}

func commit(t *testing.T, root, reason string) CommitResult {
	t.Helper()
	res, err := load(t, root).Commit(Commit{Reason: reason, Actor: ActorAgent, Today: today})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// home writes an area, a project and two actions, and commits them.
func home(t *testing.T) string {
	root := newSpace(t)
	write(t, root, "Home/area.md", "---\nkind: area\n---\n")
	write(t, root, "Home/Kitchen/project.md", "---\nkind: project\ndeadline: 2026-12-15\n---\nFix the leak.\n")
	write(t, root, "Home/Kitchen/Call plumber.md", "---\nkind: action\ntags: [\"@calls\"]\n---\nAce Plumbing.\n")
	write(t, root, "Home/Kitchen/Buy washer.md", "---\nkind: action\nwaiting_on: Dana\n---\n")
	write(t, root, "Home/Pay rent.md", "---\nkind: action\nrepeat: every month\nstart: 2026-12-13\ndeadline: 2026-12-15\n---\nRent.\n")
	commit(t, root, "set up")
	return root
}

func TestInitWritesSpaceAndKeepsClaudeMD(t *testing.T) {
	root := newSpace(t)
	for _, f := range []string{".docket/config.toml", ".gitignore", "AGENTS.md", ".docket/space.md", "Inbox/.gitkeep", "_archive/.gitkeep", "Resources/.gitkeep",
		".claude/skills/docket/SKILL.md", ".claude/skills/clarify/SKILL.md", ".claude/skills/review/SKILL.md", ".claude/skills/scout/SKILL.md", ".claude/skills/triage/SKILL.md", ".docket/scout.md"} {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("init did not write %s", f)
		}
	}
	if !strings.Contains(read(t, root, "AGENTS.md"), "chief of staff") {
		t.Error("AGENTS.md does not state the role")
	}
	if !strings.Contains(read(t, root, "AGENTS.md"), "call the user by name") {
		t.Error("AGENTS.md does not say to name the user")
	}
	if !strings.HasSuffix(read(t, root, "AGENTS.md"), "\n@.docket/space.md\n") {
		t.Error("AGENTS.md does not import .docket/space.md")
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Error("init wrote CLAUDE.md")
	}
	if !strings.Contains(read(t, root, ".gitignore"), "*.pdf") {
		t.Error(".gitignore does not ignore PDFs")
	}
	if !strings.Contains(read(t, root, ".claude/skills/clarify/SKILL.md"), "name: clarify\n") {
		t.Error("the clarify skill is not named clarify")
	}
	if out, err := Git(root, "", "ls-files", ".claude/skills"); err != nil || !strings.Contains(out, "review/SKILL.md") || !strings.Contains(out, "agenda/SKILL.md") {
		t.Errorf("init did not commit the skills: %q %v", out, err)
	}
	if got := read(t, root, ClaudeSettings); got != "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false\n}\n" {
		t.Errorf("settings.json: %q", got)
	}
	if _, err := Init(root, ActorUser, "dev", false); err == nil {
		t.Error("init over an existing space succeeded")
	}

	// A folder with its own CLAUDE.md keeps it, after an upgrade too (ADR 0060).
	dir := filepath.Join(t.TempDir(), "mine")
	write(t, dir, "CLAUDE.md", "my rules\n")
	write(t, dir, ClaudeSettings, "{\n  \"model\": \"opus\"\n}\n")
	if _, err := Init(dir, ActorUser, "dev", false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, ClaudeSettings); got != "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false,\n  \"model\": \"opus\"\n}\n" {
		t.Errorf("init did not merge settings.json: %q", got)
	}
	if _, _, err := Update(dir, ActorUser, "v9.0.0"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "CLAUDE.md"); got != "my rules\n" {
		t.Errorf("init or upgrade changed CLAUDE.md: %q", got)
	}
}

func TestFindWalksUp(t *testing.T) {
	root := newSpace(t)
	sub := filepath.Join(root, "Home", "Kitchen")
	os.MkdirAll(sub, 0o755)
	got, err := Find(sub)
	if err != nil || got != root {
		t.Errorf("Find(%s) = %q, %v; want %s", sub, got, err, root)
	}
	if _, err := Find(t.TempDir()); err == nil {
		t.Error("Find outside a space succeeded")
	}
}

func TestCommitAssignsIDsAndRecordsActor(t *testing.T) {
	root := home(t)
	sp := load(t, root)
	if len(sp.Items) != 5 || len(sp.ByID) != 5 {
		t.Fatalf("want 5 items with IDs, got %d items, %d IDs", len(sp.Items), len(sp.ByID))
	}
	call, _ := sp.Lookup("Home/Kitchen/Call plumber.md", root)
	if !validID(call.ID) || call.Project == nil || call.Project.Title != "Kitchen" || call.Area.Title != "Home" {
		t.Errorf("call: id %q project %v area %v", call.ID, call.Project, call.Area)
	}
	if !strings.HasPrefix(read(t, root, "Home/Kitchen/Call plumber.md"), "---\nkind: action\nid: "+call.ID+"\n") {
		t.Error("id not written after kind")
	}
	if !strings.HasSuffix(read(t, root, "Home/Kitchen/Call plumber.md"), "---\nAce Plumbing.\n") {
		t.Error("body changed")
	}
	washer, _ := sp.Lookup("Home/Kitchen/Buy washer.md", root)
	if washer.WaitingSince != "2026-12-13" {
		t.Errorf("waiting_since = %q", washer.WaitingSince)
	}
	msg, _ := Git(root, "", "log", "-1", "--format=%B")
	if msg != "set up\n\nActor: agent" {
		t.Errorf("commit message %q", msg)
	}
	if res := commit(t, root, "again"); res.Hash != "" {
		t.Error("committed with no changes")
	}

	// Clearing waiting_on drops waiting_since.
	write(t, root, washer.Path, "---\nkind: action\nid: "+washer.ID+"\nwaiting_since: 2026-12-01\n---\n")
	commit(t, root, "got it")
	if strings.Contains(read(t, root, washer.Path), "waiting_since") {
		t.Error("stray waiting_since kept")
	}
}

func TestCommitRefusesInvalidSpace(t *testing.T) {
	root := home(t)
	id := load(t, root).Items[0].ID
	cases := map[string]string{
		"x.md":                        "---\nkind: action\nbogus: 1\n---\n",
		"y.md":                        "---\nkind: action\nstart: tomorow\n---\n",
		"z.md":                        "---\nkind: action\nstate: done\n---\n",
		"w.md":                        "---\nkind: action\nstart: 2026-12-20\ndeadline: 2026-12-19\n---\n",
		"r.md":                        "---\nkind: action\nrepeat: sometimes\n---\n",
		"d.md":                        "---\nkind: action\nid: " + id + "\n---\n",
		"k.md":                        "---\nkind: task\n---\n",
		"Home/Kitchen/Sub/project.md": "---\nkind: project\n---\n",
		"Work/area.md":                "---\nkind: action\n---\n",
		"p.md":                        "---\nkind: project\n---\n",
		"note.md":                     "See [zz99].\n",
		"bad.md":                      "---\nkind: action\ntags: [a\n---\n",
	}
	for f, text := range cases {
		write(t, root, f, text)
		_, err := load(t, root).Commit(Commit{Reason: "bad", Actor: ActorAgent, Today: today})
		if err == nil || !strings.Contains(err.Error(), f+":") {
			t.Errorf("%s: want an error naming it, got %v", f, err)
		}
		os.Remove(filepath.Join(root, f))
	}
	if _, err := load(t, root).Commit(Commit{Reason: "", Actor: ActorAgent}); err == nil {
		t.Error("commit without a reason succeeded")
	}
	if _, err := load(t, root).Commit(Commit{Reason: "x", Actor: "bot"}); err == nil {
		t.Error("commit with an unknown actor succeeded")
	}
}

func TestLinks(t *testing.T) {
	text := "See [k3f9] and [a1b2] [c3d4], not [e5f6][g7h8], [2024], [test], [x], `[ab12]`, [text](http://x), [r2d2]: url\n```\n[ef34]\n```\n"
	got := strings.Join(Links(text), " ")
	if got != "k3f9 a1b2 c3d4" {
		t.Errorf("Links = %q", got)
	}
	root := home(t)
	id := load(t, root).Items[0].ID
	write(t, root, "notes.md", "Relates to ["+id+"].\n")
	commit(t, root, "link resolves")
}

func TestCommitRefusesSecrets(t *testing.T) {
	root := home(t)
	write(t, root, "wifi.md", "password: hunter2\n")
	_, err := load(t, root).Commit(Commit{Reason: "x", Actor: ActorUser, Today: today})
	if err == nil || !strings.Contains(err.Error(), "wifi.md") {
		t.Fatalf("secret committed: %v", err)
	}
	if st, _ := Git(root, "", "diff", "--cached", "--name-only"); st != "" {
		t.Errorf("refused commit left files staged: %s", st)
	}
	if _, err := load(t, root).Commit(Commit{Reason: "x", Actor: ActorUser, Today: today, Force: true}); err != nil {
		t.Error(err)
	}
	// An unrelated later edit to the file is not refused again.
	write(t, root, "wifi.md", "password: hunter2\nRouter in the hall.\n")
	commit(t, root, "add router")
}

func TestDoneArchivesAndRepeats(t *testing.T) {
	root := home(t)
	sp := load(t, root)
	rent, _ := sp.Lookup("Home/Pay rent.md", root)
	lines, err := sp.Close([]*Item{rent}, StateDone, today, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("lines %q", lines)
	}
	old := read(t, root, "Home/_archive/Pay rent.md")
	if !strings.Contains(old, "state: done\ncompleted: 2026-12-13\n") || !strings.Contains(old, "id: "+rent.ID) {
		t.Errorf("archived file:\n%s", old)
	}
	next := read(t, root, "Home/Pay rent.md")
	if next != "---\nkind: action\nrepeat: every month\nstart: 2027-01-13\ndeadline: 2027-01-15\n---\nRent.\n" {
		t.Errorf("next occurrence:\n%s", next)
	}
	commit(t, root, "done")
	if n := load(t, root).ByID; len(n) != 6 {
		t.Errorf("want 6 IDs after repeat, got %d", len(n))
	}
}

func TestClosingProjectWithOpenItemsNeedsForce(t *testing.T) {
	root := home(t)
	sp := load(t, root)
	p, err := sp.Lookup("Home/Kitchen", root)
	if err != nil || p.Kind != KindProject {
		t.Fatalf("lookup by folder: %v %v", p, err)
	}
	if _, err := sp.Close([]*Item{p}, StateCanceled, today, false); err == nil {
		t.Fatal("closed a project with open actions")
	}
	if _, err := sp.Close([]*Item{p}, StateCanceled, today, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, root, "_archive/Kitchen/project.md"), "state: canceled") {
		t.Error("project folder not archived")
	}
	commit(t, root, "cancel kitchen")
	v := NewView(load(t, root), today)
	if strings.Contains(v.TodayList(), "Call plumber") {
		t.Error("archived project's actions still show")
	}
	area, _ := load(t, root).Lookup("Home", root)
	if _, err := load(t, root).Close([]*Item{area}, StateDone, today, true); err == nil {
		t.Error("closed an area")
	}
}

func TestDeferCountsAndRespectsDeadline(t *testing.T) {
	root := home(t)
	sp := load(t, root)
	call, _ := sp.Lookup("Home/Kitchen/Call plumber.md", root)
	if _, err := sp.Defer(call, "2026-12-18", today); err != nil {
		t.Fatal(err)
	}
	commit(t, root, "defer")
	call, _ = load(t, root).Lookup(call.ID, root)
	if call.Start != "2026-12-18" || call.Deferred != 1 {
		t.Errorf("start %s deferred %d", call.Start, call.Deferred)
	}
	rent, _ := load(t, root).Lookup("Home/Pay rent.md", root)
	if _, err := load(t, root).Defer(rent, "2026-12-20", today); err == nil {
		t.Error("deferred past the deadline")
	}
	if _, err := load(t, root).Defer(call, "2026-12-13", today); err == nil {
		t.Error("deferred to today")
	}
}

func TestViews(t *testing.T) {
	root := home(t)
	write(t, root, "Inbox/scan.pdf", "x")
	write(t, root, "Someday trip.md", "---\nkind: action\nstate: someday\n---\n")
	write(t, root, "Decide car.md", "---\nkind: decision\nrevisit: 2026-12-01\n---\n")
	commit(t, root, "more")
	v := NewView(load(t, root), today)
	got := v.TodayList()
	for _, want := range []string{"## Deadlines", "Pay rent", "Kitchen _(project)_", "## Decisions to revisit", "Decide car", "## Anytime", "Call plumber · Kitchen · #@calls", "`Home/Kitchen/Call plumber.md`"} {
		if !strings.Contains(got, want) {
			t.Errorf("today lacks %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"Buy washer", "Someday trip"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("today shows %q", unwanted)
		}
	}
	if w := v.Waiting(); !strings.Contains(w, "Buy washer · Kitchen · waiting on Dana since today") {
		t.Errorf("waiting:\n%s", w)
	}
	r := v.Review(func(string) string { return "2026-10-01" })
	for _, want := range []string{"1. Inbox (1 to file)", "`Inbox/scan.pdf`", "Kitchen _(project)_ · Home · **due 2026-12-15 Tue (2d)** · `Home/Kitchen/project.md` · untouched 73 days", "Someday trip", "1 active project(s)"} {
		if !strings.Contains(r, want) {
			t.Errorf("review lacks %q:\n%s", want, r)
		}
	}
}

func TestUpcomingEndsWithTheNextDateByArea(t *testing.T) {
	root := newSpace(t)
	if got := NewView(load(t, root), today).Upcoming(false); strings.Contains(got, "Next date by area") {
		t.Errorf("a summary with nothing scheduled:\n%s", got)
	}
	write(t, root, "Work/area.md", "---\nkind: area\n---\n")
	write(t, root, "Work/Plan offsite.md", "---\nkind: action\nstart: 2026-12-28\n---\n")
	write(t, root, "Home/area.md", "---\nkind: area\n---\n")
	write(t, root, "Home/Sweep chimney.md", "---\nkind: action\nstart: 2026-12-30\n---\n")
	write(t, root, "Home/Kitchen/project.md", "---\nkind: project\ndeadline: 2027-01-05\n---\n")
	write(t, root, "Home/Kitchen/Order tiles.md", "---\nkind: action\nstart: 2026-12-20\ndeadline: 2026-12-24\n---\n")
	write(t, root, "Car/area.md", "---\nkind: area\n---\n")
	write(t, root, "Car/Renew permit.md", "---\nkind: action\ndeadline: 2027-03-01\n---\n")
	write(t, root, "Garden/area.md", "---\nkind: area\n---\n")
	write(t, root, "Garden/Rake leaves.md", "---\nkind: action\n---\n")
	write(t, root, "No area.md", "---\nkind: action\nstart: 2026-12-18\n---\n")
	commit(t, root, "set up")
	v := NewView(load(t, root), today)
	for all, want := range map[bool]string{
		false: "\n\n## Next date by area\n\n- Home: 2026-12-20 Sun\n- Work: 2026-12-28 Mon\n\n",
		true:  "\n\n## Next date by area\n\n- Car: 2027-03-01 Mon\n- Home: 2026-12-20 Sun\n- Work: 2026-12-28 Mon\n\n",
	} {
		if got := v.Upcoming(all); !strings.HasSuffix(got, want) {
			t.Errorf("upcoming (all %v) does not end with %q:\n%s", all, want, got)
		}
	}
}

func TestMonthEndRepeatsClamp(t *testing.T) {
	r, _ := ParseRepeat("every month")
	d := func(s string) time.Time { t, _ := time.Parse(DateLayout, s); return t }
	if got := r.Next(d("2027-01-31"), d("2027-01-31")).Format(DateLayout); got != "2027-02-28" {
		t.Errorf("Jan 31 + 1 month = %s", got)
	}
	y, _ := ParseRepeat("every year")
	if got := y.Next(d("2028-02-29"), d("2028-02-29")).Format(DateLayout); got != "2029-02-28" {
		t.Errorf("Feb 29 + 1 year = %s", got)
	}
	if _, err := ParseRepeat("every 9223372036854775807 days"); err == nil {
		t.Error("huge interval accepted")
	}
}

func TestParseDate(t *testing.T) {
	for in, want := range map[string]string{"tomorrow": "2026-12-14", "fri": "2026-12-18", "sun": "2026-12-20", "+2w": "2026-12-27", "2027-01-02": "2027-01-02"} {
		if got, err := ParseDate(in, today); err != nil || got != want {
			t.Errorf("ParseDate(%q) = %q, %v; want %s", in, got, err, want)
		}
	}
}

func TestParseActor(t *testing.T) {
	for in, want := range map[string]string{"user": "user", "agent": "agent", "claude": "agent"} {
		if got, err := ParseActor(in); err != nil || got != want {
			t.Errorf("ParseActor(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ParseActor("codex"); err == nil {
		t.Error("ParseActor took codex")
	}
}

func TestAnActionCanWaitOnAnItem(t *testing.T) {
	root := newSpace(t)
	write(t, root, "Health/area.md", "---\nkind: area\n---\n")
	write(t, root, "Health/Check benefits balance.md", "---\nkind: action\nid: m9eg\ndeadline: 2026-12-14\n---\n")
	write(t, root, "Health/Order new glasses.md", "---\nkind: action\nid: 8zgc\ndeadline: 2026-12-31\nwaiting_on: [m9eg]\n---\n")
	write(t, root, "Health/Book eye exam.md", "---\nkind: action\nid: 4kq2\nwaiting_on: \"[m9eg]\"\n---\n")
	commit(t, root, "set up")

	sp := load(t, root)
	glasses := sp.ByID["8zgc"]
	if glasses.WaitsOnItem() != "m9eg" || sp.ByID["4kq2"].WaitsOnItem() != "m9eg" {
		t.Fatalf("waits on: %q, %q", glasses.WaitingOn, sp.ByID["4kq2"].WaitingOn)
	}
	v := NewView(sp, today)
	if w := v.Waiting(); !strings.Contains(w, "waiting on [m9eg] Check benefits balance") {
		t.Errorf("waiting:\n%s", w)
	}
	if tl := v.TodayList(); strings.Contains(tl, "Book eye exam") || strings.Contains(tl, "Order glasses") {
		t.Errorf("a waiting action showed in today:\n%s", tl)
	}

	lines, err := sp.Close([]*Item{sp.ByID["m9eg"]}, StateDone, today, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(lines, "\n"); !strings.Contains(got, "Now a next action: [8zgc] Order new glasses (was waiting on [m9eg])") ||
		!strings.Contains(got, "Now a next action: [4kq2] Book eye exam") {
		t.Errorf("done:\n%s", got)
	}
	if body := read(t, root, "Health/Order new glasses.md"); strings.Contains(body, "waiting_") {
		t.Errorf("waiting fields left:\n%s", body)
	}
	commit(t, root, "benefits checked")
}

func TestWaitingOnAnItemIsChecked(t *testing.T) {
	root := newSpace(t)
	write(t, root, "Home/area.md", "---\nkind: area\n---\n")
	write(t, root, "Home/Pick paint.md", "---\nkind: action\nid: p4nt\n---\n")
	write(t, root, "Home/Paint the hall.md", "---\nkind: action\nid: h4wy\nwaiting_on: [p4nt]\n---\n")
	commit(t, root, "set up")

	// Canceling the blocker releases the action with a warning.
	sp := load(t, root)
	lines, err := sp.Close([]*Item{sp.ByID["p4nt"]}, StateCanceled, today, false)
	if err != nil || !strings.Contains(strings.Join(lines, "\n"), "No longer waits on canceled [p4nt]: [h4wy] Paint the hall") {
		t.Errorf("cancel: %v\n%s", err, strings.Join(lines, "\n"))
	}
	commit(t, root, "no paint")

	for body, want := range map[string]string{
		"waiting_on: [zz99]\n": "waiting_on [zz99] matches no item",
		"waiting_on: [h4wy]\n": "is this item itself",
		"waiting_on: [p4nt]\n": "Pick paint is already closed",
	} {
		write(t, root, "Home/Paint the hall.md", "---\nkind: action\nid: h4wy\n"+body+"---\n")
		if errs := strings.Join(load(t, root).Validate(), "\n"); !strings.Contains(errs, want) {
			t.Errorf("%s: want %q, got:\n%s", strings.TrimSpace(body), want, errs)
		}
	}
	// A person's name is still a person.
	write(t, root, "Home/Paint the hall.md", "---\nkind: action\nid: h4wy\nwaiting_on: Dana\n---\n")
	if errs := load(t, root).Validate(); len(errs) > 0 {
		t.Errorf("waiting on a person: %v", errs)
	}
}

func TestPlainFilesCarryTheirOwnFrontmatter(t *testing.T) {
	root := newSpace(t)
	write(t, root, "Work/area.md", "---\nkind: area\n---\n")
	write(t, root, "Work/Risk register.md", "---\ntype: live\nowner: me\n---\n# Risks\n")
	if errs := load(t, root).Validate(); len(errs) > 0 {
		t.Errorf("a plain file with its own labels: %v", errs)
	}
	write(t, root, "Work/Risk register.md", "---\nkind: live\n---\n")
	if errs := strings.Join(load(t, root).Validate(), "\n"); !strings.Contains(errs, `kind "live"`) {
		t.Errorf("kind: live was accepted: %s", errs)
	}
}

func TestQuietSettings(t *testing.T) {
	allSet := `{"bashEditDiffEnabled": true, "viewMode": "default", "autoMemoryEnabled": true, "respectGitignore": true, "includeGitInstructions": true}`
	for _, c := range []struct {
		old, want string
		changed   bool
	}{
		{"", "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false\n}\n", true},
		{"{}\n", "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false\n}\n", true},
		{`{"a": 1}`, "{\n  \"bashEditDiffEnabled\": false,\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false,\"a\": 1}", true},
		{`{"bashEditDiffEnabled": true}`, "{\n  \"viewMode\": \"focus\",\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false,\"bashEditDiffEnabled\": true}", true},
		{`{"viewMode": "default"}`, "{\n  \"bashEditDiffEnabled\": false,\n  \"autoMemoryEnabled\": false,\n  \"respectGitignore\": false,\n  \"includeGitInstructions\": false,\"viewMode\": \"default\"}", true},
		{allSet, allSet, false},
		{"// mine\n{}", "// mine\n{}", false},
		{"[]", "[]", false},
		{"null", "null", false},
	} {
		got, changed := quietSettings(c.old)
		if got != c.want || changed != c.changed {
			t.Errorf("quietSettings(%q) = %q, %v; want %q, %v", c.old, got, changed, c.want, c.changed)
		}
		if changed {
			var m map[string]any
			if err := json.Unmarshal([]byte(got), &m); err != nil || m["bashEditDiffEnabled"] == nil || m["viewMode"] == nil {
				t.Errorf("quietSettings(%q) gave invalid JSON %q: %v", c.old, got, err)
			}
		}
	}
}

// docket's manual goes in AGENTS.md, so a user's own stops init and upgrade before they change anything.
func TestAUsersAgentsFileIsRefused(t *testing.T) {
	isolateGit(t)
	dir := filepath.Join(t.TempDir(), "mine")
	write(t, dir, "AGENTS.md", "my agent rules\n")
	if _, err := Init(dir, ActorUser, "dev", false); err == nil || !strings.Contains(err.Error(), "AGENTS.md is yours") {
		t.Errorf("init: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("a refused init left %v", entries)
	}
	// A space made by an older docket, which kept the user's file.
	root := newSpace(t)
	if _, err := Git(root, "", "update-ref", "-d", "HEAD"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "AGENTS.md", "my agent rules\n")
	Git(root, "", "add", "-A")
	if _, err := Git(root, "", "commit", "-q", "-m", "Create docket space"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Update(root, ActorUser, "v9.0.0"); err == nil || !strings.Contains(err.Error(), "AGENTS.md is yours") {
		t.Errorf("upgrade: %v", err)
	}
	if got := read(t, root, "AGENTS.md"); got != "my agent rules\n" {
		t.Errorf("upgrade changed AGENTS.md: %q", got)
	}
}

// A manual the user edited is still docket's: git has the version docket wrote.
func TestUpgradeRewritesAnEditedManual(t *testing.T) {
	root := newSpace(t)
	write(t, root, "AGENTS.md", "all mine now\n")
	write(t, root, "CLAUDE.md", manualHeading+"\n")
	Git(root, "", "add", "-A")
	if _, err := Git(root, "", "commit", "-q", "-m", "edit"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Update(root, ActorUser, "v9.0.0"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, root, "AGENTS.md"); got != agentsMD {
		t.Errorf("AGENTS.md: %q", got[:40])
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Error("upgrade kept docket's old CLAUDE.md")
	}
}

// init commits what is in the folder, so it checks that for secrets first, and leaves no trace when it refuses.
func TestInitRefusesASecret(t *testing.T) {
	isolateGit(t)
	for _, repo := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "mine")
		write(t, dir, "notes/wifi.md", "password: hunter2\n")
		if repo {
			if _, err := Git(dir, "", "init", "-q"); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Init(dir, ActorUser, "dev", false); err == nil || !strings.Contains(err.Error(), "notes/wifi.md looks like it contains a password") {
			t.Errorf("repo %v: %v", repo, err)
		}
		want := 1
		if repo {
			want = 2 // .git stays
		}
		if entries, _ := os.ReadDir(dir); len(entries) != want {
			t.Errorf("repo %v: a refused init left %v", repo, entries)
		}
		if _, err := Init(dir, ActorUser, "dev", true); err != nil {
			t.Errorf("repo %v: with force: %v", repo, err)
		}
	}
	// What the new .gitignore leaves out is not committed, so it is not checked.
	dir := filepath.Join(t.TempDir(), "scans")
	write(t, dir, "tax/w2.pdf", "SSN 123-45-6789\n")
	if _, err := Init(dir, ActorUser, "dev", false); err != nil {
		t.Error(err)
	}
}

// A refused commit changes no file, and a reason is checked like a file.
func TestRefusedSecretsChangeNothing(t *testing.T) {
	root := newSpace(t)
	body := "---\nkind: action\n---\npassword: hunter2\n"
	write(t, root, "Call Ace.md", body)
	sp, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := sp.Commit(Commit{Reason: "x", Actor: ActorAgent, Today: time.Now()})
	if err == nil || len(res.Fixes) != 0 || read(t, root, "Call Ace.md") != body {
		t.Errorf("%v, %v: %q", err, res.Fixes, read(t, root, "Call Ace.md"))
	}
	write(t, root, "Call Ace.md", "---\nkind: action\n---\n")
	if sp, err = Load(root); err != nil {
		t.Fatal(err)
	}
	c := Commit{Reason: "set the wifi, password: hunter2", Actor: ActorAgent, Today: time.Now()}
	if _, err := sp.Commit(c); err == nil || !strings.Contains(err.Error(), "the reason looks like") {
		t.Errorf("reason: %v", err)
	}
	c.Force = true
	if _, err := sp.Commit(c); err != nil {
		t.Errorf("with force: %v", err)
	}
}

// Files keep the names they had before ADR 0062, so --resume still finds an older session.
func TestSessionStem(t *testing.T) {
	for session, want := range map[string]string{
		ChiefSession("my-docket"): "my-docket-chief", ScoutSession("home"): "home-scout",
		DelegateSession("home", "x8w5"): "home-delegate-x8w5", "home-delegate-x8w5": "home-delegate-x8w5",
		ChiefSession("docket"): "docket-chief",
	} {
		if got, err := sessionStem(session); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", session, got, err, want)
		}
	}
	for _, bad := range []string{"", ":chief", "a::b", "a:$(x)", "a/b:chief", "a:"} {
		if got, err := sessionStem(bad); err == nil {
			t.Errorf("%q: accepted as %q", bad, got)
		}
	}
}

// The prune skill tells the user's skills from docket's by a list, which must name each one docket ships.
func TestPruneListsDocketsSkills(t *testing.T) {
	b, err := skills.ReadFile("skills/prune/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(b), "docket's skills are ")
	list, _, _ = strings.Cut(list, ";")
	got := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(list, -1)
	var names []string
	for _, m := range got {
		names = append(names, m[1])
	}
	if want := skillNames(); strings.Join(names, " ") != strings.Join(want, " ") {
		t.Errorf("the prune skill lists %v; docket ships %v", names, want)
	}
}
