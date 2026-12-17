# Scout has quiet hours

Scout woke all night. Backoff (ADR 0027) only stretches each source's checks to at most 2 hours apart, so it spent tokens and could message Chief while Josh slept. Josh asked for quiet hours (2026-12-16). Revises ADR 0021 and ADR 0027. One new setting in `.docket/scout.md`; no new commands, kinds or fields.

## Decision

- **`quiet: 22:00-07:00` at the top of `.docket/scout.md`** stops all checks in that window, in local time. A source may set its own window, or `quiet: off`. With no `quiet:` line, nothing changes.
- **Scout sleeps; it does not check and hold.** A source in its quiet hours is never due, and its next check counts as the end of the window. Markers keep the plain `next:`, so a change to `quiet:` works at the next pass.
- **A pass the user asks for ignores quiet hours.**

## Consequences

- An urgent finding that arrives in quiet hours waits until they end. `quiet: off` is for a source where that is too long.
- The first pass after quiet hours reads from each marker, so it misses nothing, but it can be large.
- The heartbeat's `next wake` shows the end of quiet hours, so Chief still sees Scout as running.

## Considered options

- **Check overnight and hold the messages.** Rejected: it costs the same tokens, and the user sees the findings no sooner.
- **Separate hours for weekends.** Left out until someone wants them.
