# State commands commit only their own change

ADR 0011 had `done`, `cancel` and `defer` commit everything pending, as `commit` does. In use, edits to other files rode along under a generic `done: <title>` message, and their reasons were lost (notes on an account balance, an insurance filing). The same review of the first day's friction found three gaps in the guidance. Revises ADR 0011 and ADR 0012; no new commands, kinds or fields.

## Decision

- `done`, `cancel`, `defer` and `handoff` refuse, changing nothing, while files other than the items' own have uncommitted changes. An item's own files are a leaf's file, or anything inside a project's folder. The error lists the other files and says to commit them first with their own reason. `commit` still commits everything.
- The manual and skills say to commit each change when it is made, so the refusal is rare.
- **One question per message, always.** ADR 0011 already said so for judgment calls; an interview during capture still sent nine numbered questions. The manual, the `docket` skill and `/docket-capture` now say it applies everywhere, interviews included, and never as a numbered list.
- **A project is done when its outcome has happened.** A trip project was closed when the friend being visited agreed to dates. A project whose outcome is still ahead keeps an action dated for it ("Fly out", `start:` the day) and closes afterward.
- **Closing a handoff closes its pane.** The main thread notes in the brief where the session opened, as the launch skill reports it, and closes it with the item. How to close it is the user's tool's business and lives in `local.md`.

## Considered options

- **Commit only the items' own files and leave the rest pending.** Rejected: a `done` that moves a file, spawns a repeat or archives a project folder touches paths that are hard to list exactly, and a silent partial commit hides that other changes are waiting.
- **Exempt `.docket/config.toml`.** Rejected: a config change deserves its own reason like any other.
- **docket records the pane in `handoff`.** Rejected: docket never calls cmux (ADR 0012); the launch skill knows the pane, and the main thread writes it down.
