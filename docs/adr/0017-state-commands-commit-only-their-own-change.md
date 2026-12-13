# State commands commit only their own change

ADR 0011 had `done`, `cancel` and `defer` commit everything pending, as `commit` does. In use, edits to other files rode along under a generic `done: <title>` message, and their reasons were lost (notes on an account balance, an insurance filing). The same review of the first day's friction found three gaps in the guidance. Revises ADR 0011 and ADR 0012; no new commands, kinds or fields.

## Decision

- `done`, `cancel`, `defer` and `handoff` refuse, changing nothing, while files other than the items' own have uncommitted changes. An item's own files are a leaf's file, or anything inside a project's folder. The error lists the other files and says to commit them first with their own reason. `commit` still commits everything.
- The manual and skills say to commit each change when it is made, so the refusal is rare.
- **One question per message, always.** ADR 0011 already said so for judgment calls; an interview during capture still sent nine numbered questions. The manual, the `docket` skill and `/docket-capture` now say it applies everywhere, interviews included, and never as a numbered list.
- **A project closes when no real actions remain, and reopens when new ones come.** A trip project was closed when the friend being visited agreed to dates, then started again as a new project when a half day off had to be requested. Its outcome was still ahead, but nothing remained to do; the friction was the restart, not the close. To reopen, the agent moves the folder back out of `_archive/`, removes `state` and `completed` from `project.md`, and adds the actions.
- **Deadlines are only real dates.** A deadline is one the user states or an outside one (the date a bill must be paid, a filing date, an appointment). The agent never invents one and does not propose one; ADR 0011 had it ask first, which still invited made-up urgency. Promoted from the user's own space rules ("no artificial deadline needed").
- **Closing a handoff closes its pane.** The main thread notes in the brief where the session opened, as the launch skill reports it, and closes it with the item. How to close it is the user's tool's business and lives in `local.md`.

## Considered options

- **Commit only the items' own files and leave the rest pending.** Rejected: a `done` that moves a file, spawns a repeat or archives a project folder touches paths that are hard to list exactly, and a silent partial commit hides that other changes are waiting.
- **Exempt `.docket/config.toml`.** Rejected: a config change deserves its own reason like any other.
- **A project stays open until its outcome has happened, with a dated action for it ("Fly out").** First adopted, then rejected by the user: a project with no real actions does not need to appear open, and a placeholder action is noise.
- **docket records the pane in `handoff`.** Rejected: docket never calls cmux (ADR 0012); the launch skill knows the pane, and the main thread writes it down.
