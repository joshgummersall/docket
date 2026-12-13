package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Every write goes through a writer: one transaction, one batch, and an
// event for every change.
type writer struct {
	tx   *sql.Tx
	meta Meta
	// refs maps "$name" to the IDs of items created earlier in an apply.
	refs map[string]string
	// created lists items made in this batch, for output.
	created []Item
	// noRepeat stops completions from creating the next repeat; undo sets it.
	noRepeat bool
}

func (s *Store) write(m Meta, fn func(*writer) error) (string, error) {
	if err := m.validate(); err != nil {
		return "", err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	if m.Batch == "" {
		if m.Batch, err = newBatchID(tx); err != nil {
			tx.Rollback()
			return "", err
		}
	}
	w := &writer{tx: tx, meta: m, refs: map[string]string{}}
	if err := fn(w); err != nil {
		tx.Rollback()
		return "", err
	}
	return m.Batch, tx.Commit()
}

func newBatchID(tx *sql.Tx) (string, error) {
	for try := 0; try < 16; try++ {
		id := newShortID(6)
		var one int
		err := tx.QueryRow(`SELECT 1 FROM events WHERE batch_id = ? LIMIT 1`, id).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return id, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("could not find a free batch id")
}

// resolve turns a short ID, full ID or "$ref" into a full ID.
func (w *writer) resolve(ref string) (Item, error) {
	if strings.HasPrefix(ref, "$") {
		id, ok := w.refs[ref]
		if !ok {
			return Item{}, invalid(fmt.Sprintf("unknown reference %s (refs must be created earlier in the batch)", ref))
		}
		ref = id
	}
	return getItem(w.tx, ref)
}

// Create is the input for a new item. Set holds any other field, by column
// name, as in Patch.
type Create struct {
	Kind   string            `json:"kind"`
	Title  string            `json:"title"`
	Body   string            `json:"body,omitempty"`
	Bucket string            `json:"bucket,omitempty"`
	Set    map[string]string `json:"set,omitempty"`
	Tags   []string          `json:"tags,omitempty"`
	Source Source            `json:"source,omitempty"`

	repeatOf string
}

type createPayload struct {
	Item   Item    `json:"item"`
	Source *Source `json:"source,omitempty"`
	// RepeatOf is the ID of the completed item this one repeats.
	RepeatOf string `json:"repeat_of,omitempty"`
}

func (w *writer) create(c Create) (Item, error) {
	if c.Kind == "" {
		c.Kind = KindAction
	}
	if !kinds[c.Kind] {
		return Item{}, invalid(fmt.Sprintf("unknown kind %q", c.Kind))
	}
	// A created item is already clarified, like docket new; only capture
	// (or an explicit bucket) puts one in the inbox.
	if c.Bucket == "" {
		c.Bucket = BucketActive
	}
	now := w.meta.Now.UTC().Truncate(time.Second)
	it := Item{ID: newULID(w.meta.Now), Kind: c.Kind, State: StateOpen, CreatedAt: now, UpdatedAt: now}
	set := map[string]string{"title": c.Title, "body": c.Body, "bucket": c.Bucket}
	for k, v := range c.Set {
		if _, dup := set[k]; dup && k != "body" {
			return Item{}, invalid(fmt.Sprintf("set %s via its own field", k))
		}
		set[k] = v
	}
	if _, err := w.applySet(&it, set); err != nil {
		return Item{}, err
	}
	tags, err := normalizeTags(c.Tags)
	if err != nil {
		return Item{}, err
	}
	it.Tags = tags
	if it.ShortID, err = uniqueShortID(w.tx); err != nil {
		return Item{}, err
	}
	if _, err := w.tx.Exec(`INSERT INTO items (id, short_id, kind, title, body, bucket, state, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		it.ID, it.ShortID, it.Kind, it.Title, it.Body, it.Bucket, it.State, formatTime(now), formatTime(now)); err != nil {
		return Item{}, fmt.Errorf("insert item: %w", err)
	}
	if err := w.saveRow(it); err != nil {
		return Item{}, err
	}
	for _, t := range tags {
		if _, err := w.tx.Exec(`INSERT INTO item_tags (item_id, tag) VALUES (?, ?)`, it.ID, t); err != nil {
			return Item{}, fmt.Errorf("insert tag: %w", err)
		}
	}
	p := createPayload{Item: it, RepeatOf: c.repeatOf}
	if !c.Source.IsZero() {
		src := c.Source
		p.Source = &src
	}
	if err := w.event("item.create", it.ID, p); err != nil {
		return Item{}, err
	}
	w.created = append(w.created, it)
	return it, nil
}

// Patch changes fields of an item. Set maps column names to new values;
// an empty value clears the field.
type Patch struct {
	Set        map[string]string `json:"set,omitempty"`
	TagsAdd    []string          `json:"tags_add,omitempty"`
	TagsRemove []string          `json:"tags_remove,omitempty"`
}

type updatePayload struct {
	Set        map[string]string `json:"set,omitempty"`
	Prev       map[string]string `json:"prev,omitempty"`
	TagsAdd    []string          `json:"tags_add,omitempty"`
	TagsRemove []string          `json:"tags_remove,omitempty"`
}

// update applies p to the item. A patch that changes nothing writes no
// event. Completing an item with a repeat rule creates the next instance.
func (w *writer) update(ref string, p Patch) (Item, bool, error) {
	it, err := w.resolve(ref)
	if err != nil {
		return Item{}, false, err
	}
	before := it
	changed, err := w.applySet(&it, p.Set)
	if err != nil {
		return Item{}, false, err
	}
	add, err := normalizeTags(p.TagsAdd)
	if err != nil {
		return Item{}, false, err
	}
	remove, err := normalizeTags(p.TagsRemove)
	if err != nil {
		return Item{}, false, err
	}
	has := map[string]bool{}
	for _, t := range it.Tags {
		has[t] = true
	}
	var added, removed []string
	for _, t := range add {
		if !has[t] {
			has[t] = true
			added = append(added, t)
		}
	}
	for _, t := range remove {
		if has[t] {
			delete(has, t)
			removed = append(removed, t)
		}
	}
	if len(changed) == 0 && len(added) == 0 && len(removed) == 0 {
		return it, false, nil
	}
	if IsContainer(it.Kind) && before.State == StateOpen && it.State != StateOpen && !w.meta.Force {
		if n, err := w.openDescendants(it.ID); err != nil {
			return Item{}, false, err
		} else if n > 0 {
			return Item{}, false, invalid(fmt.Sprintf("[%s] %s still holds %d open item(s); close or move them first "+
				"(docket show %s), or pass --force to hide them with it", it.ShortID, it.Title, n, it.ShortID))
		}
	}
	it.Tags = it.Tags[:0:0]
	for t := range has {
		it.Tags = append(it.Tags, t)
	}
	sort.Strings(it.Tags)
	it.UpdatedAt = w.meta.Now.UTC().Truncate(time.Second)

	if err := w.saveRow(it); err != nil {
		return Item{}, false, err
	}
	for _, t := range added {
		if _, err := w.tx.Exec(`INSERT INTO item_tags (item_id, tag) VALUES (?, ?)`, it.ID, t); err != nil {
			return Item{}, false, err
		}
	}
	for _, t := range removed {
		if _, err := w.tx.Exec(`DELETE FROM item_tags WHERE item_id = ? AND tag = ?`, it.ID, t); err != nil {
			return Item{}, false, err
		}
	}
	pl := updatePayload{TagsAdd: added, TagsRemove: removed}
	if len(changed) > 0 {
		pl.Set, pl.Prev = map[string]string{}, map[string]string{}
		for _, f := range changed {
			pl.Set[f] = *it.field(f)
			pl.Prev[f] = *before.field(f)
		}
	}
	if err := w.event("item.update", it.ID, pl); err != nil {
		return Item{}, false, err
	}
	if !w.noRepeat && before.State == StateOpen && it.State == StateDone && it.RepeatRule != "" {
		if err := w.repeat(it); err != nil {
			return Item{}, false, err
		}
	}
	return it, true, nil
}

// applySet validates and applies field values to it, keeping derived
// fields in step, and returns the names of fields that changed.
func (w *writer) applySet(it *Item, set map[string]string) ([]string, error) {
	before := *it
	for k, v := range set {
		f := it.field(k)
		if f == nil {
			return nil, invalid(fmt.Sprintf("unknown field %q (settable: %s)", k, strings.Join(settable, ", ")))
		}
		v = strings.TrimSpace(v)
		if k == "body" {
			v = strings.TrimRight(set[k], " \t\n") // keep leading indentation in bodies
		}
		if k == "parent_id" && v != "" {
			p, err := w.resolve(v)
			if err != nil {
				return nil, err
			}
			v = p.ID
		}
		*f = v
	}
	// Derived fields, unless the patch sets them itself (undo does).
	if _, ok := set["waiting_since"]; !ok && it.WaitingOn != before.WaitingOn {
		switch {
		case it.WaitingOn == "":
			it.WaitingSince = ""
		case before.WaitingOn == "":
			it.WaitingSince = w.meta.today()
		}
	}
	if _, ok := set["completed_at"]; !ok && it.State != before.State {
		if it.State == StateDone || it.State == StateCanceled {
			it.CompletedAt = formatTime(w.meta.Now)
		} else {
			it.CompletedAt = ""
		}
	}
	if err := w.validate(*it); err != nil {
		return nil, err
	}
	var changed []string
	for _, k := range settable {
		if *it.field(k) != *before.field(k) {
			changed = append(changed, k)
		}
	}
	return changed, nil
}

var buckets = map[string]bool{BucketInbox: true, BucketActive: true, BucketSomeday: true}
var states = map[string]bool{StateOpen: true, StateDone: true, StateCanceled: true, StateArchived: true}

func (w *writer) validate(it Item) error {
	if it.Title == "" {
		return invalid("title is empty")
	}
	if !buckets[it.Bucket] {
		return invalid(fmt.Sprintf("unknown bucket %q (want inbox, active or someday)", it.Bucket))
	}
	if !states[it.State] {
		return invalid(fmt.Sprintf("unknown state %q (want open, done, canceled or archived)", it.State))
	}
	if it.State == StateArchived && !IsContainer(it.Kind) {
		return invalid("only areas, projects and resources can be archived; mark it done or canceled")
	}
	if (it.Kind == KindArea || it.Kind == KindResource) && (it.State == StateDone || it.State == StateCanceled) {
		return invalid(fmt.Sprintf("a %s has no end; archive it instead", it.Kind))
	}
	for name, d := range map[string]string{"start_date": it.StartDate, "deadline": it.Deadline, "waiting_since": it.WaitingSince} {
		if d == "" {
			continue
		}
		if _, err := time.Parse(DateLayout, d); err != nil {
			return invalid(fmt.Sprintf("%s %q is not a YYYY-MM-DD date", name, d))
		}
	}
	if it.WaitingOn != "" && it.Kind != KindAction {
		return invalid("only actions can be waiting on someone")
	}
	if it.RepeatRule != "" {
		if it.Kind != KindAction {
			return invalid("only actions can repeat")
		}
		if _, err := ParseRepeat(it.RepeatRule); err != nil {
			return err
		}
	}
	if it.ParentID == "" {
		return nil
	}
	if it.ParentID == it.ID {
		return invalid("an item cannot be its own parent")
	}
	parent, err := getItem(w.tx, it.ParentID)
	if err != nil {
		return err
	}
	switch it.Kind {
	case KindArea:
		return invalid("areas are top level and have no parent")
	case KindProject, KindResource:
		if parent.Kind != KindArea {
			return invalid(fmt.Sprintf("a %s's parent must be an area, not a %s", it.Kind, parent.Kind))
		}
	default:
		if !IsContainer(parent.Kind) {
			return invalid(fmt.Sprintf("parent [%s] is a %s; parents must be an area, project or resource", parent.ShortID, parent.Kind))
		}
	}
	return nil
}

// openDescendants counts open items anywhere under a container.
func (w *writer) openDescendants(id string) (int, error) {
	var n int
	err := w.tx.QueryRow(`WITH RECURSIVE sub(id) AS (
			SELECT id FROM items WHERE parent_id = ?
			UNION SELECT i.id FROM items i JOIN sub ON i.parent_id = sub.id)
		SELECT count(*) FROM items WHERE id IN sub AND state = 'open'`, id).Scan(&n)
	return n, err
}

func (w *writer) saveRow(it Item) error {
	_, err := w.tx.Exec(`UPDATE items SET title = ?, body = ?, parent_id = ?, bucket = ?, state = ?,
		start_date = ?, deadline = ?, waiting_on = ?, waiting_since = ?, heading = ?, repeat_rule = ?,
		completed_at = ?, updated_at = ? WHERE id = ?`,
		it.Title, it.Body, nullString(it.ParentID), it.Bucket, it.State,
		nullString(it.StartDate), nullString(it.Deadline), nullString(it.WaitingOn), nullString(it.WaitingSince),
		nullString(it.Heading), nullString(it.RepeatRule), nullString(it.CompletedAt), formatTime(it.UpdatedAt), it.ID)
	if err != nil {
		return fmt.Errorf("save item: %w", err)
	}
	return nil
}

type linkPayload struct {
	Relation string `json:"relation"`
	To       string `json:"to"`
}

func (w *writer) link(fromRef, relation, toRef string, add bool) (bool, error) {
	if !relations[relation] {
		return false, invalid(fmt.Sprintf("unknown relation %q (want supersedes, blocked_by or relates_to)", relation))
	}
	from, err := w.resolve(fromRef)
	if err != nil {
		return false, err
	}
	to, err := w.resolve(toRef)
	if err != nil {
		return false, err
	}
	if from.ID == to.ID {
		return false, invalid("an item cannot link to itself")
	}
	if relation == "supersedes" && from.Kind != to.Kind {
		return false, invalid(fmt.Sprintf("a %s cannot supersede a %s", from.Kind, to.Kind))
	}
	var res sql.Result
	if add {
		res, err = w.tx.Exec(`INSERT OR IGNORE INTO links (from_id, relation, to_id, created_at) VALUES (?, ?, ?, ?)`,
			from.ID, relation, to.ID, formatTime(w.meta.Now))
	} else {
		res, err = w.tx.Exec(`DELETE FROM links WHERE from_id = ? AND relation = ? AND to_id = ?`, from.ID, relation, to.ID)
	}
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	typ := "link.add"
	if !add {
		typ = "link.remove"
	}
	return true, w.event(typ, from.ID, linkPayload{Relation: relation, To: to.ID})
}

func (w *writer) event(typ, itemID string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = w.tx.Exec(`INSERT INTO events (id, ts, type, item_id, actor, reason, batch_id, payload)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		newULID(w.meta.Now), formatTime(w.meta.Now), typ, itemID, w.meta.Actor, w.meta.Reason, w.meta.Batch, string(body))
	if err != nil {
		return fmt.Errorf("append event: %w", err)
	}
	return nil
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
		t = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "#")))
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

