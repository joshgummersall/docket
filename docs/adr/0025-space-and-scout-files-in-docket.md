# space.md and scout.md live in .docket/

`local.md` held the space's own rules and `scout.md` Scout's sources, both at the space's root. Josh wanted consistent names, and docket's setup in one folder apart from his own content (2026-12-15). Revises ADR 0014 and ADR 0021; no new commands, kinds or fields.

## Decision

- `local.md` becomes `.docket/space.md`, and "local rules" become **Space rules**. `AGENTS.md` imports `@.docket/space.md`.
- `scout.md` becomes `.docket/scout.md`, beside Scout's state in `.docket/scout/`, which git ignores.
- `AGENTS.md` stays at the root, where agents look for it. `about-me.md` and `people/` stay too: they are the user's context, not docket's setup.
- `docket init --force` moves an older space's files and commits the move. Text the user has not committed moves with the file and stays uncommitted. If a file is in both places it changes nothing and says so.
- `init --force` no longer commits all of `.docket/`, only `config.toml`, so pending edits to the two files stay pending. It unstages what the user had staged, then commits the index; no content is lost, and docket's own commits stage everything anyway.

## Consequences

- Finder hides `.docket/`. The user mostly changes these files by telling Chief.
- docket does not look for tracked files or check `[k3f9]` links in hidden folders, so a broken link in either file is no longer caught. They hold rules and sources, not items.
- Chief and Scout sessions that were open during the upgrade look for the old paths until they restart.

## Considered options

- **`chief.md` for the rules.** Rejected: `AGENTS.md` imports them, so Scout and delegates load them too.
- **Keep both at the root.** Rejected by Josh: they are docket's setup, not his content.
- **Read the old paths as a fallback.** Rejected: two places for one file invite disagreement, and `init --force` already runs at each upgrade.
