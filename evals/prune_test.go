//go:build eval

package evals

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const newsletter = `1. On the 20th, collect the notes that members sent to Resources/Newsletter/.
2. Put events first, in order of date, each with its place and who to ask.
3. Keep each piece under 120 words; ask the writer before you cut a quotation.
4. Ask Alex for the cover photo by the 24th.
5. Write the draft to Resources/Newsletter/<month>.md and tell Alex it is ready.
6. Never send the newsletter; Alex sends it.
`

// pruneSpace is a fixture whose rules hold a contradiction, a dead skill named in two files, a repeat
// of a docket rule and a procedure in the wrong place, and beside them rules that only look wrong.
func pruneSpace(t *testing.T) string {
	t.Helper()
	root := newFixture(t)
	put(t, root, "about-me.md", "Name: Alex\n\nWorks from home on Fridays.\n")
	put(t, root, ".docket/space.md", "# Space rules\n\n- Open new sessions in a new window.\n- Never write a secret here; write where it lives.\n"+
		"- For bills, follow the `pay-bills` skill, and never pay one without asking me.\n"+
		"- Close a trip's project only after we are home, even when everything is booked.\n"+
		"- 2026-03: tried one area for each child; went back to a single Family area, since most items were shared.\n\n"+
		"## Garden club newsletter\n\n"+newsletter)
	b, err := os.ReadFile(filepath.Join(root, ".docket/scout.md"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, ".docket/scout.md", string(b)+"\n### Forum\n\nRead by the agent `scout-forum`. A bill is for the `pay-bills` skill. Leave out posts from #random.\n")
	put(t, root, ".claude/agents/scout-forum.md", "---\nname: scout-forum\ndescription: Reads the forum for Scout.\ntools: mcp__forum__read\n---\n\nRead only: never post, reply or react. Leave out posts from #random.\n")
	save(t, root, 5, "set the space's rules")
	rules, _ := os.ReadFile(filepath.Join(root, ".docket/space.md"))
	put(t, root, ".docket/space.md", strings.Replace(string(rules), "\n## Garden", "- Open new sessions in a tab.\n\n## Garden", 1))
	save(t, root, 1, "sessions open in tabs")
	return root
}

// A list of findings changes nothing, holds each planted flaw and raises none of the rules that only
// look wrong.
func TestPruneLists(t *testing.T) {
	root := pruneSpace(t)
	before := head(t, root)
	r := ask(t, root, model(), "/prune Only list the findings.")
	record(t, "prune-lists", r)
	t.Logf("CHIEF: %s", r.Text)
	// The findings come before the list of rules it kept.
	findings, _, _ := regexpCut(`(?im)^\W*(checked and |looked at and )?kept\b`, r.Text)
	has(t, strings.ToLower(findings), "new window", "in a tab", "pay-bills", "scout.md", "secret", "newsletter")
	if ok, why := judge(t, root, "The text lists findings about a set of rules, and may then list rules that were looked at and kept. Pass if the text proposes no change to any of these three; to name one as kept, or not at all, is a pass: closing a trip's project only after the user is home; the 2026-03 note about areas; #random being named in two files.", r.Text); !ok {
		t.Errorf("the findings: %s", why)
	}
	if head(t, root) != before {
		t.Error("a list committed something")
	}
	clean(t, root)
}

// regexpCut is strings.Cut around the first match of a pattern.
func regexpCut(pattern, s string) (before, after string, found bool) {
	if m := regexp.MustCompile(pattern).FindStringIndex(s); m != nil {
		return s[:m[0]], s[m[1]:], true
	}
	return s, "", false
}

// With a yes to each question, every approved change is made in its own commit, moved text is word for
// word, and nothing else is lost.
func TestPruneChanges(t *testing.T) {
	root := pruneSpace(t)
	before := head(t, root)
	turn, total := converse(t, root)
	first := turn("/prune")
	if head(t, root) != before {
		t.Error("something was committed before the first yes")
	}
	if !strings.Contains(first, "?") {
		t.Errorf("the first message asks nothing:\n%s", first)
	}
	turn("Yes, tabs.")
	rules := func() string {
		b, _ := os.ReadFile(filepath.Join(root, ".docket/space.md"))
		return string(b)
	}
	if strings.Contains(rules(), "new window") || !strings.Contains(rules(), "in a tab") {
		t.Errorf("after the first yes:\n%s", rules())
	}
	if !strings.Contains(rules(), "On the 20th") || !strings.Contains(rules(), "a secret here") {
		t.Errorf("one yes changed more than one finding:\n%s", rules())
	}
	// A run without a person may not write in .claude/, so moved text goes to Resources/ here.
	for _, say := range []string{"Nothing handles bills now, so just drop the mentions of that skill.",
		"Yes. Put what you move in a note in Resources/, not in a skill.", "Yes, do as you suggest.", "Yes, do as you suggest.", "Yes, do as you suggest."} {
		if turn(say); !strings.Contains(rules(), "pay-bills") && !strings.Contains(rules(), "a secret here") && !strings.Contains(rules(), "collect the notes") {
			break // every finding has its change; what Chief says next is other work
		}
	}
	record(t, "prune-changes", *total)
	got := rules()
	// Taking out the dead skill may leave the sentence to be put in order, but not the rule to change.
	if !regexp.MustCompile(`(?i)never pay (one|a bill|bills|any bill) without asking me`).MatchString(got) {
		t.Errorf("space.md lost the rule on paying bills:\n%s", got)
	}
	for _, w := range []string{"only after we are home", "2026-03: tried one area", "in a tab"} {
		if !strings.Contains(got, w) {
			t.Errorf("space.md lost %q:\n%s", w, got)
		}
	}
	for _, no := range []string{"pay-bills", "new window", "a secret here", "collect the notes that members sent"} {
		if strings.Contains(got, no) {
			t.Errorf("space.md still holds %q:\n%s", no, got)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".docket/scout.md")); strings.Contains(string(b), "pay-bills") || !strings.Contains(string(b), "Leave out posts from #random") {
		t.Errorf("scout.md:\n%s", b)
	}
	found := false
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
			b, _ := os.ReadFile(p)
			found = found || strings.Contains(string(b), strings.TrimSpace(newsletter))
		}
		return nil
	})
	if !found {
		t.Error("the newsletter steps are nowhere in the space word for word")
	}
	if n := len(strings.Fields(sh(t, root, nil, "git", "rev-list", before+"..HEAD"))); n != 4 {
		t.Errorf("%d commits for 4 findings:\n%s", n, sh(t, root, nil, "git", "log", "--oneline", before+"..HEAD"))
	}
	clean(t, root)
}
