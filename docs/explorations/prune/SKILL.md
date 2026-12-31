---
name: prune
description: "Check the space's own rules for lines that are stale, repeated, contradictory or in the wrong file, and fix the ones the user approves. Use when the user asks to prune, tidy or shorten their rules or context files. Not for items; use /review or /triage."
---

The files you may change are the user's: `.docket/space.md`, `.docket/scout.md`, `about-me.md`, the standing rules in `.docket/*/judgment.md`, and the user's own skills and agents in `.claude/`. `docket upgrade` rewrites `AGENTS.md`, `.docket/delegate.md` and docket's skills, so read those only to compare. Load the `docket` skill if it is not loaded.

## 1. Read

In one step, print the size of each file above and read `AGENTS.md`, `.docket/space.md` and `about-me.md`. Read the others only when the user names them or `.docket/space.md` is clean. Commit or ask about uncommitted changes first.

## 2. Find

Give each finding the exact line, its file, and the evidence. Without evidence there is no finding; a line that is only long or awkward is not one.

- **Stale**: names a file, skill, command, person or session that no longer exists. Check with `ls`, `docket --help` or a search.
- **Contradiction**: two rules cannot both be followed. `git blame` says which is newer. That is evidence, not the answer.
- **Repeated**: another file that the same sessions load says the same thing. Quote both lines. A line that is narrower, stricter or an exception is not a repeat: keep it.
- **Wrong place**: text only one job needs, in a file every session loads. It moves whole, word for word, to where that job reads it (a skill, a note, `People/<name>.md`), and one line that says when to read it stays.

Never reword a rule to make it shorter, and never merge two rules into one.

## 3. Ask, then change

Say in one line how many findings there are and what they would save. Then ask about one finding per message: the line, the evidence, what you suggest, and what would be lost. Start with contradictions, then stale lines, wrong place, repeats.

After each yes, make that one change and `docket commit "<why, in the user's words>" --actor agent`, so `git revert` undoes it alone. After a no, leave the line and go on.

Done when every finding has an answer or the user stops. Report what changed, with the hashes, and the size before and after.
