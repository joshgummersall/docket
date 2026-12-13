# Bodies live in SQLite, mirrored to read-only files

**Status: superseded by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md).**

Item bodies are markdown stored in SQLite. After every write docket regenerates `$XDG_STATE_HOME/docket/bodies/<id>-<slug>.md` with mode 444, so Claude, grep and cmux can read, reference and upload them. Edits go only through `docket edit` (`$EDITOR`, `--body -` or `--replace OLD NEW`), and each edit stores the full body in an event.

## Considered options

- **Files as the source of truth, reconciled into events on each run and by a Claude hook.** Lets Claude's Edit tool work in place, but creates two sources of truth, coarse history and edge cases for deletes and renames. Rejected for v1; it remains the upgrade path if editing long notes through `docket edit` proves too clumsy.
- **SQLite only, no mirror.** Rejected: Claude and other tools work best on files.

The read-only mode is deliberate: an in-place edit fails loudly rather than being silently overwritten on the next regeneration.