// --- Public write API. Each call is one batch. ---

// leafKinds can be captured. Containers come from clarifying.
var leafKinds = map[string]bool{KindAction: true, KindNote: true, KindDecision: true}

// Capture is the input for a new inbox item.
type Capture struct {
	Kind   string
	Title  string
	Body   string
	Tags   []string
	Source Source
}

// CaptureItem adds an item to the inbox.
func (s *Store) CaptureItem(c Capture, m Meta) (Item, error) {
	if c.Kind == "" {
		c.Kind = KindAction
	}
	if kinds[c.Kind] && !leafKinds[c.Kind] {
		return Item{}, invalid(fmt.Sprintf("cannot capture a %s: capture an action, note or decision; clarify makes containers", c.Kind))
	}
	var it Item
	_, err := s.write(m, func(w *writer) error {
		var err error
		it, err = w.create(Create{Kind: c.Kind, Title: c.Title, Body: c.Body, Bucket: BucketInbox, Tags: c.Tags, Source: c.Source})
		return err
	})
	return it, err
}

// CreateItem adds an item outside the inbox, such as a project.
func (s *Store) CreateItem(c Create, m Meta) (Item, string, error) {
	var it Item
	batch, err := s.write(m, func(w *writer) error {
		var err error
		it, err = w.create(c)
		return err
	})
	return it, batch, err
}

