# The agenda says when nothing changed

Josh asked for a way to cut the tokens that /agenda uses when it runs again and again beside a Scout that runs on a schedule, and suggested caching the output for about 15 minutes with an optional override (2026-12-19). The personal space's `gather.sh` prints about 13.5 KB (roughly 3,500 tokens) in 0.4 s, and each agenda also costs the model turn that reads it. Revises ADR 0026 only in that the agenda skill's script keeps one ignored file; no new command, kind or field.

## Decision

- **`gather.sh --if-changed` compares, it does not expire.** The script hashes its own output and keeps the hash and time in `.docket/agenda/last`. With the flag, when the hash matches the last run, it prints one line (`unchanged: the agenda is the same as the one printed at 10:42`) and Chief prints its last agenda again, word for word (revised 2026-12-19: Josh did not want a one-sentence answer, only no recompute). Any other run prints everything and stores the new hash. Josh chose a content check over a timer: it cannot go stale, since a capture, a finished action or a new Scout finding changes the output at once, and it needs no override, so there is none (Josh: "leave it out").
- **Scout's clock is not a change.** Scout rewrites `.docket/scout/heartbeat.md` on every pass. For the comparison the script replaces times in the heartbeat section with a placeholder, replaces the empty-check counts (`(13 empty)`, which grow on every empty pass) with `(N empty)`, drops the `last pass:` line (it sometimes ends in "(asked by Chief)") and drops the `Now:` line, so a pass that found nothing leaves the hash alone. A source line that says something new (an error, a count) does change it. The one time that decides something, Scout's next wake being more than 15 minutes past (the agenda asks whether to open it), is computed in the script and added to the hash as `scout-late`.
- **The flag is for a repeat only.** The first agenda in a conversation runs the script plain, because the earlier agenda is not in the new context; a Chief that restarted must not answer "unchanged" about something it cannot see. The skill says so.
- **`.docket/agenda/` is machine state**, ignored by git like `.docket/scout/`, per the rule that a skill keeps its state in `.docket/<skill>/`.

## Consequences

- An unchanged repeat costs one short script line and a copy of the last agenda, not about 3,500 tokens of input and a new reading of the lists.
- The agenda changes at midnight (the date is in the output), so a long-open Chief gets a full agenda each morning.
- `clarify` uses the same script without the flag, so it always sees everything.
- Spaces that have not upgraded keep the old script, which has no flag; `docket upgrade` replaces it.

## Considered options

- **A 15-minute timer with a `fresh` override.** Rejected: it hides a capture made a minute ago, and every user would need the override.
- **Cache the rendered agenda text.** Not done: the script cannot know what Chief wrote, and the one-line answer is enough.
- **Print only what changed.** Possible later; the whole output is already small after a change, and a diff would need the old text kept.
