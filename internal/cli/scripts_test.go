package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fakeTerminal is a .docket/terminal.sh whose terminals are files in $TERMS.
const fakeTerminal = `case "$1" in
  self) echo "$SELF" ;;
  open) shift; echo "$FAKE_ID"; for a in "$@"; do echo "$a"; done >"$TERMS/$FAKE_ID" ;;
  show) cat "$TERMS/$2" ;;
  close) rm "$TERMS/$2" ;;
esac
`

// docket's terminal.sh notes what it opens, and never closes this session's own terminal (ADR 0057).
func TestTerminalScript(t *testing.T) {
	root := newTestSpace(t, "My docket")
	terms := t.TempDir()
	term := func(self, id string, args ...string) (string, error) {
		c := exec.Command("sh", append([]string{filepath.Join(root, ".claude/skills/docket/terminal.sh")}, args...)...)
		c.Dir = t.TempDir()
		c.Env = append(os.Environ(), "SELF="+self, "FAKE_ID="+id, "TERMS="+terms, "DOCKET_TERMINAL_WAIT=0")
		out, err := c.CombinedOutput()
		return string(out), err
	}
	open := []string{"open", "sp-scout", "docket", "scout", "a b"}
	if out, err := term("me", "new", open...); err == nil || !strings.Contains(out, "terminals.md") {
		t.Errorf("no .docket/terminal.sh: %v %s", err, out)
	}
	writeFile(t, root, ".docket/terminal.sh", fakeTerminal)
	note := filepath.Join(root, ".docket/sessions/sp-scout.terminal")

	out, err := term("me", "new", open...)
	if err != nil || !strings.Contains(out, "sp-scout\ndocket\nscout\na b\n") {
		t.Fatalf("open: %v %s", err, out)
	}
	if b, _ := os.ReadFile(note); string(b) != "new\n" {
		t.Errorf("note: %q", b)
	}
	if got := gitOut(t, root, "status", "--porcelain"); strings.Contains(got, "sessions") {
		t.Errorf("git sees the note: %q", got)
	}

	// Its own terminal, or one it cannot tell from its own, stays open and noted.
	for _, self := range []string{"new", ""} {
		if out, err := term(self, "", "close", "sp-scout"); err == nil {
			t.Errorf("self %q: closed: %s", self, out)
		}
		if _, err := os.Stat(filepath.Join(terms, "new")); err != nil {
			t.Errorf("self %q: the terminal is gone", self)
		}
	}
	if out, err := term("me", "", "close", "sp-scout"); err != nil {
		t.Errorf("close: %v %s", err, out)
	}
	for _, f := range []string{note, filepath.Join(terms, "new")} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("%s is still there", f)
		}
	}
	if out, err := term("me", "", "close", "sp-scout"); err == nil || !strings.Contains(out, "no terminal is noted") {
		t.Errorf("close twice: %v %s", err, out)
	}

	// An ID that is wrong is not noted.
	for _, id := range []string{"me", "", "two\nlines"} {
		if out, err := term("me", id, open...); err == nil {
			t.Errorf("ID %q: accepted: %s", id, out)
		}
		if _, err := os.Stat(note); err == nil {
			t.Errorf("ID %q: noted", id)
		}
	}
	for _, args := range [][]string{{}, {"open", "../x", "c"}, {"open", "x"}, {"close"}, {"list", "x"}} {
		if out, err := term("me", "new", args...); err == nil || !strings.Contains(out, "usage") {
			t.Errorf("%v: %v %s", args, err, out)
		}
	}
}

