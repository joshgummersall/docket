package store

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Two processes writing at once wait for each other instead of failing.
func TestParallelWritersAndFirstOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "docket.db")
	const n = 4
	stores := make([]*Store, n)
	var wg sync.WaitGroup
	errs := make(chan error, 100)
	for i := range stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s, err := Open(path) // all race to create and migrate
			if err != nil {
				errs <- err
				return
			}
			stores[i] = s
		}(i)
	}
	wg.Wait()
	for i := 0; i < 40; i++ {
		s := stores[i%n]
		if s == nil {
			break
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := s.CaptureItem(Capture{Title: fmt.Sprintf("c%d", i)}, Meta{Actor: ActorUser, Now: t0}); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	for _, s := range stores {
		if s != nil {
			defer s.Close()
		}
	}
	items, _ := stores[0].Inbox()
	if len(items) != 40 {
		t.Errorf("items = %d, want 40", len(items))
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

func TestReopenDoesNotStartSecondSeries(t *testing.T) {
	s := openTest(t)
	it := mustCreate(t, s, Create{Kind: KindAction, Title: "Water plants", Bucket: "active",
		Set: map[string]string{"start_date": "2026-12-10", "repeat_rule": "every 5 days"}})
	update(t, s, it.ShortID, map[string]string{"state": "done"})
	update(t, s, it.ShortID, map[string]string{"state": "open"})
	update(t, s, it.ShortID, map[string]string{"state": "done"})
	all, _ := s.All()
	open := 0
	for _, x := range all {
		if x.State == StateOpen {
			open++
		}
	}
	if len(all) != 2 || open != 1 {
		t.Errorf("items = %d, open = %d; want 2 items, 1 open", len(all), open)
	}
}

func TestUndoRefusesToOverwriteLaterChanges(t *testing.T) {
	s := openTest(t)
	a := mustCreate(t, s, Create{Kind: KindAction, Title: "Daily", Bucket: "active",
		Set: map[string]string{"start_date": "2026-12-12", "repeat_rule": "every day"}})
	res, b1 := update(t, s, a.ShortID, map[string]string{"state": "done"})
	b := res[1].Item
	update(t, s, b.ShortID, map[string]string{"state": "done"})

	_, _, err := s.Undo(b1, userMeta())
	if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), b.ShortID) {
		t.Fatalf("err = %v, want a conflict naming [%s]", err, b.ShortID)
	}
	forced := userMeta()
	forced.Force = true
	if _, _, err := s.Undo(b1, forced); err != nil {
		t.Errorf("forced undo: %v", err)
	}

	// Different fields do not conflict.
	x := mustCapture(t, s, "x")
	_, bx := update(t, s, x.ShortID, map[string]string{"deadline": "2027-01-01"})
	update(t, s, x.ShortID, map[string]string{"title": "renamed"})
	if _, _, err := s.Undo(bx, userMeta()); err != nil {
		t.Errorf("undo with unrelated later change: %v", err)
	}
}

func TestClosingContainerWithOpenItemsNeedsForce(t *testing.T) {
	s := openTest(t)
	area := mustCreate(t, s, Create{Kind: KindArea, Title: "Home"})
	proj := mustCreate(t, s, Create{Kind: KindProject, Title: "Kitchen", Set: map[string]string{"parent_id": area.ShortID}})
	act := mustCreate(t, s, Create{Kind: KindAction, Title: "Call", Bucket: "active", Set: map[string]string{"parent_id": proj.ShortID}})

	for _, ref := range []string{area.ShortID, proj.ShortID} {
		state := StateArchived
		if ref == proj.ShortID {
			state = StateDone
		}
		if _, _, err := s.Update([]string{ref}, Patch{Set: map[string]string{"state": state}}, userMeta()); !errors.Is(err, ErrInvalid) {
			t.Errorf("closing [%s]: err = %v, want ErrInvalid", ref, err)
		}
	}
	update(t, s, act.ShortID, map[string]string{"state": "done"})
	update(t, s, proj.ShortID, map[string]string{"state": "done"})
	update(t, s, area.ShortID, map[string]string{"state": "archived"})
}
