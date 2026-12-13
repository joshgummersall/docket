# docket

**A personal GTD + PARA system driven by Claude: capture anything, clarify it into commitments, review it weekly, and keep a log of every decision and change.**

GTD supplies the workflow (capture, clarify, organize, review, engage). PARA supplies the structure (Projects, Areas, Resources, Archive). Claude does the clarifying and reviewing; the `docket` CLI owns every write and keeps a full history, so any change can be explained (`docket log`) and reversed (`docket undo`).

One binary, one SQLite file, one instance per machine. Self-contained: no sync service, no external knowledge base.

New here? Start with [TEST-DRIVE.md](TEST-DRIVE.md). The language is in [CONTEXT.md](CONTEXT.md) and the decisions in [docs/adr/](docs/adr/).

## Install

```
mise run install      # builds bin/docket, copies it to ~/.local/bin, adds the dk alias
docket init           # creates the database and a commented config.toml
```

Claude plugin, from Claude Code:

```
/plugin marketplace add /path/to/this/repo
/plugin install docket@docket
```

## Commands

`docket --help` lists them; `docket <command> --help` documents each.

| Group | Commands |
|---|---|
| Capture and change | `capture`, `new`, `done`, `cancel`, `archive`, `reopen`, `someday`, `activate`, `defer`, `wait`, `set`, `edit`, `link`, `unlink`, `apply` |
| Views | `inbox`, `today`, `upcoming`, `anytime [@tag]`, `waiting`, `someday`, `projects`, `logbook` |
| Inspect | `show`, `context`, `search`, `review` |
| History and admin | `log`, `undo`, `render`, `backup`, `init`, `version` |

Every write prints a batch ID; `docket undo <batch>` reverses it.

## Claude skills

| Skill | Does |
|---|---|
| `docket` (model-invoked) | Shared rules, loaded by the others and by Claude whenever you mention tasks or decisions: what Claude may write directly, how it proposes the rest, one question at a time with context |
| `/docket:capture` | Adds to the inbox, recording the repo, branch and what you were doing |
| `/docket:clarify` | Inbox to outcomes: one approval for the obvious items, then one question at a time |
| `/docket:review` | Walks the nine review checks, one finding at a time |
| `/docket:today` | Proposes 3 to 5 actions to start today |
| `/docket:decide` | Records a decision (Context, Options, Why, Revisit when), superseding any earlier one |

## Files

| What | Where |
|---|---|
| Config | `$XDG_CONFIG_HOME/docket/config.toml` (`~/.config/docket/`) |
| Database | `$XDG_DATA_HOME/docket/docket.db` (`~/.local/share/docket/`) |
| Views | `$XDG_STATE_HOME/docket/views/*.md` (`~/.local/state/docket/views/`) |
| Body mirror (read-only) | `$XDG_STATE_HOME/docket/bodies/<id>-<slug>.md` |

`DOCKET_DATA_DIR` moves everything (database, views, mirror) into one folder: use it for a second instance or a sandbox.

```toml
# config.toml
drop_dir   = "~/Library/Mobile Documents/com~apple~CloudDocs/docket-inbox"
backup_dir = "~/Library/Mobile Documents/com~apple~CloudDocs/docket-backups"
file_search_dirs = ["~/Documents"]  # docket search also lists Spotlight matches here

deadline_window_days = 3   # deadlines this close appear in Today
stale_project_days   = 30
waiting_days         = 7
chronic_defer_count  = 3
```

To keep views current and backups fresh, schedule two daily jobs with your job runner: `docket render` just after midnight (Today depends on the date) and `docket backup --keep 60`.

Files dropped into `drop_dir` (by an iOS Shortcut, say) become inbox items the next time any docket command runs, and move to `drop_dir/.ingested/`. A text file (`.txt`, `.md`, no extension) becomes an item from its text; any other file (PDF, image) becomes an item titled with its file name whose body holds its path under `.ingested/`, for `/docket:clarify` to describe. `docket search` also lists files under `file_search_dirs` that Spotlight matches and no item names yet, under "Unfiled files" (ADR 0009).

## Develop

```
mise run test
mise run build
```

Schema changes go in a new `internal/store/migrations/NNNN_description.sql`.

## Not built yet

Multi-machine sync, a web UI, a staged proposal queue for unattended Claude runs, embeddings search, sequential projects, Alfred workflow.
