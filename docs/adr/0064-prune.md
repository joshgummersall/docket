# /prune checks the user's own rules

Josh asked for a skill that reads a space's context files and improves them (2026-12-31). Rules pile up in `.docket/space.md` as the user corrects Chief, and nothing takes them out: some name a skill that is gone, some repeat docket, some contradict each other. One new skill, `prune`; no commands, kinds, fields or settings.

## Decision

- **It changes only the user's files**: `.docket/space.md`, `.docket/scout.md`, `about-me.md`, each `judgment.md`, and the user's own skills and agents. `docket upgrade` rewrites docket's, so too much text there is fixed here, in the repo (ADR 0063).
- **It looks for four things**: contradictions, stale names, repeats, and text for one job in a file every session loads. Length alone is not a finding.
- **It never rewords a rule to shorten it, and never merges two.** Text that moves goes word for word. The one edit inside a line replaces a stale part, shown before and after.
- **It asks about one finding at a time**, with the evidence and what would be lost. Each yes is one commit, so `git revert` undoes it alone.
- **It asks only about what it would change itself**, and lists the rest as kept. A rule that is stricter than docket's, or differs on purpose, is kept.
- **Asked only for a list, it changes nothing.**
- It runs when the user asks. Nothing suggests it.

## Evidence

Chief ran early drafts on two real spaces. The user accepted 6 of 6 findings in one and 16 of 23 in the other, about 0.7 KB and 2.9 KB. In the second, all 10 findings of high or medium-high confidence were accepted, and all 7 refused were lower, so the skill asks only about what it would change itself. The answers matched the model's suggestions almost every time, so they are not an independent check.

## Consequences

- The gain is mostly correct rules. Tokens count where the rules have grown: the second space's `space.md` was 14.6 KB, nearly what `AGENTS.md` was.
- A user's own skill named `prune` stops the upgrade until it is renamed (ADR 0052).
- The skill lists docket's skills, so that it can tell the user's. A test keeps the list true.

## Considered options

- **Claude Code's `/doctor prompt-audit`.** It finds contradictions and dead references. In a made-up space it found 2 of 5 planted flaws, for $0.73 against $0.16, and proposed edits to docket's skills and the user's global file.
- **The decision cards page** (ADR 0046). Not now: a finding often needs a word of dialog, such as a new target for a dead name. Look again if lists of 20 become common.
- **A part of `/review`.** Rejected: a review is about commitments and runs often; rules change slowly.
