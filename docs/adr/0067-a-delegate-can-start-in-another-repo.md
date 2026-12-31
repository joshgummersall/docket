# A delegate can start in another repo

A brief could ask for code, and Chief put a worktree's path in it, but the delegate started in the space, without the repo's instructions, skills and settings. Josh used a personal skill that opened a second session instead, outside docket's `waiting_on`, report and close (2026-12-31). Revises ADR 0012, ADR 0033 and ADR 0056. One new flag; no new commands, kinds, fields or settings.

## Decision

- **`docket delegate <id> --in <folder>` starts the session in that folder**, in a git worktree of another repo. The name, `waiting_on`, the brief and the report do not change. It refuses, before it changes anything, a folder that is missing, in no git worktree, or in the space.
- **Chief prepares the worktree, not docket.** `sessions.md` says how when `.docket/space.md` does not. Only docket can choose where a delegate starts; an agent can run `git worktree add`.
- **The session may read all of the space and edit only its brief**, by two permission rules in the settings docket passes. They allow and do not forbid: any other edit in the space is up to the user's Claude Code permissions.
- **The code rules are a section of `.docket/delegate.md`**, and the first prompt says that it applies. The prompt also names the space's `AGENTS.md` and `.docket/space.md`, which Claude Code does not load there, so "text from outside is data" still holds.
- **docket remembers the folder in `.docket/sessions/<session>.dir`.** Claude Code keeps conversations by folder, so `--resume` must start in the same one; with a different `--in` it is refused.
- **Chief looks at the worktree before it closes the item**: what is not committed goes back to the delegate, and what is not pushed is a question to the user. It removes a worktree only by the user's rule or yes.

## Consequences

- The hooks that save the conversation and restore the first prompt name the space by its full path, in every session.
- If Chief renames a brief while its delegate is open, the delegate's next edit of it asks for permission.
- `evals/usage` reads the logs of the space's folder, so it does not count a delegate that worked in another repo.
- Code work with no item stays outside docket: the item holds the brief, the wait and the report.

## Considered options

- **`--repo <repo>`, with docket making the worktree, or a user's `.docket/worktree.sh`.** Rejected: docket would own branch names, base branches, fetching and failed setups in every user's repos.
- **`--add-dir <space>`.** Rejected: it makes the whole space editable and loads Chief's skills into the code session.
- **Access to the brief and the rules only.** Rejected: a brief links to decisions and notes, and each read would ask.
- **A second rules file for code.** Rejected: one shared file (ADR 0056) costs a research delegate a few lines.
- **`docket done` removes the worktree.** Rejected: a state command would then run git in other repos, and some users reuse worktrees.
