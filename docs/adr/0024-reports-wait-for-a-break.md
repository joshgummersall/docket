# Reports wait for a break in the user's work

A delegate that could message Chief sent `Report ready in [<id>]` when it finished, which started a turn in Chief even in the middle of other work. Scout had the same problem and got a queue (ADR 0021). Josh: delegates should "use the same scout semantics when finishing a report", and he wants to tell the delegate "let chief know we're done" and have Chief close it out (2026-12-15). Revises ADR 0012, ADR 0016 and ADR 0023; no new commands, kinds or fields.

## Decision

- **A finished report sends nothing.** The delegate tells the user in its own session that the report is ready, and waits. The `## Report` in the brief is the queue: `docket waiting` and the agenda show it.
- **Chief takes up reports at a break**, under the rule Scout's queue already had. The manual now defines a break once, under Sessions, and Scout and Delegates both refer to it.
- **The user can accept the outcome in the delegate's session.** The delegate brings its report up to date, adds `Accepted by the user: <date>` to it, and messages Chief that the user accepts the outcome of `[<id>]`. Chief finishes the piece of work in progress, summarizes the report, files the next steps (judgment calls one at a time), runs `docket done`, tells the session the item is closed and closes its pane or tab. It does not ask the user to accept again.
- **The line in the report is the record; the message only points to it.** Sessions that cannot message each other still work: the delegate asks the user to tell Chief, and Chief finds the line at a break in any case. The delegate writes it only when the user said so.
- **Blocked or urgent**: the delegate may message Chief before that, in one line, as Scout may for an urgent finding.

## Consequences

- A report the user does not mention waits until Chief's next break or agenda.
- Briefs delegated before this change keep their old rules, so their sessions may still send `Report ready`; the manual tells Chief to hold it for the break.
- The delegate's first prompt ends `Chief is <name>-chief` instead of `report to <name>-chief`, which invited the message.

## Considered options

- **A findings folder for reports, like Scout's.** Rejected: the report in the brief is already a queue, and a second place could disagree with it.
- **Acceptance by message only.** Rejected: it is lost when Chief is not running or the sessions cannot message each other.
