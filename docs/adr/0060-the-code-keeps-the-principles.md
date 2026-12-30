# docket keeps its own principles in six more places

Josh asked what in the code or the design does not fit `docs/principles.md` (2026-12-30), and wanted each mismatch fixed. The first five were seen in a throwaway space or in a skill's text, the sixth in a Claude Code session. Revises ADR 0011, ADR 0014 and ADR 0028, and applies ADR 0052 to the manual. One new flag, `docket init --force`; no new commands, kinds, fields or settings.

## Decision

- **`docket upgrade` removes `CLAUDE.md` only when docket wrote it**, and refuses, as `docket init` does, when `AGENTS.md` is the user's. docket wrote a file when it has the heading "# This docket space", now or in a version git keeps. Every manual docket wrote has started with it.
- **`docket init` refuses a folder that holds text that looks like a secret**, before it writes anything, since its first commit takes every file. `--force` commits it.
- **A reason is checked like a file.** git keeps a commit message as long as a file.
- **The secret check comes before any change**, in `docket commit` and in the state commands. `commit` used to assign IDs first, and `done` would have moved the file first.
- **`/clarify` asks before every deletion**, with all the plain junk in one question. git ignores PDFs and images, so it cannot bring one back.
- **Chief gives a subagent the rules on outside text and on changing nothing.** In Claude Code 2.1.358 an `Explore` subagent does not get `AGENTS.md`; a general one does.

## Consequences

- A user with an `AGENTS.md` of their own must rename it before `docket init`. It used to succeed, and left a space without docket's manual until an upgrade replaced their file.
- A `CLAUDE.md` of the user's stays beside docket's `AGENTS.md`. We have not checked how Claude Code loads the two together; Chief's first prompt has it read `AGENTS.md` either way.
- A user's `AGENTS.md` that an earlier upgrade replaced counts as docket's now. Their text is in git.
- `/clarify` asks one more question when the inbox holds junk.

## Considered options

- **Tell docket's file by its last commit, as for skills.** Rejected: `init` commits the user's `CLAUDE.md` in docket's own commit.
- **Merge the user's `AGENTS.md` into `.docket/space.md`.** Rejected as in ADR 0014: a merge of prose fails in ways the user must sort out.
- **Move junk to `_archive/` instead of asking.** Rejected: it fills the archive with files nobody wants, and the principle is to ask.
