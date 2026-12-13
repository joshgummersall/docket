# An action can wait on another item

The user wanted an order for new glasses [8zgc] to wait until a check on a benefits balance [m9eg] was done. docket had no way to say so: `start` hides an action until a date, and `waiting_on` named a person or session. The workaround, a guessed `start` date, breaks when the first item slips. Revises ADR 0011; no new commands, kinds or fields.

## Decision

- `waiting_on` may hold a link to an item: `waiting_on: [m9eg]`. Unquoted, YAML reads that as a list of one; docket accepts it, and the quoted form `"[m9eg]"`, as the same link. Any other value is a person or session, as before.
- Such an action is a Waiting for like any other: off Anytime, listed by `docket waiting` with the item's title ("waiting on [m9eg] Check benefits balance"), flagged by review when it waits long. Its deadline still shows.
- `done` and `cancel` on an item clear `waiting_on` and `waiting_since` on every open action waiting on it, in the same commit, and print each: "Now a next action: [8zgc] …", or, after a cancel, "No longer waits on canceled [m9eg]: … check it still applies".
- `commit` refuses a `waiting_on` link that matches no item, points at the action itself, or points at an item already closed.

## Considered options

- **GTD's answer: file the later action only when the first is done**, with "Then: …" in the first action's body. Rejected: the later action's deadline would sit in prose, out of `today` and `upcoming`.
- **A new `after:` field.** Rejected: a dependency is a Waiting for whose blocker is the user's own item; a second field would duplicate `waiting_on`'s lists and review checks.
- **Several blockers (`waiting_on: [a1b2, c3d4]`).** Rejected for now: one case so far had one blocker. A list of several stays invalid, so adding it later breaks nothing.
- **Wait for a second case** (the user's rule against system changes without a clear reason). Rejected by the user: the guessed date already failed once, and the change is small.
