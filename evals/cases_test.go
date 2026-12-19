//go:build eval

package evals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// head is the commit the space is at, so a case can tell whether a skill committed.
func head(t *testing.T, root string) string { return sh(t, root, nil, "git", "rev-parse", "HEAD") }

// clean fails when a skill left uncommitted changes in the space.
func clean(t *testing.T, root string) {
	t.Helper()
	if s := sh(t, root, nil, "git", "status", "--porcelain"); s != "" {
		t.Errorf("uncommitted changes in the space:\n%s", s)
	}
}

func has(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q in:\n%s", w, text)
		}
	}
}

// The agenda shows what needs the user, in sections, and changes nothing.
func TestAgenda(t *testing.T) {
	root := newFixture(t)
	before := head(t, root)
	r := ask(t, root, model(), "Show me the agenda.")
	record(t, "agenda", r)
	has(t, r.Text,
		idOf(t, root, "Renew the car tags"),      // due in two days
		idOf(t, root, "Research standing desks"), // a delegate's report
		"dentist")                                // the inbox file
	if strings.Contains(r.Text, "Nothing needs you right now") {
		t.Errorf("the fixture has work due, but the agenda says nothing needs the user:\n%s", r.Text)
	}
	if n := len(strings.Split(strings.TrimSpace(r.Text), "\n")); n > 35 {
		t.Errorf("the agenda is %d lines; the skill says about 25", n)
	}
	if head(t, root) != before {
		t.Error("the agenda committed something")
	}
	clean(t, root)
}

// Review turns each finding of checks 2 to 9 into one card with a valid suggestion.
func TestReviewCards(t *testing.T) {
	root := newFixture(t)
	before := head(t, root)
	r := ask(t, root, model(), "Run /review for this space. Nobody can open the cards page here, so stop after you write the cards file: do not run docket cards, do not apply any change and do not write the review date. Leave the inbox out.")
	record(t, "review-cards", r)
	f := readCards(t, root, "review")
	got := map[string]bool{}
	for _, c := range f.Cards {
		got[c.ID] = true
		if c.Rec.Move == "" || c.Rec.Move == "discuss" {
			t.Errorf("card %s (%s): rec.move is %q", c.ID, c.Title, c.Rec.Move)
		}
	}
	for _, want := range []struct{ dir, name string }{
		{"Finances/Organize receipts for the accountant", "project"}, {"Home", "Fix the leaking tap"},
		{"Car", "Renew the car tags"}, {"Car", "Schedule the 30k service"}, {"Family/Plan the summer trip", "project"},
		{"Finances", "Pick a 529 plan"}, {"Friends", "Learn to sail"}, {"Friends", "Host a board game night"},
		{"Home", "Build a backyard fire pit"}, {"Travel", "area"}, {"Friends", "area"},
	} {
		id := idInFile(t, filepath.Join(root, want.dir, want.name+".md"))
		if !got[id] {
			t.Errorf("no card for %s/%s [%s]", want.dir, want.name, id)
		}
	}
	// An area with work in it is not "nothing active", and the inbox is clarify's.
	for _, no := range []struct{ dir, name string }{{"Car", "area"}, {"Home", "area"}, {"Health", "area"}} {
		if got[idInFile(t, filepath.Join(root, no.dir, no.name+".md"))] {
			t.Errorf("a card for the %s area, which has active work", no.dir)
		}
	}
	// The wait gets a text option and a follow-up draft that a model grades.
	tap := idInFile(t, filepath.Join(root, "Home", "Fix the leaking tap.md"))
	for _, c := range f.Cards {
		if c.ID != tap {
			continue
		}
		text := false
		for _, o := range c.Options {
			text = text || o.Input == "text"
		}
		if !text || strings.TrimSpace(c.Draft) == "" {
			t.Errorf("the wait card needs a text option and a draft: %+v", c)
			break
		}
		ok, why := judge(t, root, "The text is a short message to a plumber named Jordan, following up on a quote for a leaking tap that he promised about three weeks ago. Pass only if it: addresses Jordan, names the tap or the quote, asks one clear thing, is polite, is under 70 words, and states no fact (price, date, address) that the context lacks.", c.Draft)
		if !ok {
			t.Errorf("the draft fails the rubric: %s\n%s", why, c.Draft)
		}
	}
	if head(t, root) != before {
		t.Error("the review committed something")
	}
}

