package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Kinds of item. Containers hold leaves; see CONTEXT.md.
const (
	KindArea     = "area"
	KindProject  = "project"
	KindResource = "resource"
	KindAction   = "action"
	KindNote     = "note"
	KindDecision = "decision"
)

// Actors who write events.
const (
	ActorUser   = "user"
	ActorClaude = "claude"
	ActorSystem = "system"
)

var kinds = map[string]bool{
	KindArea: true, KindProject: true, KindResource: true,
	KindAction: true, KindNote: true, KindDecision: true,
}

// leafKinds can be captured. Containers come from clarifying.
var leafKinds = map[string]bool{KindAction: true, KindNote: true, KindDecision: true}

var actors = map[string]bool{ActorUser: true, ActorClaude: true, ActorSystem: true}

// Item is one row of items, with its tags.
type Item struct {
	ID        string    `json:"id"`
	ShortID   string    `json:"short_id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	ParentID  string    `json:"parent_id,omitempty"`
	Bucket    string    `json:"bucket"`
	State     string    `json:"state"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Source records where a capture came from.
type Source struct {
	Via    string `json:"via,omitempty"` // cli, claude, drop, alfred
	Cwd    string `json:"cwd,omitempty"`
	Repo   string `json:"repo,omitempty"`
	Branch string `json:"branch,omitempty"`
	URL    string `json:"url,omitempty"`
	Note   string `json:"note,omitempty"` // free text, such as what the user was doing
}

// Meta is who made a change, when, and why.
type Meta struct {
	Actor  string
	Reason string
	Batch  string
	Now    time.Time
}

func (m Meta) validate() error {
	if !actors[m.Actor] {
		return invalid(fmt.Sprintf("unknown actor %q (want user, claude or system)", m.Actor))
	}
	if m.Now.IsZero() {
		return errors.New("meta: Now is required")
	}
	return nil
}

// Capture is the input for a new inbox item.
type Capture struct {
	Kind   string
	Title  string
	Body   string
	Tags   []string
	Source Source
}

// createPayload is the item.create event body.
type createPayload struct {
	ShortID string   `json:"short_id"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Body    string   `json:"body,omitempty"`
	Bucket  string   `json:"bucket"`
	State   string   `json:"state"`
	Tags    []string `json:"tags,omitempty"`
	Source  Source   `json:"source"`
}

// CaptureItem adds an item to the inbox and records an item.create event.
func (s *Store) CaptureItem(c Capture, m Meta) (Item, error) {
	if err := m.validate(); err != nil {
		return Item{}, err
	}
	if c.Kind == "" {
		c.Kind = KindAction
	}
	if !kinds[c.Kind] {
		return Item{}, invalid(fmt.Sprintf("unknown kind %q", c.Kind))
	}
	if !leafKinds[c.Kind] {
		return Item{}, invalid(fmt.Sprintf("cannot capture a %s: capture an action, note or decision; clarify makes containers", c.Kind))
	}
	c.Title = strings.TrimSpace(c.Title)
	if c.Title == "" {
		return Item{}, invalid("title is empty")
	}
	tags, err := normalizeTags(c.Tags)
	if err != nil {
		return Item{}, err
	}

	it := Item{
		ID:        newULID(m.Now),
		Kind:      c.Kind,
		Title:     c.Title,
		Body:      c.Body,
		Bucket:    "inbox",
		State:     "open",
		Tags:      tags,
		CreatedAt: m.Now.UTC().Truncate(time.Second),
		UpdatedAt: m.Now.UTC().Truncate(time.Second),
	}
	err = s.inTx(func(tx *sql.Tx) error {
		short, err := uniqueShortID(tx)
		if err != nil {
			return err
		}
		it.ShortID = short
		ts := formatTime(m.Now)
		if _, err := tx.Exec(`INSERT INTO items (id, short_id, kind, title, body, bucket, state, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			it.ID, it.ShortID, it.Kind, it.Title, it.Body, it.Bucket, it.State, ts, ts); err != nil {
			return fmt.Errorf("insert item: %w", err)
		}
		for _, t := range tags {
			if _, err := tx.Exec(`INSERT INTO item_tags (item_id, tag) VALUES (?, ?)`, it.ID, t); err != nil {
				return fmt.Errorf("insert tag: %w", err)
			}
		}
		return appendEvent(tx, m, "item.create", it.ID, createPayload{
			ShortID: it.ShortID, Kind: it.Kind, Title: it.Title, Body: it.Body,
			Bucket: it.Bucket, State: it.State, Tags: tags, Source: c.Source,
		})
	})
	if err != nil {
		return Item{}, err
	}
	return it, nil
}

