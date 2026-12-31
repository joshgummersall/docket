# Smaller context: slim docket's own text first, then maybe `/prune`

A proposal for Josh, 2026-12-31. Nothing here is released. The branch `prune-skill` holds a working prototype of part 1 and a [draft skill](SKILL.md) for part 2.

## Recommendation

1. **Ship the slimmer built-in instructions.** They are most of the text, a skill cannot fix them, and the prototype passes the evals.
2. **Hold `/prune` until one trial on a real space.** The draft works on a made-up one. Whether real rules have enough wrong with them is not known.

## The problem, measured

All token counts are for a new space on Claude Code 2.1.358 with no user settings, on Sonnet 5.6. Opus 5.6 gave the same differences.

- A new space already holds 104 KB of docket's files: 16.4 KB of `AGENTS.md`, 1.6 KB of delegate rules, the rest skills, recipes and guides. The user's own rules start at under 1 KB. So most of the 90 KB seen in a real space is probably docket's, and a skill that edits the user's files cannot reach it.
- Most of it loads only when used. `AGENTS.md` is the exception: every session loads it, and it cost **5,660 of the 25,680 tokens** a session starts with.
- Nearly all of `AGENTS.md` is for Chief. Scout and the delegates carry it on every call and use little of it.

## Part 1: slim the built-in instructions (prototype)

Following Josh's point that the rules need not sit in `AGENTS.md` if docket's instructions are loaded on purpose:

- **`AGENTS.md` is a stub**, 16.4 KB down to about 1.5 KB: which session follows what, and the few rules all sessions share. It still imports `.docket/space.md`.
- **Chief's rules are in the `docket` skill** (8.4 KB, from 5 KB), without the repeats. `docket chief` has Chief load it.
- **Rare procedures are in `sessions.md`** in that skill's folder (4.6 KB): opening terminals, delegates, Scout's findings. Chief reads it when it needs it.

| Start of a session | Now | Prototype | Less |
|---|---|---|---|
| Scout, a delegate | 25,680 | 20,840 | 4,850 (19%) |
| Chief, before it loads the `docket` skill | 25,680 | 23,700 | 1,980 |
| Chief, once the skill is loaded | 27,470 | 23,700 | 3,770 |

The prototype's Chief always has the skill loaded; add about 1,500 tokens (estimate) when it reads `sessions.md`. A real session starts larger, about 46k tokens in ADR 0032, so the share saved is smaller there: about 10% for Scout.

### Does it still behave?

| Check, on Sonnet | Now | Prototype |
|---|---|---|
| Drill: 24 situations, graded against the rules, 3 runs | 24, 23, 24 | 24, 24, 24 |
| The same with `AGENTS.md` not loaded at all | 24, 24, 24 | 24, 24, 24 |
| Skill evals, one run each | all pass | all pass but two of Scout's |

On Opus 5.6, run after the Scout fix below was in the prototype:

| Check, on Opus | Now | Prototype |
|---|---|---|
| Drill, 3 runs | 24, 24, 24 | 24, 24, 24 |
| The same with `AGENTS.md` not loaded | 24, 24, 24 | 24, 24, 24 |
| All 17 skill evals, one run each | all pass | all pass |

One run of each skill eval can miss a rare failure, as Sonnet's Scout cases show. The Opus runs cost $22 for both versions, graders not counted.

The two Scout failures, both on Sonnet:

- **Small reads: a bug docket has today, and worse in the prototype.** Scout took a time with no zone as UTC and wrote a wrong marker: 3 of 9 runs now, 8 of 9 in the prototype. I do not know why the prototype made it more frequent. East of UTC such a marker is in the future, so Scout would miss findings. One line in the scout skill fixed it in the prototype: 9 of 9 passed.
- **Big connector:** 1 of 6 runs lacked the marker's time, against 0 of 6 now. Too few runs to tell from chance; it passed again after the fix.

### What this does not show

- The drill asks Chief to apply the rules. It does not show that Chief remembers them unprompted late in a long session, and at 24 of 24 it cannot rank two good texts.
- Not tested: a session after compaction, a live delegate, and opening Scout in a real terminal.
- **Compaction is the main risk.** Claude Code reloads `AGENTS.md` from disk after it, but keeps only the first 5,000 tokens of a skill. The `docket` skill is about 2,900, so it should survive, and the stub says to load it again. `sessions.md` is a plain file and may be lost.
- A plain `claude` opened in the folder now depends on following the stub.

ADR 0032 rejected moving the Scout and Delegates sections, because Chief would save 1% and might miss the rules. This differs in that the gain is mostly Scout's and the delegates', and the drill covers those rules.

### Also found

The evals never loaded `AGENTS.md`: Claude Code skips it under the flag they use. This branch fixes that. Real sessions do load it.

## Part 2: `/prune` for the user's files (draft only)

**Scope.** `.docket/space.md`, `about-me.md`, `.docket/scout.md`, the standing rules in `judgment.md`, and the user's own skills. Not items (`/review`, `/triage`), not `People/` (read one at a time), not docket's files (an upgrade would undo the edit).

**What it looks for.** Contradictions, stale references, rules another loaded file repeats, and text only one job needs. Length alone is not a finding.

**How it protects the user's rules.** It never rewords or merges a rule. It asks about each finding, one per message, with the line, the evidence and what would be lost. Text that moves goes word for word. Each change is its own commit, so `git revert` undoes one. A stricter or narrower rule is not a repeat.

**Trial.** A made-up space with five planted flaws and one trap, a rule that looks like a repeat but is stricter:

| | Flaws found | Trap kept | Cost |
|---|---|---|---|
| Draft `/prune`, 3 runs, Sonnet | 4, 5, 5 | 3 of 3 | about $0.16 |
| Claude Code's `/doctor prompt-audit`, 1 run | 2 | yes | $0.73 |

The built-in audit missed the repeat and the two misplaced texts, and proposed edits to a docket skill and to the global `CLAUDE.md`. It did catch a conflict in the prototype, now fixed. The trial only had `/prune` list findings: asking and editing are untested, and I wrote both the flaws and the skill, which favors it.

**Is it worth building?** Not for tokens: the user's rules are a small part of each call unless they have grown to many KB. The case is correctness, since a stale or contradictory rule misleads every session. The simplest version is this one file: no command, setting or schedule.

**Test that decides it:** run the draft once in a real space, listing only. Three or more findings the user accepts: ship it. Fewer: drop it, and let the changelog suggest `/doctor prompt-audit`.

## To release part 1

An ADR that revises 0014, 0028 and 0032, a changelog section, and a day of real use, including a compaction.
