# The manual is AGENTS.md; the space's own rules live in local.md

The space's manual was `CLAUDE.md`, which ties it to Claude Code, though `docket start` running `claude` may change. And `docket init --force` rewrites the manual (ADR 0012), so a rule added to it, such as which cmux skill opens a handoff, is lost from the folder at the next update and survives only in git history. Revises ADR 0011, ADR 0012 and ADR 0013: `init` writes `AGENTS.md` and `local.md` instead of `CLAUDE.md`; no new commands, kinds or fields.

## Decision

- `init` writes two files at the space root. Like every scaffold file, an existing one is kept.
  - `AGENTS.md`: the manual, written for any coding agent. It holds what ADR 0011 put in `CLAUDE.md` and ends with the import line `@local.md`.
  - `local.md`: a heading and one paragraph saying what belongs there.
- There is no `CLAUDE.md`. Claude Code reads `AGENTS.md` and expands its `@` imports (checked on Claude Code 2.1.346).
- `init --force` rewrites `AGENTS.md` and deletes a `CLAUDE.md` that git tracks; the old one stays in history. It never changes `local.md`; it writes and commits one only when the space lacks it, so a pending edit to it stays pending.
- The manual tells the main thread to record there what is particular to the space: rules the user sets, the tools and skills to use, corrections that should stick. It commits the change like any other. Facts about the user still go in `about-me.md`, and about a person in `people/`.
- The user's own skills (such as cmux launchers) go in `.claude/skills/<name>/` without the `docket` prefix, which `init --force` already leaves alone (ADR 0013); `local.md` says when to use them.
- `docket start`'s first prompt names `AGENTS.md` and `local.md`, so the main thread reads both even under an agent that loads neither.

## Consequences

- `AGENTS.md` is docket's to rewrite; `local.md` is the user's and the agent's. An existing space that edited `CLAUDE.md` moves those edits into `local.md` by hand after `init --force`, from `git show HEAD~1:CLAUDE.md`.
- An agent that reads `AGENTS.md` but does not expand `@` imports sees `@local.md` as a plain path; the manual names the file, so it can read it.
- `local.md` is a plain note to docket: it has no `kind`, and `commit` checks only its links.
- Still Claude-specific, and out of scope here: `start` runs `claude`, the skills live in `.claude/skills/`, and the actor is `claude`.

## Considered options

- **A `CLAUDE.md` stub that imports `AGENTS.md`.** Rejected: Claude Code reads `AGENTS.md` itself, and a second file would load the manual twice.
- **`CLAUDE.local.md`.** Rejected: Claude Code loads it on its own, many global gitignores exclude it, and it names one agent.
- **Merge the user's edits into the manual on `init --force`.** Rejected: a three-way merge of prose fails in ways the user must then sort out; a separate file never conflicts.
- **Put the rules in `about-me.md`.** Rejected: it describes the user; tool and workflow rules for one space are a different thing.
