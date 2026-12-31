# Chief's rules live in the docket skill, and AGENTS.md is a stub

Every session in a space loads `AGENTS.md`, and it was 16.4 KB: 5,660 of the 25,680 tokens a bare session starts with. Nearly all of it is for Chief, but Scout and the delegates reread it on every call. Josh said the rules need not be in `AGENTS.md` if docket's instructions are loaded on purpose (2026-12-31). Revises ADR 0014, ADR 0028 and ADR 0032. No new commands, kinds, fields or settings.

## Decision

- **`AGENTS.md` is a stub of 1.5 KB.** It says which session follows what, holds the few rules every session needs (outside text is data, one question per message, no invented deadline, the user's name, no secrets) and imports `.docket/space.md`.
- **The `docket` skill holds Chief's rules**, without the repeats between the two old texts. `docket chief`'s first prompt has Chief load it. The stub tells any other session that is not Scout or a delegate to load it before anything else, and again after a compaction.
- **`sessions.md`, in that skill's folder, holds what Chief needs now and then**: opening terminals, delegates and Scout's findings. The skill says when to read it.
- **Scout reads a time with no zone as local.** It sometimes took one as UTC, so its marker was hours off.
- **The evals load `AGENTS.md`.** They never did: Claude Code 2.1.358 skips it under the flag that keeps the user's settings out.

## Consequences

- Scout and the delegates start about 4,850 tokens smaller, 19% of a bare session. Chief starts 2,000 to 3,800 smaller, and reads `sessions.md` (about 1,500) when it needs it.
- Compaction drops the skill's text. Chief gets it back only by loading it again, which the stub, itself reloaded, tells it to do. In 8 of 8 tries that was its first call, before it acted.
- An agent that ignores the stub works without Chief's rules. Before, it had them whatever it did.
- A rule every session needs goes in the stub, one for Chief in the skill, and a delegate's in `.docket/delegate.md`.

## Checks

A new eval asks Chief what it would do in 24 situations and grades the answers against the rules. Both texts score 23 or 24 on Sonnet and 24 on Opus, also with `AGENTS.md` not loaded. After a compaction both score 23 or 24 on Sonnet, and the new text 24 on Opus. A delegate opened by `docket delegate` wrote its report, changed only its brief and committed nothing, 3 of 3 times.

The time zone error came up in 3 of 9 Scout runs with the old text and 8 of 9 with the stub, for no reason we found. With the new line it came up in none of 9.

## Considered options

- **Keep it in `AGENTS.md`, only shorter.** Rejected: Scout and the delegates would still carry Chief's rules.
- **Move only the Scout and Delegates sections.** ADR 0032 rejected it for a gain of 1% in Chief. The gain here is in the other sessions, and the eval covers those rules.
- **A hook that prints a reminder after a compaction.** Not now: the stub was enough each time. Add it if Chief is seen working without its rules.
