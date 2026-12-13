-- Current state. Every change to these tables is also recorded in events,
-- in the same transaction.
CREATE TABLE items (
    id            TEXT PRIMARY KEY,               -- ULID
    short_id      TEXT NOT NULL UNIQUE,           -- shown in views, typed by the user
    kind          TEXT NOT NULL CHECK (kind IN ('area', 'project', 'resource', 'action', 'note', 'decision')),
    title         TEXT NOT NULL,
    body          TEXT NOT NULL DEFAULT '',
    parent_id     TEXT REFERENCES items (id),
    bucket        TEXT NOT NULL DEFAULT 'inbox' CHECK (bucket IN ('inbox', 'active', 'someday')),
    state         TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'done', 'canceled', 'archived')),
    start_date    TEXT,                           -- YYYY-MM-DD
    deadline      TEXT,                           -- YYYY-MM-DD
    waiting_on    TEXT,
    waiting_since TEXT,                           -- YYYY-MM-DD
    heading       TEXT,
    repeat_rule   TEXT,
    created_at    TEXT NOT NULL,                  -- RFC 3339, UTC
    updated_at    TEXT NOT NULL
);

CREATE INDEX items_parent ON items (parent_id);
CREATE INDEX items_open ON items (state, bucket, start_date);

CREATE TABLE item_tags (
    item_id TEXT NOT NULL REFERENCES items (id),
    tag     TEXT NOT NULL,
    PRIMARY KEY (item_id, tag)
);

CREATE INDEX item_tags_tag ON item_tags (tag);

CREATE TABLE links (
    from_id    TEXT NOT NULL REFERENCES items (id),
    relation   TEXT NOT NULL CHECK (relation IN ('supersedes', 'blocked_by', 'relates_to')),
    to_id      TEXT NOT NULL REFERENCES items (id),
    created_at TEXT NOT NULL,
    PRIMARY KEY (from_id, relation, to_id)
);

CREATE INDEX links_to ON links (to_id, relation);

-- The history: append-only, never updated or deleted.
CREATE TABLE events (
    seq      INTEGER PRIMARY KEY AUTOINCREMENT,
    id       TEXT NOT NULL UNIQUE,                -- ULID
    ts       TEXT NOT NULL,                       -- RFC 3339, UTC
    type     TEXT NOT NULL CHECK (type IN ('item.create', 'item.update', 'link.add', 'link.remove')),
    item_id  TEXT NOT NULL,
    actor    TEXT NOT NULL CHECK (actor IN ('user', 'claude', 'system')),
    reason   TEXT NOT NULL DEFAULT '',
    batch_id TEXT,
    payload  TEXT NOT NULL                        -- JSON
);

CREATE INDEX events_item ON events (item_id, seq);
CREATE INDEX events_batch ON events (batch_id) WHERE batch_id IS NOT NULL;

CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN
    SELECT RAISE(ABORT, 'events are append-only');
END;

CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN
    SELECT RAISE(ABORT, 'events are append-only');
END;

-- Keyword search over titles and bodies.
CREATE VIRTUAL TABLE items_fts USING fts5 (title, body, content = 'items', content_rowid = 'rowid');

CREATE TRIGGER items_fts_insert AFTER INSERT ON items
BEGIN
    INSERT INTO items_fts (rowid, title, body) VALUES (new.rowid, new.title, new.body);
END;

CREATE TRIGGER items_fts_delete AFTER DELETE ON items
BEGIN
    INSERT INTO items_fts (items_fts, rowid, title, body) VALUES ('delete', old.rowid, old.title, old.body);
END;

CREATE TRIGGER items_fts_update AFTER UPDATE OF title, body ON items
BEGIN
    INSERT INTO items_fts (items_fts, rowid, title, body) VALUES ('delete', old.rowid, old.title, old.body);
    INSERT INTO items_fts (rowid, title, body) VALUES (new.rowid, new.title, new.body);
END;
