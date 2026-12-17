# `--resume` goes by conversation ID

`--resume` passed the session's name to `claude --resume` (ADR 0012). Names repeat: each fresh Chief has the same one (ADR 0028), and `/clear` starts a new conversation under it. Claude Code shows a list when several share a name, and Josh found that "not great" (2026-12-16). Revises ADR 0012 and ADR 0033; no new commands, kinds, fields or settings.

## Decision

- **A hook saves the ID.** docket passes `--settings` with a `SessionStart` hook that writes what Claude Code tells it to `.docket/sessions/<session>.json`. The hook belongs to that session alone, adds to the space's own hooks, and runs again after `/clear`, which a test showed gives a new ID and keeps the name.
- **`--resume` reads that file** and passes the ID, with `--name` so messages still find the session. With no file, it passes the name as before.
- **The folder ignores itself** with its own `.gitignore`, so it works in a space that has not been upgraded.

## Consequences

- The file holds the conversation that started last. With two Chiefs open, that is the newer one.
- After `/clear`, `--resume` returns to the cleared conversation, not the one before it.
- cmux starts claude through a wrapper with its own `--settings`, and merges docket's into them. A wrapper that dropped them would leave no ID, or an old one.
- docket reads the hook's documented input, not Claude Code's own files (ADR 0012).

## Considered options

- **docket picks the ID with `--session-id`.** Rejected: `/clear` changes it, and `--resume` would return to the conversation before.
- **`claude --continue`.** Rejected: it takes the latest conversation in the folder, which may be Scout's.
- **A date in the session name.** Rejected: agents message Chief by a fixed name, and `/clear` would still repeat it.
- **The hook in the space's `.claude/settings.json`.** Rejected: it would run for every session in the folder and need a way to tell them apart.
