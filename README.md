# docket

**A personal GTD + PARA system driven by Claude: capture anything, clarify it into commitments, review it weekly, and keep a log of every decision and change.**

GTD supplies the workflow (capture, clarify, organize, review, engage). PARA supplies the structure (Projects, Areas, Resources, Archive). Claude does the clarifying and reviewing; the `docket` CLI owns every write and keeps a full history.

One binary, one SQLite file, one instance per machine. Self-contained: no sync service, no external knowledge base.

Status: design only. See [`CONTEXT.md`](CONTEXT.md) for the language and [`docs/adr/`](docs/adr/) for the decisions.

## Shape

- **CLI**: `docket` (alias `dk`), Go, single binary.
- **Storage**: SQLite is the source of truth. Nightly `docket backup` writes a snapshot to `backup_dir` (for example iCloud Drive).
- **Views**: markdown files regenerated after every write, read in cmux's markdown viewer (live reload).
- **Claude plugin**: skills `/capture`, `/clarify`, `/review`, `/today`, `/decide`.

## Layout

| What | Where |
|---|---|
| Config | `$XDG_CONFIG_HOME/docket/config.toml` |
| Database | `$XDG_DATA_HOME/docket/docket.db` |
| Views | `$XDG_STATE_HOME/docket/views/*.md` |
| Body mirror (read-only) | `$XDG_STATE_HOME/docket/bodies/<id>-<slug>.md` |

`DOCKET_DATA_DIR` overrides the data directory (tests, a second instance).

```toml
# config.toml
drop_dir   = "~/Library/Mobile Documents/com~apple~CloudDocs/docket-inbox"
backup_dir = "~/Library/Mobile Documents/com~apple~CloudDocs/docket-backups"

deadline_window_days = 3   # deadlines this close appear in Today
stale_project_days   = 30
waiting_days         = 7
chronic_defer_count  = 3
```

## Capture

- `docket capture "..."` from a terminal or Alfred
- `/capture` in any Claude session
- any text file in `drop_dir` (an iOS Shortcut, for example) becomes an inbox item on the next run

Every capture records its source: `cwd`, git repo and branch, Claude session, URL, or drop file.

## Views

| View | Shows |
|---|---|
| Today | open actions with `start_date <= today`, plus deadlines within the window |
| Upcoming | `start_date > today` |
| Anytime | open, started, active actions; filter by tag |
| Waiting | actions with `waiting_on` set, oldest first |
| Someday | `bucket = someday` |
| Projects | each project with its actions, notes and decisions |
| Logbook | completed and canceled items |
| Review | the weekly review checks |

## Commands (planned)

```
docket init
docket capture "text" [--kind note|decision] [--from ...] [--url ...]
docket inbox | today | upcoming | anytime [@tag] | waiting | someday | projects | logbook
docket show <id>          # writes views/item.md
docket context <id>       # decision context bundle for one item
docket edit <id> [--body - | --replace OLD NEW]
docket apply <batch.json> [--actor claude --reason ...]
docket done | defer | someday | drop <id>
docket link <id> <relation> <id>
docket search <query>
docket review             # the nine review checks
docket log [<id>] [--actor claude] [--batch <id>]
docket undo <batch>
docket backup
```

## Deferred

Multi-machine sync, web UI, staged proposal queue, scheduled agents, embeddings search, a people model, full RRULE repeats, editing bodies in place as files.
