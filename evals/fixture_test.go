//go:build eval

package evals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The fixture is a made-up space with the shape of a real one: several areas, projects with and
// without a next action, a wait that went stale, a deferred action, a decision due, a delegate
// with a report, someday items and an area with nothing in it. Every name, place and amount is
// invented, so it is safe in git. Dates are relative to today; commits are backdated, because the
// review reads age from git.

func day(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }

func put(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// save commits everything as it stood daysAgo days ago.
func save(t *testing.T, root string, daysAgo int, why string) {
	t.Helper()
	d := time.Now().AddDate(0, 0, -daysAgo).Format("2006-01-02T12:00:00")
	sh(t, root, []string{"GIT_AUTHOR_DATE=" + d, "GIT_COMMITTER_DATE=" + d}, docketBin, "commit", why, "--actor", "agent")
}

func action(extra string) string { return "---\nkind: action\n" + extra + "---\n" }

func newFixture(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	sh(t, tmp, nil, docketBin, "init", "sp")
	root := filepath.Join(tmp, "sp")

	// Forty days ago: the things that have since gone stale.
	for _, a := range []string{"Finances", "Home", "Car", "Family", "Friends", "Travel"} {
		put(t, root, a+"/area.md", "---\nkind: area\n---\n")
	}
	put(t, root, "People/Jordan Reyes.md", "# Jordan Reyes\nWho: the plumber, from Northwind Plumbing.\nReach: text, replies slowly.\n")
	put(t, root, "Family/Plan the summer trip/project.md", "---\nkind: project\n---\nA week at the lake in July.\n")
	put(t, root, "Family/Plan the summer trip/Book the lake cabin.md", action(""))
	put(t, root, "Finances/Pick a 529 plan.md", "---\nkind: decision\nrevisit: "+day(-3)+"\n---\n## Context\nWhich state plan to use for the kids' college fund.\n## Options\n- Plan A: low fees.\n- Plan B: better investment menu.\n## Why\nPlan A, because of the fees.\n## Revisit when\nAfter the new year.\n")
	save(t, root, 45, "set up the trip and the 529 decision")

	// Twenty days ago: a wait begins; an action is deferred again and again.
	put(t, root, "Home/Fix the leaking tap.md", action("waiting_on: Jordan Reyes\nwaiting_since: "+day(-20)+"\n")+"Jordan said he would send a quote for the tap.\n")
	save(t, root, 20, "waiting on Jordan for the tap quote")
	put(t, root, "Car/Schedule the 30k service.md", action("deferred: 4\n")+"Book the dealer for the 30,000 mile service.\n")
	save(t, root, 12, "defer the service again")

	// Today: the rest.
	put(t, root, "Finances/Organize receipts for the accountant/project.md", "---\nkind: project\n---\nGather the year's receipts for the accountant.\n")
	put(t, root, "Finances/Refinance quote/project.md", "---\nkind: project\n---\n")
	put(t, root, "Finances/Refinance quote/Ask Northwind Credit Union for a rate quote.md", action(""))
	put(t, root, "Car/Renew the car tags.md", action("deadline: "+day(2)+"\n")+"Renew online; the notice is in the glovebox.\n")
	put(t, root, "Home/Research standing desks.md", action("waiting_on: eval:docket:delegate:d4f2\n")+"Find a good standing desk under $600.\n\n## Report\n\nThe Fernhill 60 is the best value at $489; it ships in a week.\n")
	put(t, root, "Home/Decide later whether to switch to the family phone plan.md", action("")+"Sam is already comparing plans and will report back.\n")
	put(t, root, "Health/area.md", "---\nkind: area\n---\n")
	put(t, root, "Health/Book the annual checkup.md", action(""))
	put(t, root, "Friends/Learn to sail.md", "---\nkind: action\nstate: someday\n---\n")
	put(t, root, "Friends/Host a board game night.md", "---\nkind: action\nstate: someday\n---\n")
	put(t, root, "Home/Build a backyard fire pit.md", "---\nkind: action\nstate: someday\n---\n")
	put(t, root, "Inbox/call about the dentist bill.md", "Call the dental office about the $84 bill on the March statement.\n")
	put(t, root, ".docket/triage/judgment.md", "# Triage judgment\n\n## Standing rules\n\n- Prefer cancel for \"decide later\" items that someone else is already driving; the user does not need to track them.\n\n## Overrides\n")
	save(t, root, 0, "add the rest of the fixture")
	return root
}

// TestFixture checks the fixture itself, without claude: the review must find what the evals
// expect it to find.
func TestFixture(t *testing.T) {
	root := newFixture(t)
	out := sh(t, root, nil, docketBin, "review")
	for _, want := range []string{
		"Organize receipts for the accountant", // 2: no next action
		"Fix the leaking tap",                  // 3: waiting too long
		"Renew the car tags",                   // 4: deadline
		"Schedule the 30k service",             // 5: deferred 3+
		"Plan the summer trip",                 // 6: stale
		"Pick a 529 plan",                      // 7: decision due
		"Learn to sail",                        // 8: someday
		"nothing active",                       // 9: Travel
	} {
		if !strings.Contains(out, want) {
			t.Errorf("docket review lacks %q:\n%s", want, out)
		}
	}
}
