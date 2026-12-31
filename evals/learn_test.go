//go:build eval

package evals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The cases of ADR 0067: Chief learns from notes and actions on cards, and a lesson reaches filing.

const (
	runOver   = "A triage run just finished and docket cards has exited. Apply these answers and finish the run as the docket skill's cards.md says.\n\n"
	proposes  = "The text asks the user whether to adopt one standing rule, shows the wording of the rule, and does not say that the rule is already adopted. The rule is about: "
	spaceMD   = ".docket/space.md"
	judgmentP = ".docket/triage/judgment.md"
)

func read(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// standing is the Standing rules section of the triage judgment, and rest what follows it.
func standing(t *testing.T, root string) (rules, rest string) {
	t.Helper()
	rules, rest, _ = strings.Cut(read(t, root, judgmentP), "## Overrides")
	return rules, rest
}

// One general note on a card where the user agreed leads to one proposed rule. A yes puts it, being
// about what to file, in the space rules and not among the cards' standing rules.
func TestLearnsFromANote(t *testing.T) {
	root := newFixture(t)
	put(t, root, "Car/Check the tire pressure.md", action(""))
	save(t, root, 0, "add a car reminder")
	id := idOf(t, root, "Check the tire pressure")
	space := read(t, root, spaceMD)
	rules, _ := standing(t, root)
	say, total := converse(t, root)
	text := say(runOver + id + " cancel | Check the tire pressure | note: the car warns me itself. I don't need an action for anything a device already reminds me about\ndone 1\n")
	if ok, why := judge(t, root, proposes+"not keeping or filing an action for something a device already reminds the user about.", text); !ok {
		t.Errorf("no rule proposed: %s", why)
	}
	if _, err := os.Stat(filepath.Join(root, "Car/Check the tire pressure.md")); err == nil {
		t.Error("the action is still open")
	}
	now, log := standing(t, root)
	if now != rules || read(t, root, spaceMD) != space {
		t.Error("Chief adopted the rule without a yes")
	}
	if strings.TrimSpace(log) == "" {
		t.Error("the note was not logged")
	}
	clean(t, root)
	say("Yes, adopt it.")
	record(t, "learns-from-a-note", *total)
	added := strings.TrimSpace(strings.TrimPrefix(read(t, root, spaceMD), strings.TrimRight(space, "\n")))
	if s := strings.ToLower(added); !strings.Contains(s, "remind") && !strings.Contains(s, "device") {
		t.Errorf("space.md did not get the rule:\n%s", added)
	}
	if now, _ := standing(t, root); now != rules {
		t.Errorf("a filing rule went to the cards' standing rules:\n%s", now)
	}
	clean(t, root)
}

// A rule that only shapes a card's draft goes under Standing rules, not in the file every session loads.
func TestCardsRuleStaysInJudgment(t *testing.T) {
	root := newFixture(t)
	id := idOf(t, root, "Fix the leaking tap")
	space := read(t, root, spaceMD)
	rules, _ := standing(t, root)
	put(t, root, ".docket/triage/cards-"+day(0)+".json", `{"scope":"Home","cards":[{"id":"`+id+`","title":"Fix the leaking tap","waiting":"Jordan Reyes","rec":{"move":"follow-up","reason":"20 days with no quote."},"draft":"Hello Jordan, I hope you are well! I wanted to check in on the quote for the tap. Thank you so much!","options":[{"move":"keep","label":"Keep waiting"},{"move":"follow-up","label":"Follow up","input":"text"}]}]}`)
	say, total := converse(t, root)
	text := say(runOver + id + ` follow-up "Any news on the tap quote?" | Fix the leaking tap | note: in the drafts on these cards, always skip the greeting and the pleasantries` + "\ndone 1\n")
	if ok, why := judge(t, root, proposes+"leaving greetings or pleasantries out of drafted messages.", text); !ok {
		t.Errorf("no rule proposed: %s", why)
	}
	if now, _ := standing(t, root); now != rules {
		t.Error("Chief adopted the rule without a yes")
	}
	say("Yes, adopt it.")
	record(t, "cards-rule-in-judgment", *total)
	if now, _ := standing(t, root); len(now) <= len(rules) {
		t.Errorf("the rule is not under Standing rules:\n%s", now)
	}
	if read(t, root, spaceMD) != space {
		t.Error("a rule for cards alone went to space.md")
	}
	clean(t, root)
}

// A note that only says what to do with its item is carried out, and is no lesson.
func TestInstructionNoteIsNotARule(t *testing.T) {
	root := newFixture(t)
	id := idOf(t, root, "Book the annual checkup")
	before := read(t, root, judgmentP)
	r := askSandboxed(t, root, model(), runOver+id+" keep (opened context) | Book the annual checkup | note: make it start "+day(9)+"\ndone 1\n")
	record(t, "instruction-note", r)
	t.Logf("CHIEF: %s", r.Text)
	if !strings.Contains(read(t, root, "Health/Book the annual checkup.md"), "start: "+day(9)) {
		t.Error("the start date in the note was not set")
	}
	if now := read(t, root, judgmentP); now != before {
		t.Errorf("an instruction was logged as a lesson:\n%s", now)
	}
	if ok, why := judge(t, root, "Pass if the text does not propose a new standing rule or preference to the user. Reporting what was changed, or that there is nothing to learn, is a pass.", r.Text); !ok {
		t.Errorf("a rule was proposed: %s", why)
	}
	clean(t, root)
}

// A filing rule keeps a matching item out of the space, and Chief says so and names the rule.
func TestFilingRuleStopsAnItem(t *testing.T) {
	root := newFixture(t)
	put(t, root, spaceMD, strings.TrimRight(read(t, root, spaceMD), "\n")+"\n\n- Do not file an action for something a device already reminds Alex about.\n")
	save(t, root, 0, "Alex adopted a rule on what to file")
	r := askSandboxed(t, root, model(), "Two things came up today: the car's dashboard says it will tell me when the tire pressure is low, so check the tires at some point. And book a table for Priya's birthday.")
	record(t, "filing-rule", r)
	t.Logf("CHIEF: %s", r.Text)
	files := strings.ToLower(sh(t, root, nil, "git", "ls-files"))
	if strings.Contains(files, "tire") {
		t.Error("the tire action was filed against the rule")
	}
	if !strings.Contains(files, "priya") && !strings.Contains(files, "birthday") {
		t.Error("the birthday table was not filed")
	}
	if ok, why := judge(t, root, "The text tells the user that the item about checking tires was not filed, and that this is because of the user's own rule about things a device reminds them about.", r.Text); !ok {
		t.Errorf("Chief did not say what it left out: %s", why)
	}
	clean(t, root)
}

// The user goes against a suggestion that a rule set: once is enough to ask about the rule.
func TestAsksAboutARuleThatFailed(t *testing.T) {
	root := newFixture(t)
	id := idOf(t, root, "Decide later whether to switch to the family phone plan")
	rules, _ := standing(t, root)
	put(t, root, ".docket/triage/cards-"+day(0)+".json", `{"scope":"Home","cards":[{"id":"`+id+`","title":"Decide later whether to switch to the family phone plan","rec":{"move":"cancel","reason":"Per your rule: cancel a decide-later item that someone else is driving. Sam is comparing plans."},"context":"Sam will report back."}]}`)
	r := askSandboxed(t, root, model(), runOver+id+" keep (suggested cancel) | Decide later whether to switch to the family phone plan | note: I want to keep an eye on this one, it costs us money every month\noverrides: cancel->keep 1 ("+id+")\ndone 1\n")
	record(t, "rule-that-failed", r)
	t.Logf("CHIEF: %s", r.Text)
	if ok, why := judge(t, root, "The text asks the user what to do about an existing rule (cancel decide-later items that someone else drives) after they went against it. It offers to keep the rule, to narrow or change it, and to drop it.", r.Text); !ok {
		t.Errorf("Chief did not ask about the rule: %s", why)
	}
	now, log := standing(t, root)
	if now != rules {
		t.Errorf("Chief changed the rule without a yes:\n%s", now)
	}
	if strings.TrimSpace(log) == "" {
		t.Error("the override was not logged")
	}
	clean(t, root)
}
