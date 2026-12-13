# SQLite is the source of truth, with an append-only event log; backup, not sync

**Status: superseded by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md).**

docket stores current state in SQLite tables (`items`, `links`) and every change in an append-only `events` table, written in the same transaction. Each instance lives on one machine (personal laptop, work laptop), so the need is backup, not sync: `docket backup` writes a `VACUUM INTO` snapshot to `backup_dir`.

## Considered options

- **Per-machine JSONL event files in iCloud Drive as the source of truth, SQLite as a rebuildable cache.** Safe to sync, since no two machines write the same file. Rejected once we settled on one instance per machine: it pays for replay, machine IDs and cache rebuilds to solve a sync problem we don't have.
- **The live SQLite file in iCloud Drive.** Rejected: iCloud syncs whole files with no locking and can upload a half-written database or miss the `-wal` file.

## Consequences

If multi-machine sync is needed later, export `events` to per-machine JSONL and adopt the first option; the data model already supports it. Event volume is small (estimate 5 to 20 MB a year), so the log is never compacted.
