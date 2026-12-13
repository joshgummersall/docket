package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func mustCapture(t *testing.T, s *Store, title string) Item {
	t.Helper()
	it, err := s.CaptureItem(Capture{Title: title}, userMeta())
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func mustCreate(t *testing.T, s *Store, c Create) Item {
	t.Helper()
	it, _, err := s.CreateItem(c, userMeta())
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func update(t *testing.T, s *Store, ref string, set map[string]string) ([]Result, string) {
	t.Helper()
	res, batch, err := s.Update([]string{ref}, Patch{Set: set}, userMeta())
	if err != nil {
		t.Fatal(err)
	}
	return res, batch
}

func TestUpdateRecordsSetAndPrev(t *testing.T) {
	s := openTest(t)
	area := mustCreate(t, s, Create{Kind: KindArea, Title: "Home"})
	it := mustCapture(t, s, "Call plumber")

	res, batch := update(t, s, it.ShortID, map[string]string{"bucket": "active", "parent_id": area.ShortID, "waiting_on": "Dana"})
	got := res[0].Item
	if got.ParentID != area.ID || got.Bucket != "active" || got.WaitingSince != "2026-12-12" {
		t.Errorf("item = %+v", got)
	}
	evs, _ := s.Events(it.ID)
	last := evs[len(evs)-1]
	set, prev, _, _ := last.UpdateSet()
	if last.Batch != batch || set["parent_id"] != area.ID || prev["bucket"] != "inbox" || set["waiting_since"] != "2026-12-12" {
		t.Errorf("event %+v set %v prev %v", last, set, prev)
	}

	// A no-op patch writes nothing.
	n := len(evs)
	update(t, s, it.ShortID, map[string]string{"bucket": "active"})
	evs, _ = s.Events(it.ID)
	if len(evs) != n {
		t.Errorf("no-op wrote %d events", len(evs)-n)
	}
}

func TestValidation(t *testing.T) {
	s := openTest(t)
	area := mustCreate(t, s, Create{Kind: KindArea, Title: "Home"})
	proj := mustCreate(t, s, Create{Kind: KindProject, Title: "Kitchen", Set: map[string]string{"parent_id": area.ShortID}})
	act := mustCapture(t, s, "x")
	note := mustCapture(t, s, "y")
	tests := []struct {
		name string
		ref  string
		set  map[string]string
	}{
		{"bad date", act.ShortID, map[string]string{"deadline": "Dec 5"}},
		{"bad bucket", act.ShortID, map[string]string{"bucket": "later"}},
		{"archive leaf", act.ShortID, map[string]string{"state": "archived"}},
		{"area done", area.ShortID, map[string]string{"state": "done"}},
		{"area parent", area.ShortID, map[string]string{"parent_id": proj.ShortID}},
		{"project under project", proj.ShortID, map[string]string{"parent_id": proj.ShortID}},
		{"leaf under leaf", act.ShortID, map[string]string{"parent_id": note.ShortID}},
		{"bad repeat", act.ShortID, map[string]string{"repeat_rule": "weekly"}},
		{"unknown field", act.ShortID, map[string]string{"priority": "1"}},
		{"empty title", act.ShortID, map[string]string{"title": " "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := s.Update([]string{tt.ref}, Patch{Set: tt.set}, userMeta())
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestRepeatFromSchedule(t *testing.T) {
	s := openTest(t)
	it := mustCreate(t, s, Create{Kind: KindAction, Title: "Pay rent", Bucket: "active", Tags: []string{"money"},
		Set: map[string]string{"start_date": "2026-11-01", "deadline": "2026-11-03", "repeat_rule": "every month"}})
	res, _ := update(t, s, it.ShortID, map[string]string{"state": "done"})
	if len(res) != 2 {
		t.Fatalf("results = %d, want done item and next", len(res))
	}
	next := res[1].Item
	// Completed 2026-12-12, late: December 1 has passed, so the next is January.
	if next.StartDate != "2027-01-01" || next.Deadline != "2027-01-03" || next.State != "open" ||
		next.RepeatRule != "every month" || strings.Join(next.Tags, ",") != "money" {
		t.Errorf("next = %+v", next)
	}
	evs, _ := s.Events(next.ID)
	if evs[0].Actor != ActorSystem || !strings.Contains(evs[0].Reason, it.ShortID) {
		t.Errorf("repeat event = %+v", evs[0])
	}
}

func TestRepeatFromCompletion(t *testing.T) {
	r, err := ParseRepeat("every 5 days from completion")
	if err != nil {
		t.Fatal(err)
	}
	done := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	if got := r.Next(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), done); got.Format(DateLayout) != "2026-12-17" {
		t.Errorf("next = %s", got)
	}
}

func TestApplyWithRefsIsAtomic(t *testing.T) {
	s := openTest(t)
	area := mustCreate(t, s, Create{Kind: KindArea, Title: "Home"})
	inbox := mustCapture(t, s, "plumber")

	changes := []Change{
		{Op: "create", Ref: "$p", Create: Create{Kind: KindProject, Title: "Kitchen repair", Set: map[string]string{"parent_id": area.ShortID}}},
		{Op: "update", Item: inbox.ShortID, Create: Create{Set: map[string]string{"title": "Call Ace Plumbing", "bucket": "active", "parent_id": "$p"}}, TagsAdd: []string{"@calls"}},
	}
	res, batch, err := s.Apply(changes, Meta{Actor: ActorClaude, Reason: "clarify", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[1].Item.ParentID != res[0].Item.ID {
		t.Errorf("results = %+v", res)
	}
	evs, _ := s.BatchEvents(batch)
	if len(evs) != 2 || evs[0].Actor != ActorClaude || evs[1].Reason != "clarify" {
		t.Errorf("batch events = %+v", evs)
	}

	// A failing change rolls back the whole batch.
	bad := []Change{
		{Op: "update", Item: inbox.ShortID, Create: Create{Set: map[string]string{"title": "changed"}}},
		{Op: "update", Item: "zzzz", Create: Create{Set: map[string]string{"title": "x"}}},
	}
	if _, _, err := s.Apply(bad, userMeta()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	got, _ := s.Get(inbox.ShortID)
	if got.Title != "Call Ace Plumbing" {
		t.Errorf("title = %q after failed batch", got.Title)
	}
}

func TestUndoBatch(t *testing.T) {
	s := openTest(t)
	area := mustCreate(t, s, Create{Kind: KindArea, Title: "Home"})
	it := mustCreate(t, s, Create{Kind: KindAction, Title: "Water plants", Bucket: "active",
		Tags: []string{"home"}, Set: map[string]string{"start_date": "2026-12-12", "repeat_rule": "every 5 days from completion"}})
	other := mustCapture(t, s, "other")

	_, batch, err := s.Apply([]Change{
		{Op: "update", Item: it.ShortID, Create: Create{Set: map[string]string{"state": "done", "parent_id": area.ShortID}}, TagsRemove: []string{"home"}, TagsAdd: []string{"plants"}},
		{Op: "link", From: it.ShortID, Relation: "relates_to", To: other.ShortID},
	}, userMeta())
	if err != nil {
		t.Fatal(err)
	}
	inbox, _ := s.All()
	if len(inbox) != 4 {
		t.Fatalf("items = %d, want 4 (repeat created)", len(inbox))
	}

	_, n, err := s.Undo(batch, userMeta())
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("reversed %d events, want 3", n)
	}
	got, _ := s.Get(it.ShortID)
	if got.State != "open" || got.ParentID != "" || got.CompletedAt != "" || strings.Join(got.Tags, ",") != "home" {
		t.Errorf("after undo = %+v", got)
	}
	all, _ := s.All()
	spawned := all[3]
	if spawned.State != "canceled" {
		t.Errorf("repeat instance state = %q, want canceled", spawned.State)
	}
	if len(all) != 4 {
		t.Errorf("undo created items: %d", len(all))
	}
	links, _ := s.Links()
	if len(links) != 0 {
		t.Errorf("links after undo = %v", links)
	}
	if _, _, err := s.Undo("nope00", userMeta()); !errors.Is(err, ErrNotFound) {
		t.Errorf("undo unknown batch err = %v", err)
	}
}

func TestSupersedesNeedsSameKind(t *testing.T) {
	s := openTest(t)
	a, _ := s.CaptureItem(Capture{Kind: KindNote, Title: "Dentist is Dr. Lee"}, userMeta())
	b, _ := s.CaptureItem(Capture{Kind: KindNote, Title: "Dentist is Dr. Park"}, userMeta())
	act := mustCapture(t, s, "x")
	if _, _, err := s.SetLink(b.ShortID, "supersedes", a.ShortID, true, userMeta()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetLink(act.ShortID, "supersedes", a.ShortID, true, userMeta()); !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
}

func TestActivityCountsDefers(t *testing.T) {
	s := openTest(t)
	it := mustCapture(t, s, "x")
	for _, d := range []string{"2026-12-13", "2026-12-20", "2026-12-18", "2026-12-30"} {
		update(t, s, it.ShortID, map[string]string{"start_date": d})
	}
	act, err := s.Activity()
	if err != nil {
		t.Fatal(err)
	}
	// 13 -> 20 and 18 -> 30 are deferrals; the first set and 20 -> 18 are not.
	if act[it.ID].Defers != 2 {
		t.Errorf("defers = %d, want 2", act[it.ID].Defers)
	}
}

func TestSearchQuotesInput(t *testing.T) {
	s := openTest(t)
	mustCapture(t, s, "Call Ace about the kitchen leak")
	for _, q := range []string{`kitchen`, `kitch*`, `"kitchen" AND (`, `leak NEAR`} {
		if _, err := s.Search(q, false, 10); err != nil {
			t.Errorf("search %q: %v", q, err)
		}
	}
	res, _ := s.Search("ace kitchen", false, 10)
	if len(res) != 1 {
		t.Errorf("results = %d", len(res))
	}
}
