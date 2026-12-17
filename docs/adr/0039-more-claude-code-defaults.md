# Three more Claude Code defaults

After focus view (ADR 0038), Josh asked which other Claude Code settings make sense for docket, and took all three proposed (2026-12-16). Revises ADR 0020 and ADR 0030. No new commands, kinds or fields.

## Decision

`docket init` and `docket upgrade` also add these to the space's `.claude/settings.json`, each only when the file does not set it:

- **`"autoMemoryEnabled": false`.** Claude's own memory is a second store, outside the space and its git history. What it would hold belongs in `.docket/space.md`, `about-me.md` and `people/`.
- **`"respectGitignore": false`.** git ignores PDFs, scans and office files (ADR 0011), so the `@` file picker hid the reference files a user wants to name.
- **`"includeGitInstructions": false`.** Claude Code's commit and pull request instructions compete with `docket commit`, and every session carries them.

## Consequences

- Sessions here no longer read memory saved for the space. The changelog has Chief move anything worth keeping.
- The `@` picker also shows Scout's working files.
- Sessions no longer start with a git status snapshot. `docket commit` and the state commands still find pending changes.

## Considered options

- **Model, effort, notifications and permissions.** Left to each user, as compaction is (ADR 0030): the right value depends on the person, not on docket.
