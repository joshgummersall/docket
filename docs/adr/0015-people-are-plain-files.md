# People are plain files with a fixed shape

The user wants the agent to know the people in their life: who they are to the user, how to reach them, and who decides what. ADR 0011 already had `people/<name>.md` context files, but said nothing about their shape, so the agent wrote them unevenly and seldom read them. Revises ADR 0011: conventions in the manual and skills only; no new commands, kinds or fields.

## Decision

- A Person file is plain markdown at `people/<name>.md`, with these top lines: `Who:`, `Reach:`, `Decides:`, `Prefers:`, then a `## Notes` section of dated lines. git keeps its history.
- Its file name is how every item names that person, `waiting_on` included, so one search finds them all.
- The agent reads a person's file before it drafts a message to them, plans with them, hands them a task or records a decision they take part in. It adds durable facts as routine changes, and asks first before it records something sensitive (health, money, a conflict).
- `Decides:` is standing authority. A decision in which someone other than the user decides or must approve gets an optional `## Who decides` section.
- Keeping in touch is a repeating action, not a field.

## Considered options

- **`kind: person` with an ID, so `commit` checks `waiting_on` names and links.** Rejected for now: a new kind and validator rules for a check the agent can do with a search. Revisit if names drift in practice.
- **A review check for people not contacted lately.** Rejected: a repeating action already does it, for exactly the people the user cares to keep up with.
