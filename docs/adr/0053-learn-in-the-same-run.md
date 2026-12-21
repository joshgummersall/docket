# Cards runs count overrides, and Chief proposes the rule in the same run

Two spaces were audited on 2026-12-20. In both, most cards suggested Keep (49 of 67, and 78 of 79), and the user chose something else in a third or more of the answers, mostly a move that closes or parks the item. Both had groups of three or more similar overrides, and neither Chief ever proposed a rule. Revises ADR 0045 and ADR 0046. No new commands, kinds or settings.

## Decision

- **`docket cards` counts the overrides.** Before `done` or `stopped` it prints one line: `overrides: keep->cancel 3 (k3f9 m2e4 x8w5), keep->later 1 (p7an)`. Counting was left to the agent, which did not do it. Discuss is left out, since its outcome is settled in chat, and so are note cards.
- **Chief proposes a rule in the run that shows it**, in chat, one question at a time, after it reports what it applied. It was to add a note card to the next run, which meant remembering across sessions.
- **The same move is not enough.** Three overrides make a rule only when they share a reason or a kind of item too. Eight Laters in one tired evening say nothing about the ninth.
- **Chief looks for a reason to close an item before it suggests Keep**: already done, tracked elsewhere, an answer that would change nothing, or no life in it. Keep needs a reason of its own. Without a fact that points to a move, Chief does not guess.

## Consequences

- The user still adopts every rule, and a no is recorded so that Chief does not ask again.
- The note card stays for compacting `judgment.md`.
- A suggestion to close is easier to accept by mistake than Keep. Undo works on every card, and Chief applies nothing before the last one.
- To check in two weeks: the share of answers that differ from the suggestion should fall.

## Considered options

- **Leave out the cards where Chief suggests Keep.** Rejected: the user changed too many of them.
- **docket writes the note card into the next run.** Rejected: it can group by move but not by reason, and the reason makes the rule.
