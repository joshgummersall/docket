# init turns off Claude Code's diffs for Bash commands

`docket done`, `drop` and the other state commands move files into `_archive/`. After each one, Claude Code showed the move as a full delete diff and a full create diff. The user set `"bashEditDiffEnabled": false` in their space's `.claude/settings.json`, and the diffs stopped. They asked for it as a default. Revises ADR 0011 and ADR 0013: `init` writes one more file; no new commands, kinds or fields.

## Decision

- `docket init` and `init --force` add `"bashEditDiffEnabled": false` to the space's `.claude/settings.json`, and create the file if it is missing.
- The file is the user's, like `.docket/config.toml`: init adds the key at the top and keeps the rest of the text. It leaves a file that already sets the key, with any value, and a file that is not a JSON object. `init --force` commits the file only when it adds the key.
- ADR 0012 keeps docket out of Claude Code's own files (`~/.claude`). The space's `.claude/` folder is the space's, as for the skills (ADR 0013).

## Consequences

- The setting needs Claude Code v2.1.269 or later; older versions ignore it.
- It hides only diffs from Bash commands. Edit and Write diffs still show, and `/diff` still works.
- PostToolUse hooks on Bash no longer receive `bashEditDiff`.
- To see the diffs again, the user sets the key to `true`; init keeps that value.

## Considered options

- **Leave it to each user.** Rejected: every space shows the noise, and the fix is the same each time.
- **Overwrite the file.** Rejected: it would drop the user's permissions and other settings.
- **Rewrite the file from parsed JSON.** Rejected: Go sorts the keys and drops the user's layout; adding one line keeps both.