// uniqueShortID draws short IDs until one is free, growing the length if
// the space gets crowded. At 4 characters there are about a million.
func uniqueShortID(tx *sql.Tx) (string, error) {
	for n := 4; n <= 8; n++ {
		for try := 0; try < 8; try++ {
			id := newShortID(n)
			var exists int
			err := tx.QueryRow(`SELECT 1 FROM items WHERE short_id = ?`, id).Scan(&exists)
			if errors.Is(err, sql.ErrNoRows) {
				return id, nil
			}
			if err != nil {
				return "", err
			}
		}
	}
	return "", errors.New("could not find a free short id")
}

func normalizeTags(tags []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		if strings.ContainsAny(t, " \t\n,") {
			return nil, invalid(fmt.Sprintf("tag %q has spaces or commas", t))
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out, nil
}

// Event is one row of the history.
type Event struct {
	Seq     int64           `json:"seq"`
	ID      string          `json:"id"`
	TS      time.Time       `json:"ts"`
	Type    string          `json:"type"`
	ItemID  string          `json:"item_id"`
	Actor   string          `json:"actor"`
	Reason  string          `json:"reason,omitempty"`
	Batch   string          `json:"batch,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

func appendEvent(tx *sql.Tx, m Meta, typ, itemID string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO events (id, ts, type, item_id, actor, reason, batch_id, payload)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		newULID(m.Now), formatTime(m.Now), typ, itemID, m.Actor, m.Reason, nullString(m.Batch), string(body))
	if err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	return nil
}

// Events returns an item's history, oldest first.
func (s *Store) Events(itemID string) ([]Event, error) {
	rows, err := s.db.Query(`SELECT seq, id, ts, type, item_id, actor, reason, batch_id, payload
		FROM events WHERE item_id = ? ORDER BY seq`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var ts string
		var batch sql.NullString
		var payload string
		if err := rows.Scan(&e.Seq, &e.ID, &ts, &e.Type, &e.ItemID, &e.Actor, &e.Reason, &batch, &payload); err != nil {
			return nil, err
		}
		if e.TS, err = time.Parse(time.RFC3339, ts); err != nil {
			return nil, err
		}
		e.Batch = batch.String
		e.Payload = json.RawMessage(payload)
		out = append(out, e)
	}
	return out, rows.Err()
}

const itemColumns = `id, short_id, kind, title, body, COALESCE(parent_id, ''), bucket, state, created_at, updated_at`

// Get finds an item by short ID or full ID, ignoring case.
func (s *Store) Get(ref string) (Item, error) {
	ref = strings.ToLower(strings.TrimSpace(ref))
	row := s.db.QueryRow(`SELECT `+itemColumns+` FROM items WHERE short_id = ? OR lower(id) = ?`, ref, ref)
	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, fmt.Errorf("item %q: %w", ref, ErrNotFound)
	}
	if err != nil {
		return Item{}, err
	}
	return it, s.loadTags(&it)
}

// Inbox lists open inbox items, oldest first.
func (s *Store) Inbox() ([]Item, error) {
	rows, err := s.db.Query(`SELECT ` + itemColumns + ` FROM items
		WHERE bucket = 'inbox' AND state = 'open' ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.loadTags(&out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

type scanner interface{ Scan(...any) error }

func scanItem(r scanner) (Item, error) {
	var it Item
	var created, updated string
	if err := r.Scan(&it.ID, &it.ShortID, &it.Kind, &it.Title, &it.Body, &it.ParentID,
		&it.Bucket, &it.State, &created, &updated); err != nil {
		return Item{}, err
	}
	var err error
	if it.CreatedAt, err = time.Parse(time.RFC3339, created); err != nil {
		return Item{}, err
	}
	if it.UpdatedAt, err = time.Parse(time.RFC3339, updated); err != nil {
		return Item{}, err
	}
	return it, nil
}

func (s *Store) loadTags(it *Item) error {
	rows, err := s.db.Query(`SELECT tag FROM item_tags WHERE item_id = ? ORDER BY tag`, it.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return err
		}
		it.Tags = append(it.Tags, t)
	}
	return rows.Err()
}

func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Times are stored as RFC 3339 in UTC so they sort as text.
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