// Result reports one item a write touched. Verb, when set, says what
// happened to it ("Created", "Linked", "Next repeat"); empty means the
// caller's own verb applies.
type Result struct {
	Item    Item
	Changed bool
	Verb    string
}

// Update applies the same patch to each referenced item, in one batch.
// It returns the items after the change and the batch ID. Items created
// by repeat rules are listed after the updated ones.
func (s *Store) Update(refs []string, p Patch, m Meta) ([]Result, string, error) {
	var out []Result
	batch, err := s.write(m, func(w *writer) error {
		for _, r := range refs {
			it, changed, err := w.update(r, p)
			if err != nil {
				return err
			}
			out = append(out, Result{Item: it, Changed: changed})
		}
		for _, it := range w.created {
			out = append(out, Result{Item: it, Changed: true, Verb: "Next repeat"})
		}
		return nil
	})
	return out, batch, err
}

// SetLink adds (or with add false, removes) a link.
func (s *Store) SetLink(from, relation, to string, add bool, m Meta) (bool, string, error) {
	var changed bool
	batch, err := s.write(m, func(w *writer) error {
		var err error
		changed, err = w.link(from, relation, to, add)
		return err
	})
	return changed, batch, err
}

// Change is one step of an applied batch. Op is create, update, link or
// unlink. Item, parent_id values, From and To accept short IDs, full IDs or
// "$ref" names of items created earlier in the same batch.
type Change struct {
	Op     string `json:"op"`
	Reason string `json:"reason,omitempty"`

	// create
	Ref string `json:"ref,omitempty"`
	Create

	// update
	Item       string   `json:"item,omitempty"`
	TagsAdd    []string `json:"tags_add,omitempty"`
	TagsRemove []string `json:"tags_remove,omitempty"`

	// link, unlink
	From     string `json:"from,omitempty"`
	Relation string `json:"relation,omitempty"`
	To       string `json:"to,omitempty"`
}

