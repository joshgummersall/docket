# Smaller context: slim docket's own text, and ship `/prune`

A proposal for Josh, 2026-12-31. Nothing here is released. The branch `prune-skill` holds a working prototype of part 1 and the [skill](../../../internal/space/skills/prune/SKILL.md) of part 2.

## Recommendation

1. **Ship the slimmer built-in instructions.** They are most of the text, a skill cannot fix them, and the prototype passes the evals.
2. **Ship `/prune` too, as one file.** In a trial on a real space, Josh accepted 6 of 6 findings. In a second, larger space the user accepted 16 of 23. The main value is correct rules. Tokens count too where the rules have grown.

## The problem, measured

All token counts are for a new space on Claude Code 2.1.358 with no user settings, on Sonnet 5.6. Opus 5.6 gave the same differences.

- A new space already holds 104 KB of docket's files: 16.4 KB of `AGENTS.md`, 1.6 KB of delegate rules, the rest skills, recipes and guides. The user's own rules start at under 1 KB, but they grow: in the second trial space they are 41.9 KB, 14.6 KB of it in `space.md`, which every session loads. So docket's text is the larger part in both cases, and in a grown space `space.md` costs nearly as much per session as `AGENTS.md`.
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

**Scope.** `.docket/space.md`, `about-me.md`, `.docket/scout.md`, the standing rules in `judgment.md`, and the user's own skills. Not items (`/review`, `/triage`), not `People/` (read one at a time), not scripts, not docket's files (an upgrade would undo the edit).

**What it looks for.** Contradictions, stale references, rules another loaded file repeats, and text only one job needs. Length alone is not a finding.

**How it protects the user's rules.** It never rewords a rule to shorten it, and never merges two. The one edit inside a line replaces a stale part, shown before and after. It asks about each finding, one per message, with the line, the evidence and what would be lost. Text that moves goes word for word. Each change is its own commit, so `git revert` undoes one. A stricter or narrower rule, or one that overrides docket's on purpose, stays.

**First trial.** A made-up space with five planted flaws and one trap, a rule that looks like a repeat but is stricter:

| | Flaws found | Trap kept | Cost |
|---|---|---|---|
| Draft `/prune`, 3 runs, Sonnet | 4, 5, 5 | 3 of 3 | about $0.16 |
| Claude Code's `/doctor prompt-audit`, 1 run | 2 | yes | $0.73 |

The built-in audit missed the repeat and the two misplaced texts, and proposed edits to a docket skill and to the global `CLAUDE.md`. It did catch a conflict in the prototype, now fixed. The trial only had `/prune` list findings: asking and editing are untested, and I wrote both the flaws and the skill, which favors it.

**Trial on a real space** (run by Chief, list only, one Sonnet 5.6 subagent, 107 seconds, about 117,000 subagent tokens):

- Six findings: three stale (one of high confidence, two low to moderate) and three repeats (all high). No contradiction, and nothing counted as in the wrong place.
- Josh accepted all six, two of them repeats that Chief had advised keeping. Each was applied in its own commit.
- They came to about 700 bytes, 1.6% of the user's files and `AGENTS.md` together.

The trial showed gaps, and the draft now covers them:

| Gap | Now |
|---|---|
| Files other than `space.md` might never be read | It reads all the user's files in one go; past about 40 KB a subagent does |
| Does a file read on demand count for "repeated"? | Only files the same session has loaded, or the same file twice |
| No move for a line with one stale part | Replace only that part, shown before and after |
| A dead name lived on in another file | All mentions are one finding, and it searches again after the change |
| A dead name may need a new target | It asks, and does not guess |
| An override of a docket rule looks like a contradiction | It stays, and is listed under "kept" |
| Scripts were not named out of scope | They are |
| A list-only run still asked about uncommitted changes | That check comes only before a change |

Retest on a new made-up space with these cases planted: 3 of 3 runs on Sonnet found all three flaws, joined the dead name across two files and kept both overrides, at about $0.18 a run.

**Second real space** (run by Chief, list only, Sonnet 5.6, with the draft from before these fixes): 23 findings in 41.9 KB of user files.

| Kind | Found | Accepted |
|---|---|---|
| Repeated | 10 | 8 |
| Wrong place | 7 | 4 |
| Stale | 4 | 2 |
| Contradiction | 2 | 2 |
| **All** | **23** | **16** |

- About 14 more were considered and kept. Three of the 23 had low or medium-low confidence.
- The accepted ones save about 2.9 KB: 1.7 KB moved out of a file every session loads (roughly 600 tokens a session, an estimate) and 1.2 KB removed. No file was changed in the trial.
- **Confidence sorted them.** All 10 findings of high or medium-high confidence were accepted. All 7 rejected ones were medium or lower: two notes kept as history, three moves that saved little or served two jobs, and two repeats worth keeping.
- **The answers are not an independent check.** Each card showed the model's suggestion, and every answer matched it. In the first trial the user did overrule two suggestions.

It showed more gaps. Already covered by the first fixes: which files to read, and replacing a stale part of a line. Covered now:

| Gap | Now |
|---|---|
| Telling the user's skills from docket's | The skill lists docket's |
| Is a block of related lines one finding? | A finding is one change the user can answer with yes or no |
| Which copy of a repeat to remove | The user's when the other is docket's, else the one fewer sessions load |
| A subagent needs its own copy | Not a finding |
| Wrong place with no good home, or two jobs, or no real saving | Not a finding |
| Global instruction files | Never changed, and a rule that repeats one stays |
| Findings the model itself would not act on | Not asked: they go in a short "kept" list |
| Notes that record history | Not stale |

Retest with these cases planted: 3 of 3 Sonnet runs found all four flaws, raised nothing else, and kept the history note and the copy a subagent needs, at about $0.18 a run.

**Is it worth building?** Yes. The bar set before the first trial was three accepted findings; the two spaces gave 6 and 16. A stale or doubled rule misleads every session, which is the main reason to ship. Against it: the user agreed with nearly every suggestion, which may be trust in it, the findings may be a backlog that does not return, and in a small space a run uses far more tokens than it soon saves. The simplest version is this one file: no command, setting or schedule.

**Not tested:** the revised steps for asking and changing, the skill on Opus, and the revised draft on a real space.

## Release checks (2026-12-31)

Josh agreed to prepare both parts. They are 0.36.0, in [ADR 0063](../../adr/0063-chiefs-rules-live-in-the-docket-skill.md) and [ADR 0064](../../adr/0064-prune.md), which now hold the decisions. Where they differ from the text above, they win.

- **Compaction drops the `docket` skill's text entirely**, not all but 5,000 tokens as above. Chief loaded it again as its first call in 8 of 8 tries, and scored 23 or 24 of 24 on the drill after it, as with the old text.
- **A live delegate** opened by `docket delegate` wrote its report, changed only its brief and committed nothing: 4 of 4 times, one on Opus.
- **`/prune` with changes**: one commit a finding, moved text word for word, no rule lost, on Sonnet and Opus. The first runs failed on checks that were too literal, not on what Chief did.
- **An upgrade from 0.35.1** keeps the user's rules, and stops when the user has a skill named `prune`.
- **Not tested:** a day of real use.
