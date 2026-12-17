# The agenda is not a break

ADR 0021 made "after the agenda" a break, where Chief files routine Scout findings. The agenda skill says to file nothing until the user says so, and ends waiting on the user, and a turn that ends waiting is not a break. On 2026-12-16 Chief listed a finding and waited. A prompt audit found the conflict (2026-12-17), and Josh chose that the agenda waits. Revises ADR 0021. No new commands, kinds, fields or settings.

## Decision

- **The agenda is not a break.** It lists Scout's queue with where Chief would file each finding, and waits. Chief sorts the queue at the next break: when a piece of work with the user is over, or when they ask.

## Consequences

- The agenda stays read-only and needs no further round before the user sees it.
- A routine finding stays in the queue until the first piece of work ends, or until the user tells Chief to file it.

## Considered options

- **Sort the queue in the agenda's turn**, with "file nothing" covering only `Inbox/`. Rejected: the agenda would write and commit, and the user would wait longer for it.
