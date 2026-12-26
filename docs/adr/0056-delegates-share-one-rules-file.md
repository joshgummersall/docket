# Delegates share one rules file, and a brief names no terminal

A delegated action's file held three things besides the brief and its report: a copy of the delegate rules, the ID of the terminal its session opened in, and a commit to add that ID. Josh asked for one shared `.docket/delegate.md`, and why the terminal was in the report at all (2026-12-26). Revises ADR 0023, ADR 0033 and ADR 0036. No new commands, kinds, fields or settings.

## Decision

- **The rules live in `.docket/delegate.md`**, one copy for every delegate. `docket init` writes it and `docket upgrade` rewrites it, like `AGENTS.md`; a space's own rules stay in `.docket/space.md`. The rules say what they said.
- **The first prompt supplies what differs**: the brief's path and ID, the rules file's path and Chief's session name.
- **`waiting_on` alone tells that an action is delegated.** The rules' heading was a second mark of the same fact. No one else is named `<name>-delegate-<id>`.
- **`docket delegate` refuses when the file is missing**, before it changes anything, and names `docket upgrade`. This covers a new docket in a space not yet upgraded.
- **Chief notes a terminal in `.docket/sessions/<session name>.terminal`.** docket already keeps the session's conversation ID and model there, and the folder already ignores itself in git. A Chief that starts fresh finds the note by the session's name, Scout's too. The note is machine state: it means nothing on another computer or after the terminal closes, so it needs no history.

## Consequences

- Items delegated before this keep the rules in their briefs, and docket does not remove them. `--resume` gives such a delegate the same prompt as any other, so it reads the shared file too.
- A delegate that forgets the rules, after a long session, no longer meets them each time it reads its brief. After `/clear` it gets the first prompt again (ADR 0050).
- An action whose `waiting_on` was set by hand to its delegate's name counts as delegated: `docket delegate` opens the session and commits nothing.
- A change to the rules reaches every delegate that opens or resumes after the upgrade.
- `docket upgrade` replaces a `.docket/delegate.md` the user made. git keeps what was committed.

## Considered options

- **Put the rules in the first prompt.** Rejected: a long prompt, and no file for the user or Chief to read.
- **Put the rules in `AGENTS.md` or a skill.** Rejected: every session loads `AGENTS.md`, and a skill loads only if the agent chooses it.
- **Fill the ID and Chief's name into the file.** Rejected: the ID differs for each delegate, so it would be a file for each again.
- **A frontmatter field for the terminal.** Rejected: it would still be in the item and in history.
- **docket records the terminal itself.** Rejected: it would need code for each terminal tool (ADR 0036).
