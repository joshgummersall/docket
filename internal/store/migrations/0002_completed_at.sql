-- When an item was last marked done or canceled, for the logbook.
ALTER TABLE items ADD COLUMN completed_at TEXT;
