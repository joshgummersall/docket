# The skills drop the docket- prefix

ADR 0013 named the workflow skills `docket-capture`, `docket-clarify` and so on, so they would not clash with the user's own skills and so `init --force` could find its own folders by prefix. Josh found the prefix tedious to type. Revises ADR 0013; no new commands, kinds or fields.

## Decision

- The workflows are `/agenda`, `/capture`, `/clarify`, `/decide`, `/scout`, `/today` and `/weekly-review`. The shared rules stay `docket`.
- The weekly review is `weekly-review`, not `review`: Claude Code's built-in `/code-review` has the alias `/review`, and an alias keeps running the built-in (code.claude.com/docs/en/skills, "Resolve skills that share a name").
- `init --force` knows docket's folders by name, not prefix: the names the binary ships, and the names it once shipped (`retiredSkills`, which starts with `docket-*`). It deletes and rewrites those and leaves every other folder in `.claude/skills/`. An older space's `docket-*` folders are removed and the removal is committed.
- When a skill is dropped from docket, its name goes in `retiredSkills`, so it still leaves the spaces that have it.

## Consequences

- A user skill with one of docket's names in a space's `.claude/skills/` is overwritten by `init --force`; the old version stays in git history, as edits to a docket skill always have. The manual lists the reserved names.
- The skills load only in sessions started in a space (ADR 0013), so their short names do not reach the user's other projects.
- Session names keep the space's name as a prefix (`docket-main`, `docket-scout`); only skill names change.

## Considered options

- **Keep the prefix and rely on the slash menu's matching.** Rejected: typing it was the friction Josh hit.
- **A shorter prefix (`dk-`).** Rejected: it keeps most of the typing and still needs the rule.
- **A plugin, for `docket:capture` names.** Rejected: a plugin's installed copy goes stale silently, the problem ADR 0013 fixed.