// Apply runs changes in one transaction and one batch: all or nothing. A
// change's Reason, when set, replaces the batch reason on its events.
func (s *Store) Apply(changes []Change, m Meta) ([]Result, string, error) {
	var out []Result
	batch, err := s.write(m, func(w *writer) error {
		base := w.meta.Reason
		for i, c := range changes {
			w.meta.Reason = base
			if c.Reason != "" {
				w.meta.Reason = c.Reason
			}
			if err := w.applyChange(c, &out); err != nil {
				return fmt.Errorf("change %d (%s): %w", i+1, c.Op, err)
			}
		}
		return nil
	})
	return out, batch, err
}

func (w *writer) applyChange(c Change, out *[]Result) error {
	switch c.Op {
	case "create":
		if c.Ref != "" && !strings.HasPrefix(c.Ref, "$") {
			return invalid(fmt.Sprintf("ref %q must start with $", c.Ref))
		}
		n := len(w.created)
		it, err := w.create(c.Create)
		if err != nil {
			return err
		}
		if c.Ref != "" {
			if _, dup := w.refs[c.Ref]; dup {
				return invalid(fmt.Sprintf("ref %s is used twice", c.Ref))
			}
			w.refs[c.Ref] = it.ID
		}
		for i, it := range w.created[n:] {
			verb := "Created"
			if i > 0 {
				verb = "Next repeat"
			}
			*out = append(*out, Result{Item: it, Changed: true, Verb: verb})
		}
	case "update":
		if c.Item == "" {
			return invalid("update needs item")
		}
		if c.Kind != "" || c.Title != "" || c.Body != "" || c.Bucket != "" || len(c.Tags) > 0 {
			return invalid("update takes set, tags_add and tags_remove; kind, title, body, bucket and tags are for create")
		}
		n := len(w.created)
		it, changed, err := w.update(c.Item, Patch{Set: c.Set, TagsAdd: c.TagsAdd, TagsRemove: c.TagsRemove})
		if err != nil {
			return err
		}
		*out = append(*out, Result{Item: it, Changed: changed, Verb: "Updated"})
		for _, it := range w.created[n:] {
			*out = append(*out, Result{Item: it, Changed: true, Verb: "Next repeat"})
		}
	case "link", "unlink":
		changed, err := w.link(c.From, c.Relation, c.To, c.Op == "link")
		if err != nil {
			return err
		}
		from, err := w.resolve(c.From)
		if err != nil {
			return err
		}
		to, err := w.resolve(c.To)
		if err != nil {
			return err
		}
		verb := "Linked"
		if c.Op == "unlink" {
			verb = "Unlinked"
		}
		from.Title += " " + c.Relation + " [" + to.ShortID + "] " + to.Title
		*out = append(*out, Result{Item: from, Changed: changed, Verb: verb})
	default:
		return invalid(fmt.Sprintf("unknown op %q (want create, update, link or unlink)", c.Op))
	}
	return nil
}

