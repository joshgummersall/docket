# docket ships recipes for common sources

Josh's personal space reads Reminders, Apple Notes, Calendar, Mail and Antinote through Scout. Each source took several sessions to get right: read-only database paths, a settling window, markers, late sync, and what to leave in its own app (2026-12-18). Josh asked whether these should become defaults. They cannot: each one names Josh's lists, calendars, folders, family and a store file whose name differs on every Mac, and each one reads a private Apple schema that can change with macOS. Revises ADR 0021. No new commands, kinds or fields.

## Decision

- **A recipe is a guide for adding one source**, kept in `.claude/skills/scout/sources/<source>.md`. `docket init` writes the recipes with the skills and `docket upgrade` refreshes them. They are not sources: `.docket/scout.md` still starts with none.
- **Chief uses a recipe when the user asks to watch a source it covers.** It finds what differs on this Mac, asks the user one question at a time for what is theirs (which lists, which calendars to skip, what is shared), runs the query once to check that the schema still matches, then writes the `### <name>` section into `.docket/scout.md` and commits.
- **A recipe holds the method, not Josh's values**: the query with placeholders, how to fill each one, what counts as actionable, and what stays in the source's own app.
- **`AGENTS.md` names the folder** in its Scout section, beside the rule that Chief edits `.docket/scout.md`.
- The first recipes are Apple Reminders, Apple Notes, Calendar and Mail, and Antinote.

## Consequences

- A section written from a recipe belongs to the user. `docket upgrade` refreshes the recipe and never the section, so a fix to a recipe reaches a space only when Chief writes the source again.
- When macOS changes a schema, the query in `.docket/scout.md` fails, and the agenda shows the error from Scout's heartbeat. The recipe's check finds the same break before a source is added.
- These sources need Full Disk Access for the terminal that runs Scout. The recipe says so, so the first pass does not fail without a reason.
- Recipes cover macOS apps only. Sources that a session reads through its own tools (Slack, Gmail, Jira) need no recipe.

## Considered options

- **Make the sources defaults.** Rejected: they name one person's lists and files, and they would fail on another Mac.
- **Commented examples in the `.docket/scout.md` template.** Rejected: a recipe is a page long, the template would bury the user's own sources, and `upgrade` never changes that file, so a fixed query would never arrive.
- **A command that writes a source.** Rejected: writing a file is an edit the agent can make (AGENTS.md: a command only where a rule or date logic lives).
