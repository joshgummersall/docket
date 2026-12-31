# Chief learns from notes and actions, and a lesson reaches filing

Josh asked that Chief learn from how he acts on cards, not only from the moves (2026-12-31). In a real space, about half of the notes sat on cards where he agreed with Chief, and the skill said not to log those. Several gave a general reason not to track something, which could change only the next card's suggestion: nothing told Chief to use it when it creates an item. Revises ADR 0046 and ADR 0053. No new commands, kinds, fields or settings.

## Decision

- **A lesson may change what Chief files and how it words an item**, as well as the cards. It does not change the agenda, delegates or tone; the Space rules serve those.
- **The signals are notes, overrides, how a Discuss ends, edits to a draft, and opening the context.** A note counts on any card, when it gives a reason or a preference. Each signal changes something Chief does.
- **Opening the context is a weak signal.** The page sends it with the answer, `docket cards` prints `(opened context)`, and docket stores nothing. Chief uses it only with an override or a Discuss, or when docket says it happened on most cards, and only to put a better fact in the visible reason. It is never a rule about the user.
- **An adopted rule goes where it is used.** One about filing is one line in `.docket/space.md`, which every session loads; one about cards alone stays in `judgment.md`, with all the evidence.
- **One note is enough when the user states a general reason.** A pattern that Chief infers still needs three cases, past runs included.
- **At most two questions a run, and never a rule without a yes.** A rule that failed comes first, then a stated reason, then a pattern.
- **A wrong rule shows itself.** Chief names the rule in the card's visible reason, and says in one line what it did not file. When the user goes against a rule once, Chief asks whether to keep, narrow or drop it.

## Consequences

- A filing rule costs one line in every session. `/prune` checks it like the others.
- A rule can keep something out of the space that the user wanted. The one line that says so is the only guard, so Chief must not leave it out.
- docket counts the cards whose context was opened, as it counts overrides (ADR 0053), because agents did not count.

## Considered options

- **A new file for lessons.** Rejected: Chief would have to remember to read it each time it files something.
- **Chief adopts rules itself and reports them.** Rejected: a wrong one changes what is filed until the user notices.
- **Record link clicks, time on a card and undos.** Rejected: they point to no change in what Chief does, and the final answer already holds what an undo led to.
