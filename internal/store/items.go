package store

import (
	"database/sql"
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

// Buckets and states.
const (
	BucketInbox   = "inbox"
	BucketActive  = "active"
	BucketSomeday = "someday"

	StateOpen     = "open"
	StateDone     = "done"
	StateCanceled = "canceled"
	StateArchived = "archived"
)

var kinds = map[string]bool{
	KindArea: true, KindProject: true, KindResource: true,
	KindAction: true, KindNote: true, KindDecision: true,
}

// IsContainer reports whether kind holds other items.
func IsContainer(kind string) bool {
	return kind == KindArea || kind == KindProject || kind == KindResource
}

var actors = map[string]bool{ActorUser: true, ActorClaude: true, ActorSystem: true}

// Item is one row of items, with its tags. Empty strings mean unset.
// Dates are YYYY-MM-DD; CompletedAt is RFC 3339.
type Item struct {
	ID           string    `json:"id"`
	ShortID      string    `json:"short_id"`
	Kind         string    `json:"kind"`
	Title        string    `json:"title"`
	Body         string    `json:"body,omitempty"`
	ParentID     string    `json:"parent_id,omitempty"`
	Bucket       string    `json:"bucket"`
	State        string    `json:"state"`
	StartDate    string    `json:"start_date,omitempty"`
	Deadline     string    `json:"deadline,omitempty"`
	WaitingOn    string    `json:"waiting_on,omitempty"`
	WaitingSince string    `json:"waiting_since,omitempty"`
	Heading      string    `json:"heading,omitempty"`
	RepeatRule   string    `json:"repeat_rule,omitempty"`
	CompletedAt  string    `json:"completed_at,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Fields a patch may set, by column name.
var settable = []string{
	"title", "body", "parent_id", "bucket", "state", "start_date", "deadline",
	"waiting_on", "waiting_since", "heading", "repeat_rule", "completed_at",
}

func (it *Item) field(name string) *string {
	switch name {
	case "title":
		return &it.Title
	case "body":
		return &it.Body
	case "parent_id":
		return &it.ParentID
	case "bucket":
		return &it.Bucket
	case "state":
		return &it.State
	case "start_date":
		return &it.StartDate
	case "deadline":
		return &it.Deadline
	case "waiting_on":
		return &it.WaitingOn
	case "waiting_since":
		return &it.WaitingSince
	case "heading":
		return &it.Heading
	case "repeat_rule":
		return &it.RepeatRule
	case "completed_at":
		return &it.CompletedAt
	}
	return nil
}

// Source records where a capture came from.
type Source struct {
	Via    string `json:"via,omitempty"` // cli, claude, drop, alfred
	Cwd    string `json:"cwd,omitempty"`
	Repo   string `json:"repo,omitempty"`
	Branch string `json:"branch,omitempty"`
	URL    string `json:"url,omitempty"`
	File   string `json:"file,omitempty"` // drop file name
	Note   string `json:"note,omitempty"` // what the user was doing
}

// IsZero reports whether no field is set.
func (s Source) IsZero() bool { return s == Source{} }

// Meta is who made a change, when, and why. Batch groups the events of one
// command or one applied proposal; the store assigns one when empty.
type Meta struct {
	Actor  string
	Reason string
	Batch  string
	Now    time.Time
	// Force allows changes the store otherwise refuses as likely
	// mistakes: closing a container with open items, or an undo that
	// would overwrite later changes.
	Force bool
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

func (m Meta) today() string { return m.Now.Local().Format(DateLayout) }

// DateLayout is how dates are stored.
const DateLayout = "2006-01-02"

const itemColumns = `id, short_id, kind, title, body, COALESCE(parent_id, ''), bucket, state,
	COALESCE(start_date, ''), COALESCE(deadline, ''), COALESCE(waiting_on, ''), COALESCE(waiting_since, ''),
	COALESCE(heading, ''), COALESCE(repeat_rule, ''), COALESCE(completed_at, ''), created_at, updated_at`

type scanner interface{ Scan(...any) error }

func scanItem(r scanner) (Item, error) {
	var it Item
	var created, updated string
	if err := r.Scan(&it.ID, &it.ShortID, &it.Kind, &it.Title, &it.Body, &it.ParentID,
		&it.Bucket, &it.State, &it.StartDate, &it.Deadline, &it.WaitingOn, &it.WaitingSince,
		&it.Heading, &it.RepeatRule, &it.CompletedAt, &created, &updated); err != nil {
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

type querier interface {
	QueryRow(string, ...any) *sql.Row
	Query(string, ...any) (*sql.Rows, error)
}

// getItem finds an item by short ID or full ID, ignoring case.
func getItem(q querier, ref string) (Item, error) {
	ref = strings.ToLower(strings.TrimSpace(strings.Trim(ref, "[]")))
	row := q.QueryRow(`SELECT `+itemColumns+` FROM items WHERE short_id = ? OR lower(id) = ?`, ref, ref)
	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, fmt.Errorf("no item %q: %w", ref, ErrNotFound)
	}
	if err != nil {
		return Item{}, err
	}
	it.Tags, err = loadTags(q, it.ID)
	return it, err
}

// Get finds an item by short ID or full ID, ignoring case and brackets.
func (s *Store) Get(ref string) (Item, error) {
	return getItem(s.db, ref)
}

func loadTags(q querier, id string) ([]string, error) {
	rows, err := q.Query(`SELECT tag FROM item_tags WHERE item_id = ? ORDER BY tag`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// All returns every item with its tags, in creation order. Views and the
// review work over this in memory: a personal system holds thousands of
// items, not millions.
func (s *Store) All() ([]Item, error) {
	rows, err := s.db.Query(`SELECT ` + itemColumns + ` FROM items ORDER BY created_at, rowid`)
	if err != nil {
		return nil, err
	}
	var out []Item
	idx := map[string]int{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		idx[it.ID] = len(out)
		out = append(out, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	trows, err := s.db.Query(`SELECT item_id, tag FROM item_tags ORDER BY tag`)
	if err != nil {
		return nil, err
	}
	defer trows.Close()
	for trows.Next() {
		var id, tag string
		if err := trows.Scan(&id, &tag); err != nil {
			return nil, err
		}
		if i, ok := idx[id]; ok {
			out[i].Tags = append(out[i].Tags, tag)
		}
	}
	return out, trows.Err()
}

// Inbox lists open inbox items, oldest first.
func (s *Store) Inbox() ([]Item, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	var out []Item
	for _, it := range all {
		if it.Bucket == BucketInbox && it.State == StateOpen {
			out = append(out, it)
		}
	}
	return out, nil
}

// Link is a typed edge between two items.
type Link struct {
	FromID   string `json:"from_id"`
	Relation string `json:"relation"`
	ToID     string `json:"to_id"`
}

var relations = map[string]bool{"supersedes": true, "blocked_by": true, "relates_to": true}

// Links returns every link.
func (s *Store) Links() ([]Link, error) {
	rows, err := s.db.Query(`SELECT from_id, relation, to_id FROM links ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Link
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.FromID, &l.Relation, &l.ToID); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Search finds items whose title or body match every word of q, best
// first. With any set, it matches items with any of the words instead.
func (s *Store) Search(q string, any bool, limit int) ([]Item, error) {
	terms := ftsTerms(q)
	if len(terms) == 0 {
		return nil, nil
	}
	sep := " "
	if any {
		sep = " OR "
	}
	rows, err := s.db.Query(`SELECT `+prefixed("i.", itemColumns)+` FROM items_fts f JOIN items i ON i.rowid = f.rowid
		WHERE items_fts MATCH ? ORDER BY rank LIMIT ?`, strings.Join(terms, sep), limit)
	if err != nil {
		return nil, err
	}
	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Tags, err = loadTags(s.db, out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ftsTerms quotes each word so FTS5 never reads user text as syntax. A
// trailing * on a word keeps its prefix match.
func ftsTerms(q string) []string {
	var out []string
	for _, w := range strings.Fields(q) {
		star := strings.HasSuffix(w, "*")
		w = strings.Trim(w, `*"'.,;:!?()[]{}`)
		if w == "" {
			continue
		}
		t := `"` + strings.ReplaceAll(w, `"`, `""`) + `"`
		if star {
			t += "*"
		}
		out = append(out, t)
	}
	return out
}

// prefixed qualifies each column of a comma-separated list, including
// those wrapped in COALESCE(col, ”).
func prefixed(p, cols string) string {
	parts := strings.Split(cols, ",")
	for i, c := range parts {
		c = strings.TrimSpace(c)
		switch {
		case strings.HasPrefix(c, "COALESCE("):
			parts[i] = "COALESCE(" + p + strings.TrimPrefix(c, "COALESCE(")
		case c == "''" || c == "'')":
			parts[i] = c
		default:
			parts[i] = p + c
		}
	}
	return strings.Join(parts, ", ")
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