// A terminal is titled with its session's name, also through a .docket/terminal.sh from before
// 0.36.2. One that looked for the title Scout can match the end of the name, as the changelog says.
func TestTerminalTitles(t *testing.T) {
	root := newTestSpace(t, "sp")
	branching := "case \"$1 $2\" in \"open \"*:scout) echo split >\"$TERMS/split\" ;; esac\n" + fakeTerminal
	const scout, delegate = "docket:sp:scout", "docket:sp:delegate:x8w5"
	for _, tt := range []struct {
		name, script string
		args         []string
		want         string
		split        bool
	}{
		{"scout", fakeTerminal, []string{scout, "docket", "scout"}, scout + "\ndocket\nscout\n", false},
		{"resumed scout", fakeTerminal, []string{scout, "docket", "scout", "--resume"}, scout + "\ndocket\nscout\n--resume\n", false},
		{"delegate", fakeTerminal, []string{delegate, "docket", "delegate", "x8w5"}, delegate + "\ndocket\ndelegate\nx8w5\n", false},
		{"delegate from before 0.35.0", fakeTerminal, []string{"sp-delegate-x8w5", "docket", "delegate", "x8w5"}, "sp-delegate-x8w5\ndocket\ndelegate\nx8w5\n", false},
		{"the old call with a title", fakeTerminal, []string{delegate, "Weekly digest", "docket", "delegate", "x8w5"}, delegate + "\ndocket\ndelegate\nx8w5\n", false},
		{"a program that runs docket", fakeTerminal, []string{delegate, "env", "docket", "delegate", "x8w5"}, delegate + "\nenv\ndocket\ndelegate\nx8w5\n", false},
		{"a script that splits for Scout", branching, []string{scout, "docket", "scout"}, scout + "\ndocket\nscout\n", true},
		{"its delegates", branching, []string{delegate, "docket", "delegate", "x8w5"}, delegate + "\ndocket\ndelegate\nx8w5\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			writeFile(t, root, ".docket/terminal.sh", tt.script)
			terms := t.TempDir()
			c := exec.Command("sh", append([]string{filepath.Join(root, ".claude/skills/docket/terminal.sh"), "open"}, tt.args...)...)
			c.Env = append(os.Environ(), "SELF=me", "FAKE_ID=new", "TERMS="+terms, "DOCKET_TERMINAL_WAIT=0")
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			if got := readFile(t, terms, "new"); got != tt.want {
				t.Errorf("title and command:\n%swant:\n%s", got, tt.want)
			}
			if _, err := os.Stat(filepath.Join(terms, "split")); (err == nil) != tt.split {
				t.Errorf("split: %v, want %v", err == nil, tt.split)
			}
		})
	}
}

// The Rex script takes the new pane's ID, not the caller's, which comes first in Rex's output.
func TestRexTerminalRecipe(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("needs jq")
	}
	root := newTestSpace(t, "sp")
	m := regexp.MustCompile("(?s)## Rex\n\n```sh\n(.*?)```").FindStringSubmatch(readFile(t, root, ".claude/skills/docket/terminals.md"))
	if m == nil {
		t.Fatal("no Rex script")
	}
	writeFile(t, root, ".docket/terminal.sh", m[1])
	bin := t.TempDir()
	writeFile(t, bin, "rex", "#!/bin/sh\necho \"$@\" >>\"$0.log\"\n[ \"$1\" = window ] && echo '{\"anchor_id\":\"block:mine\",\"block_ids\":[\"block:new\"]}'\nexit 0\n")
	os.Chmod(filepath.Join(bin, "rex"), 0o755)
	run := func(args ...string) string {
		c := exec.Command("sh", append([]string{".claude/skills/docket/terminal.sh"}, args...)...)
		c.Dir = root
		c.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "REX_BLOCK=block:mine", "DOCKET_TERMINAL_WAIT=0")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		return string(out)
	}
	run("open", "docket:sp:scout", "docket", "scout")
	if got := readFile(t, root, ".docket/sessions/sp-scout.terminal"); got != "block:new\n" {
		t.Errorf("noted %q", got)
	}
	run("close", "docket:sp:scout")
	log := readFile(t, bin, "rex.log")
	if !strings.Contains(log, "window new docket:sp:scout -c ") || !strings.Contains(log, "--focus=false --json -- docket scout\n") || !strings.HasSuffix(log, "block close block:new\n") {
		t.Errorf("rex calls:\n%s", log)
	}
}