// Undo reverses every event of a batch, newest first, as a new batch:
// updates are set back, created items are canceled, and links are
// removed or restored. It returns the new batch ID and how many events it
// reversed.
func (s *Store) Undo(batch string, m Meta) (string, int, error) {
	batch = strings.ToLower(strings.TrimSpace(batch))
	if m.Reason == "" {
		m.Reason = "undo batch " + batch
	}
	var n int
	newBatch, err := s.write(m, func(w *writer) error {
		// Setting a completion back and forth must not spawn repeats.
		w.noRepeat = true
		rows, err := w.tx.Query(`SELECT seq, type, item_id, payload FROM events WHERE batch_id = ? ORDER BY seq DESC`, batch)
		if err != nil {
			return err
		}
		type ev struct {
			seq                int64
			typ, item, payload string
		}
		var evs []ev
		for rows.Next() {
			var e ev
			if err := rows.Scan(&e.seq, &e.typ, &e.item, &e.payload); err != nil {
				rows.Close()
				return err
			}
			evs = append(evs, e)
		}
		rows.Close()
		if len(evs) == 0 {
			return fmt.Errorf("no batch %q: %w", batch, ErrNotFound)
		}
		if !w.meta.Force {
			if err := w.undoConflicts(batch, evs[0].seq); err != nil {
				return err
			}
		}
		for _, e := range evs {
			switch e.typ {
			case "item.create":
				it, err := getItem(w.tx, e.item)
				if err != nil {
					return err
				}
				target := StateCanceled
				if IsContainer(it.Kind) && it.Kind != KindProject {
					target = StateArchived
				}
				if _, _, err := w.update(e.item, Patch{Set: map[string]string{"state": target}}); err != nil {
					return err
				}
			case "item.update":
				var p updatePayload
				if err := json.Unmarshal([]byte(e.payload), &p); err != nil {
					return err
				}
				if _, _, err := w.update(e.item, Patch{Set: p.Prev, TagsAdd: p.TagsRemove, TagsRemove: p.TagsAdd}); err != nil {
					return err
				}
			case "link.add", "link.remove":
				var p linkPayload
				if err := json.Unmarshal([]byte(e.payload), &p); err != nil {
					return err
				}
				if _, err := w.link(e.item, p.Relation, p.To, e.typ == "link.remove"); err != nil {
					return err
				}
			}
			n++
		}
		return nil
	})
	return newBatch, n, err
}

