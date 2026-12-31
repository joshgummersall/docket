# Session names use colons

Josh prefers names whose parts are separated by colons, starting with docket (2026-12-30). A space's own name often has hyphens, so in `personal-docket-delegate-x8w5` it is not clear where the name ends. Revises ADR 0023. No new commands, kinds, fields or settings.

docket 0.35.0 had the space's name first, `<name>:docket:chief`, for less than an hour; 0.35.1 has the order below.

## Decision

| Role | Session |
|---|---|
| Chief | `docket:<name>:chief` |
| Scout | `docket:<name>:scout` |
| Delegate | `docket:<name>:delegate:<id>` |

- **`name` in `.docket/config.toml` still has no colon**, so the parts can always be told apart.
- **A session's files keep their names**: `.docket/sessions/<name>-chief.json` and the rest. `--resume` then finds the conversation, the model and the terminal from before the change, and no file name has a colon, which some disks and sync services refuse.
- **An item delegated earlier keeps its session's old name** in `waiting_on`, and docket still knows it as delegated.

## Consequences

- An open Chief or Scout keeps its old name until it is opened again with `--resume`. Until then the other does not find it under the new name.
- A space named `personal-docket` gets `docket:personal-docket:chief`. The user may shorten the name to `personal` when no delegate is open, since a delegate's name and files start with it.

## Considered options

- **Rename the files too.** Rejected: every space would need a migration, for names nobody reads.
- **Rename open delegates in the upgrade.** Rejected: the running session would still have the old name, so messages to the new one would not arrive.
- **Drop `-docket` from the end of a space's name.** Left to the user: the name is theirs.