// Each source recipe's own script, run on a made-up database with the columns the app uses. What is
// private, deleted, skipped, too old or still being written must not come out.
func TestSourceRecipes(t *testing.T) {
	if out, err := exec.Command("sqlite3", ":memory:", "select unixepoch()").CombinedOutput(); err != nil {
		t.Skipf("needs sqlite3 3.38 or later: %v %s", err, out)
	}
	root := newTestSpace(t, "sp")
	home, bin := t.TempDir(), t.TempDir()
	writeFile(t, bin, "osascript", "#!/bin/sh\nfor a in \"$@\"; do last=$a; done\necho \"{\\\"id\\\":\\\"$last\\\"}\"\n")
	os.Chmod(filepath.Join(bin, "osascript"), 0o755)
	const day = "86400"
	at := func(ago string) string { return "unixepoch()-978307200-(" + ago + ")" }

	for _, c := range []struct {
		name, db, sql string
		fill          []string
		since         string // days ago
		want, not     []string
	}{
		{"antinote", "Library/Containers/com.chabomakers.Antinote/Data/Library/Application Support/cd-v1-notes.sqlite",
			`create table ZNOTE(ZID blob, ZLASTMODIFIED, ZCONTENT, ZSOFTDELETED, ZISARCHIVED, ZISPRIVATE, ZISLOCKED);
insert into ZNOTE values (x'01',` + at("7200") + `,'keepme',0,0,0,0),(x'02',` + at("7200") + `,'deleted',1,0,0,0),(x'03',` + at("7200") + `,'archived',0,1,0,0),
(x'04',` + at("7200") + `,'private',0,0,1,0),(x'05',` + at("7200") + `,'locked',0,0,0,1),(x'06',` + at("5*"+day) + `,'tooold',0,0,0,0),(x'07',` + at("60") + `,'typing',0,0,0,0);`,
			nil, "1", []string{"keepme"}, []string{"deleted", "archived", "private", "locked", "tooold", "typing"}},
		{"apple-calendar", "Library/Group Containers/group.com.apple.calendar/Calendar.sqlitedb",
			`create table Calendar(title); create table CalendarItem(UUID, summary, all_day, has_recurrences, description, last_modified, calendar_id);
create table OccurrenceCache(event_id, occurrence_date);
insert into Calendar values ('Home'),('Birthdays');
insert into CalendarItem values ('a','keepme',0,0,'',` + at("7200") + `,1),('b','skipped',0,0,'',` + at("7200") + `,2),('c','tooold',0,0,'',` + at("5*"+day) + `,1),('d','typing',0,0,'',` + at("60") + `,1),('e','faraway',0,0,'',` + at("7200") + `,1);
insert into OccurrenceCache values (1,` + at("-"+day) + `),(2,` + at("-"+day) + `),(3,` + at("-"+day) + `),(4,` + at("-"+day) + `),(5,` + at("-100*"+day) + `);`,
			[]string{"SKIP", "'Birthdays'"}, "1", []string{"keepme"}, []string{"skipped", "tooold", "typing", "faraway"}},
		{"apple-reminders", "Library/Group Containers/group.com.apple.reminders/Container_v1/Stores/Data-1.sqlite",
			`create table ZREMCDREMINDER(Z_PK integer primary key, ZIDENTIFIER blob, ZTITLE, ZNOTES, ZALLDAY, ZDUEDATE, ZLASTMODIFIEDDATE, ZLIST, ZCOMPLETED, ZMARKEDFORDELETION);
create table ZREMCDBASELIST(Z_PK integer primary key, ZNAME); create table Z_PRIMARYKEY(Z_ENT, Z_NAME);
create table ZREMCDOBJECT(Z_ENT, ZMARKEDFORDELETION, ZREMINDER, ZREMINDER1, ZREMINDER2, ZREMINDER3, ZREMINDER4, ZREMINDER5);
insert into ZREMCDBASELIST values (1,'TODO'),(2,'Grocery'); insert into Z_PRIMARYKEY values (9,'REMCDRecurrenceRule');
insert into ZREMCDREMINDER values (1,x'01','keepme','',0,0,` + at("7200") + `,1,0,0),(2,x'02','skipped','',0,0,` + at("7200") + `,2,0,0),(3,x'03','finished','',0,0,` + at("7200") + `,1,1,0),
(4,x'04','deleted','',0,0,` + at("7200") + `,1,0,1),(5,x'05','repeating','',0,0,` + at("7200") + `,1,0,0),(6,x'06','tooold','',0,0,` + at("5*"+day) + `,1,0,0);
insert into ZREMCDOBJECT values (9,0,null,null,5,null,null,null);`,
			[]string{"STORE", "Data-1.sqlite", "LISTS", "'TODO'"}, "1", []string{"keepme"}, []string{"skipped", "finished", "deleted", "repeating", "tooold"}},
		{"apple-notes", "Library/Group Containers/group.com.apple.notes/NoteStore.sqlite",
			`create table Z_METADATA(Z_UUID); insert into Z_METADATA values ('U');
create table ZICCLOUDSYNCINGOBJECT(Z_PK integer primary key, ZNOTE1, ZFOLDER, ZTYPEUTI1, ZALTTEXT, ZTITLE2, ZMARKEDFORDELETION, ZISPASSWORDPROTECTED, ZMODIFICATIONDATE1);
insert into ZICCLOUDSYNCINGOBJECT(Z_PK,ZTITLE2) values (1,'Notes'),(2,'Family');
insert into ZICCLOUDSYNCINGOBJECT(Z_PK,ZFOLDER,ZISPASSWORDPROTECTED,ZMODIFICATIONDATE1) values (10,1,0,` + at("7200") + `),(11,2,0,` + at("7200") + `),(12,1,1,` + at("7200") + `),(13,1,0,` + at("7200") + `),(14,1,0,` + at("1.5*"+day) + `),(15,1,0,` + at("5*"+day) + `);
insert into ZICCLOUDSYNCINGOBJECT(ZNOTE1,ZTYPEUTI1,ZALTTEXT) select Z_PK,'com.apple.notes.inlinetextattachment.hashtag','#Docket' from ZICCLOUDSYNCINGOBJECT where Z_PK in (10,11,12,14,15);`,
			// p14 changed before SINCE, but within the day it goes further back.
			[]string{"TAG", "#docket", "SKIP", "'Family','Recently Deleted'"}, "1", []string{"ICNote/p10", "ICNote/p14"}, []string{"p11", "p12", "p13", "p15"}},
		{"apple-mail", "Library/Mail/V10/MailData/Envelope Index",
			`create table mailboxes(url); create table addresses(address); create table subjects(subject);
create table messages(mailbox, sender, subject, deleted, date_received);
insert into mailboxes values ('imap://A/INBOX'),('imap://A/Junk'),('imap://WORK/INBOX'); insert into addresses values ('dana@example.com');
insert into subjects values ('keepme'),('junk'),('work'),('deleted'),('syncedlate'),('tooold');
insert into messages values (1,1,1,0,unixepoch()-7200),(2,1,2,0,unixepoch()-7200),(3,1,3,0,unixepoch()-7200),(1,1,4,1,unixepoch()-7200),(1,1,5,0,unixepoch()-2*86400),(1,1,6,0,unixepoch()-9*86400);`,
			[]string{"MAILDIR", "V10", "SKIPACCOUNTS", "and mb.url not like 'imap://WORK/%'"}, "1", []string{"keepme", "syncedlate"}, []string{"junk", "work", "deleted", "tooold"}},
	} {
		recipe := readFile(t, root, ".claude/skills/scout/sources/"+c.name+".md")
		m := regexp.MustCompile("(?s)```sh\n(#!/bin/sh\n.*?)```").FindStringSubmatch(recipe)
		if m == nil {
			t.Errorf("%s: no script", c.name)
			continue
		}
		path := ".docket/sources/" + c.name + ".sh"
		_, section, _ := strings.Cut(recipe, "## The section")
		if !strings.Contains(section, "sh "+path+" SINCE") || strings.Contains(section, "sqlite3") {
			t.Errorf("%s: the section does not just run %s", c.name, path)
		}
		writeFile(t, root, path, strings.NewReplacer(c.fill...).Replace(m[1]))
		sh := func(args ...string) (string, error) {
			cmd := exec.Command("sh", append([]string{path}, args...)...)
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
		since, _ := exec.Command("sqlite3", ":memory:", "select unixepoch()-86400*"+c.since).Output()
		now := strings.TrimSpace(string(since))
		if out, err := sh(now); err == nil {
			t.Errorf("%s: no database, and no error: %s", c.name, out)
		}
		db := filepath.Join(home, c.db)
		os.MkdirAll(filepath.Dir(db), 0o755)
		if out, err := exec.Command("sqlite3", db, c.sql).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", c.name, err, out)
		}
		out, err := sh(now + ".25")
		if err != nil {
			t.Errorf("%s: %v %s", c.name, err, out)
		}
		for _, s := range c.want {
			if !strings.Contains(out, s) {
				t.Errorf("%s: lacks %s:\n%s", c.name, s, out)
			}
		}
		for _, s := range c.not {
			if strings.Contains(out, s) {
				t.Errorf("%s: shows %s:\n%s", c.name, s, out)
			}
		}
		for _, bad := range []string{"", "0 or 1=1", "SINCE"} {
			if out, err := sh(bad); err == nil {
				t.Errorf("%s %q: %s", c.name, bad, out)
			}
		}
		// Nothing new prints nothing.
		if out, err := sh("99999999999"); err != nil || strings.TrimSpace(out) != "" {
			t.Errorf("%s: nothing new: %v %q", c.name, err, out)
		}
		if c.name == "apple-mail" {
			msg := "Subject: x\r\nContent-Type: text/html\r\n\r\n<style>p{}</style><p>See&nbsp;you</p>"
			n, _ := json.Marshal(len(msg))
			writeFile(t, home, "Library/Mail/V10/A/Messages/42.emlx", string(n)+"\n"+msg+"<plist/>")
			if out, err := sh("read", "42"); err != nil || strings.TrimSpace(out) != "See you" {
				t.Errorf("read: %v %q", err, out)
			}
			for _, bad := range []string{"7", "", "*"} {
				if out, err := sh("read", bad); err == nil {
					t.Errorf("read %q: %s", bad, out)
				}
			}
		}
	}
}