// undoConflicts refuses an undo that would overwrite changes made after
// the batch: a later event on an item the batch created, or a later event
// setting a field the batch set.
func (w *writer) undoConflicts(batch string, lastSeq int64) error {
	rows, err := w.tx.Query(`SELECT b.type, b.item_id, b.payload, l.payload, i.short_id, l.batch_id
		FROM events b
		JOIN events l ON l.item_id = b.item_id AND l.seq > ? AND l.type = 'item.update'
		JOIN items i ON i.id = b.item_id
		WHERE b.batch_id = ? AND b.type IN ('item.create', 'item.update')`, lastSeq, batch)
	if err != nil {
		return err
	}
	defer rows.Close()
	var conflicts []string
	seen := map[string]bool{}
	for rows.Next() {
		var typ, item, bp, lp, short, lbatch string
		if err := rows.Scan(&typ, &item, &bp, &lp, &short, &lbatch); err != nil {
			return err
		}
		var later updatePayload
		json.Unmarshal([]byte(lp), &later)
		var hit []string
		if typ == "item.create" {
			hit = []string{"changed since"}
		} else {
			var mine updatePayload
			json.Unmarshal([]byte(bp), &mine)
			for f := range mine.Set {
				if _, ok := later.Set[f]; ok && f != "completed_at" && f != "waiting_since" {
					hit = append(hit, f)
				}
			}
		}
		if len(hit) == 0 {
			continue
		}
		msg := fmt.Sprintf("[%s] %s (batch %s)", short, strings.Join(hit, ", "), lbatch)
		if !seen[msg] {
			seen[msg] = true
			conflicts = append(conflicts, msg)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		return invalid("later changes would be overwritten: " + strings.Join(conflicts, "; ") +
			". Undo those batches first, or pass --force")
	}
	return nil
}

// BatchEvents returns the events of one batch, oldest first.
func (s *Store) BatchEvents(batch string) ([]Event, error) {
	return s.events(`WHERE batch_id = ? ORDER BY seq`, strings.ToLower(batch))
}
