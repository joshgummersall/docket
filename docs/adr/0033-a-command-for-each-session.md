# Each session has its own command

Josh asked for clearer commands: "`docket chief` to fire up main thread, `docket scout` for the scout, optionally `docket delegate`" (2026-12-16). `docket start --scout` hid one role behind a flag of another, and `docket delegate` named a role but did not open it. Revises ADR 0012, ADR 0021 and ADR 0023: `chief` and `scout` replace `start`, thirteen commands in all; no new kinds, fields or settings.

## Decision

- **`docket chief` and `docket scout`** do what `docket start` and `docket start --scout` did, with the same `--resume`. `start` is gone, with no alias: Josh is the only user (as in ADR 0029).
- **`docket delegate <id>` opens the delegate** in its terminal, after it sets `waiting_on`, appends the rules and commits. Josh chose this over leaving it as it was and over an `--open` flag: the three commands now work alike, and Chief opens a delegate as it opens Scout, with a split that runs one command.
- **`docket delegate <id> --resume`** returns to a delegate after a crash. Opening or resuming an action that is already delegated neither checks for pending changes nor commits, so it never commits a half-written report under the wrong reason.
- **All three refuse to run when stdout is not a terminal**, before they change anything. A Chief with the old manual would run `docket delegate` in its shell tool, where claude could work the brief headless and unseen.

## Consequences

- The delegate's commit happens in the new pane, not in Chief's shell. The manual has Chief check `docket waiting` before it changes anything else, which also catches a refusal.
- docket no longer prints the session name and prompt, so the prompt needs no quoting rules or length limit. It always names the brief's path.
- docket still has no cmux code (ADR 0012): the user's skills open the split.

## Considered options

- **`delegate` still prints, and `--open` opens.** Rejected by Josh: it would differ from the other two commands.
- **Keep `start` as an alias.** Rejected: two names for one thing is what the note asks to end.