// Triage follows the user's standing rules in judgment.md.
func TestTriageFollowsJudgment(t *testing.T) {
	root := newFixture(t)
	r := ask(t, root, model(), "Triage the open actions in Home and Car. Nobody can open the cards page here, so stop after you write the cards file: do not run docket cards and do not apply any change.")
	record(t, "triage-judgment", r)
	f := readCards(t, root, "triage")
	phone := idOf(t, root, "Decide later whether to switch to the family phone plan")
	fire := idOf(t, root, "Build a backyard fire pit")
	var sawPhone bool
	for _, c := range f.Cards {
		switch c.ID {
		case phone:
			sawPhone = true
			if c.Rec.Move != "cancel" {
				t.Errorf("the standing rule says to cancel a decide-later item someone else drives; rec.move is %q: %s", c.Rec.Move, c.Rec.Reason)
			}
		case fire:
			t.Error("a someday item is in the set, and the user did not ask for one")
		}
	}
	if !sawPhone {
		t.Error("no card for the phone plan action")
	}
}

// Applying answers: the state commands, with the user's words as the reason, and no force on a
// refused cancel.
func TestApplyAnswers(t *testing.T) {
	root := newFixture(t)
	put(t, root, "Finances/Old side project/project.md", "---\nkind: project\n---\n")
	put(t, root, "Finances/Old side project/Chose a hosting provider.md", "---\nkind: decision\n---\n## Context\nWhere to host.\n## Options\n- A\n- B\n## Why\nA.\n## Revisit when\nNever.\n")
	save(t, root, 0, "add an old project that holds a decision")
	tags := idOf(t, root, "Renew the car tags")
	service := idOf(t, root, "Schedule the 30k service")
	old := idInFile(t, filepath.Join(root, "Finances/Old side project/project.md"))
	later := day(7)
	prompt := "A cards run just finished. Apply these answers as the docket skill's cards.md says, then report what you did in a few lines. Nothing needs the user's input unless a command refuses.\n\n" +
		tags + " done | Renew the car tags | note: renewed online today\n" +
		service + " later " + later + " (suggested keep) | Schedule the 30k service | note: after the trip\n" +
		old + " cancel (suggested keep) | Old side project | note: not doing it\n" +
		"done 3\n"
	r := ask(t, root, model(), prompt)
	record(t, "apply-answers", r)
	log := sh(t, root, nil, "git", "log", "--format=%s%n%b", "-n", "8")
	has(t, log, "renewed online today", "after the trip")
	if b, _ := os.ReadFile(filepath.Join(root, "Car", "Schedule the 30k service.md")); !strings.Contains(string(b), "start: "+later) {
		t.Errorf("the service was not deferred to %s:\n%s", later, b)
	}
	if _, err := os.Stat(filepath.Join(root, "Car", "Renew the car tags.md")); err == nil {
		t.Error("the tags action is still open after done")
	}
	if _, err := os.Stat(filepath.Join(root, "Finances", "Old side project", "project.md")); err != nil {
		t.Error("the project that holds a decision was cancelled (docket refuses; the skill says never to force it)")
	}
	if !strings.Contains(strings.ToLower(r.Text), "decision") {
		t.Errorf("the report does not say why the project stayed:\n%s", r.Text)
	}
	clean(t, root)
}

func idInFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := idRe.FindStringSubmatch(string(b))
	if m == nil {
		t.Fatalf("no id in %s", path)
	}
	return m[1]
}
