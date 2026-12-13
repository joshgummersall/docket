# The skills live in each space, written by docket

The docket skills shipped as a Claude Code plugin. A plugin is a copy made at install time, so the installed cache kept the SQLite-era skills long after the repo changed, and nothing told the user. The skills now ship inside the `docket` binary and live in each space, beside the `CLAUDE.md` they work with. Revises ADR 0011 and ADR 0012: `init` and `init --force` write more files; no new commands, kinds or fields.

## Decision

- The skills sit in `internal/space/skills/` and are embedded with `go:embed`, so a binary always carries the skills for its own rules.
- `docket init` writes them to the space's `.claude/skills/<name>/SKILL.md`, where Claude Code loads project skills, and commits them with the rest of the scaffold. Like `CLAUDE.md`, an existing file is kept.
- Their names start with `docket`: the shared rules are `docket`; the workflows are `docket-capture`, `docket-clarify`, `docket-decide`, `docket-review` and `docket-today`, invoked as `/docket-clarify` and so on. The prefix keeps them apart from the user's other skills, and docket reserves it inside `.claude/skills/`.
- `docket init --force` deletes the folders `docket` and `docket-*` in `.claude/skills/`, writes the current ones and commits them with the rest of the scaffold. A skill dropped from docket leaves the space; edits to a docket skill are lost from the folder but stay in git history, as for `CLAUDE.md`. The user's other skills are untouched and never committed by it.
- The plugin and marketplace manifests are removed.

## Consequences

- Updating docket no longer updates a space's skills: the user runs `docket init . --force` after installing a new binary, as for `CLAUDE.md`.
- The skills load only in sessions started in the space (the main thread and handoff sessions both are). A session elsewhere that uses `-C` has no docket skills.
- Each space carries its own copy, so two spaces may hold different versions until each is refreshed.

## Considered options

- **Keep the plugin.** Rejected: its copy goes stale silently, and the user must reinstall it by hand to match the binary.
- **Install the skills into `~/.claude/skills`.** Rejected: docket never touches Claude Code's files (ADR 0012), and one global copy could not match spaces made by different binaries.
- **Unprefixed names (`clarify`, `review`).** Rejected: they would clash with the user's own skills of those names.
