# Chief asks before it opens Scout

A fresh Chief opened Scout in a split after the agenda (ADR 0021, ADR 0031). Josh found that annoying: the "agenda should just ask me to confirm if it should start" (2026-12-16). Revises ADR 0021, ADR 0023 and ADR 0031. No new commands, kinds, fields or settings.

## Decision

- **The agenda's last line asks** whether to open Scout, when Scout has sources and is not running. It is the only question the agenda asks. Chief opens Scout only on a yes, and asks once a session.
- The question gives the last pass, so it replaces the "Scout down" line.
- Chief looks at its list of sessions in the same step as the agenda's script, so the check adds no round.

## Consequences

- When Josh says no, or misses the question, no source is read until Scout opens.

## Considered options

- **A setting for automatic, ask or never.** Rejected: one user wants one behavior, and `.docket/space.md` can hold a rule that differs.
- **Never mention it, and leave `docket scout` to the user.** Rejected: a Scout that stopped would go unnoticed.
