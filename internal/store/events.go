package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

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

// UpdateSet decodes the fields an item.update event set and their previous
// values. Other events return nil maps.
func (e Event) UpdateSet() (set, prev map[string]string, tagsAdd, tagsRemove []string) {
	if e.Type != "item.update" {
		return nil, nil, nil, nil
	}
	var p updatePayload
	json.Unmarshal(e.Payload, &p)
	return p.Set, p.Prev, p.TagsAdd, p.TagsRemove
}

// CreateSource decodes the capture source of an item.create event.
func (e Event) CreateSource() (Source, bool) {
	if e.Type != "item.create" {
		return Source{}, false
	}
	var p createPayload
	if json.Unmarshal(e.Payload, &p) != nil || p.Source == nil {
		return Source{}, false
	}
	return *p.Source, true
}

// LinkTarget decodes the relation and target of a link event.
func (e Event) LinkTarget() (relation, to string) {
	var p linkPayload
	json.Unmarshal(e.Payload, &p)
	return p.Relation, p.To
}

// Events returns an item's history, oldest first.
func (s *Store) Events(itemID string) ([]Event, error) {
	return s.events(`WHERE item_id = ? ORDER BY seq`, itemID)
}

// RecentEvents returns the newest events across all items, newest first.
// With actor set, only that actor's.
func (s *Store) RecentEvents(actor string, limit int) ([]Event, error) {
	if actor != "" {
		return s.events(`WHERE actor = ? ORDER BY seq DESC LIMIT ?`, actor, limit)
	}
	return s.events(`ORDER BY seq DESC LIMIT ?`, limit)
}

func (s *Store) events(where string, args ...any) ([]Event, error) {
	rows, err := s.db.Query(`SELECT seq, id, ts, type, item_id, actor, reason, COALESCE(batch_id, ''), payload
		FROM events `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var ts, payload string
		if err := rows.Scan(&e.Seq, &e.ID, &ts, &e.Type, &e.ItemID, &e.Actor, &e.Reason, &e.Batch, &payload); err != nil {
			return nil, err
		}
		if e.TS, err = time.Parse(time.RFC3339, ts); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Activity summarizes each item's history for the review.
type Activity struct {
	LastEvent time.Time
	// Defers counts updates that moved start_date later.
	Defers int
}

// Activity returns per-item activity, keyed by item ID.
func (s *Store) Activity() (map[string]Activity, error) {
	out := map[string]Activity{}
	rows, err := s.db.Query(`SELECT item_id, MAX(ts),
		SUM(CASE WHEN type = 'item.update'
			AND json_extract(payload, '$.prev.start_date') != ''
			AND json_extract(payload, '$.set.start_date') > json_extract(payload, '$.prev.start_date')
			THEN 1 ELSE 0 END)
		FROM events GROUP BY item_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, ts string
		var defers sql.NullInt64
		if err := rows.Scan(&id, &ts, &defers); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			return nil, err
		}
		out[id] = Activity{LastEvent: t, Defers: int(defers.Int64)}
	}
	return out, rows.Err()
}
