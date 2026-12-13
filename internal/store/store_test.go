package store

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "docket.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func userMeta() Meta { return Meta{Actor: ActorUser, Now: t0} }

func TestCaptureWritesItemAndEvent(t *testing.T) {
	s := openTest(t)
	it, err := s.CaptureItem(Capture{
		Title:  "  Call plumber  ",
		Tags:   []string{"@Calls", "@calls", " "},
		Source: Source{Via: "cli", Cwd: "/src/x", Repo: "/src/x", Branch: "main"},
	}, Meta{Actor: ActorClaude, Reason: "from session", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if it.Title != "Call plumber" || it.Kind != KindAction || it.Bucket != "inbox" || it.State != "open" {
		t.Errorf("item = %+v", it)
	}
	if len(it.ShortID) != 4 || len(it.ID) != 26 {
		t.Errorf("ids = %q, %q", it.ShortID, it.ID)
	}

	got, err := s.Get(strings.ToUpper(it.ShortID))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != it.ID || strings.Join(got.Tags, ",") != "@calls" {
		t.Errorf("Get = %+v", got)
	}

	evs, err := s.Events(it.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 {
		t.Fatalf("events = %d, want 1", len(evs))
	}
	e := evs[0]
	if e.Type != "item.create" || e.Actor != ActorClaude || e.Reason != "from session" || !e.TS.Equal(t0) {
		t.Errorf("event = %+v", e)
	}
	var p createPayload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		t.Fatal(err)
	}
	if p.Item.Title != "Call plumber" || p.Source == nil || p.Source.Branch != "main" || p.Item.ShortID != it.ShortID {
		t.Errorf("payload = %+v", p)
	}
}

func TestEventsAreAppendOnly(t *testing.T) {
	s := openTest(t)
	if _, err := s.CaptureItem(Capture{Title: "x"}, userMeta()); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE events SET reason = 'edited'`, `DELETE FROM events`} {
		if _, err := s.db.Exec(q); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want append-only", q, err)
		}
	}
}

func TestCaptureRejectsBadInput(t *testing.T) {
	s := openTest(t)
	tests := []struct {
		name string
		c    Capture
		m    Meta
	}{
		{"empty title", Capture{Title: "  "}, userMeta()},
		{"bad kind", Capture{Title: "x", Kind: "fact"}, userMeta()},
		{"container kind", Capture{Title: "x", Kind: KindProject}, userMeta()},
		{"tag with space", Capture{Title: "x", Tags: []string{"two words"}}, userMeta()},
		{"bad actor", Capture{Title: "x"}, Meta{Actor: "bot", Now: t0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.CaptureItem(tt.c, tt.m); !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
	var n int
	s.db.QueryRow(`SELECT count(*) FROM events`).Scan(&n)
	if n != 0 {
		t.Errorf("events after rejected captures = %d, want 0", n)
	}
}

func TestInboxOrderAndSearchIndex(t *testing.T) {
	s := openTest(t)
	a, _ := s.CaptureItem(Capture{Title: "first kitchen thing"}, Meta{Actor: ActorUser, Now: t0})
	b, _ := s.CaptureItem(Capture{Title: "second", Body: "kitchen leak"}, Meta{Actor: ActorUser, Now: t0.Add(time.Minute)})
	items, err := s.Inbox()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != a.ID || items[1].ID != b.ID {
		t.Errorf("inbox = %+v", items)
	}
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM items_fts WHERE items_fts MATCH 'kitchen'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("fts matches = %d, want 2", n)
	}
}

func TestGetNotFound(t *testing.T) {
	s := openTest(t)
	if _, err := s.Get("zzzz"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestULIDSortsByTime(t *testing.T) {
	a, b := newULID(t0), newULID(t0.Add(time.Millisecond))
	if len(a) != 26 || !(a < b) {
		t.Errorf("ulids %q, %q", a, b)
	}
	for _, c := range a + newShortID(8) {
		if !strings.ContainsRune(alphabet, c) {
			t.Errorf("char %q not in alphabet", c)
		}
	}
}
