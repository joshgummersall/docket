# Spaces open in focus view

Claude Code's focus view shows only the last prompt, a one-line summary of the tool calls, and the final response. Josh asked for it as docket's default (2026-12-16): the user talks to Chief about commitments, and the commands and file edits between are noise. Revises ADR 0020 and ADR 0030. No new commands, kinds or fields.

## Decision

- **`docket init` and `docket upgrade` add `"viewMode": "focus"`** to the space's `.claude/settings.json`, by the rule of ADR 0020: only when the key is missing, and the rest of the file stays. Each key is added on its own, so a file that sets one still gains the other.
- **docket does not set `tui`.** Focus view needs Claude Code's fullscreen renderer, which changes how the terminal scrolls and selects. Claude Code picks the renderer, and that stays the user's choice.
- **The manual says to put what the user must see in the last message of a turn**, since focus view hides the messages before it.

## Consequences

- The setting covers every session in the space: Chief, Scout and delegates.
- `viewMode` overrides the choice `/focus` saves, so each session here starts in focus view. `/focus` still switches the open session.
- To turn it off, the user sets `viewMode` to `"default"`. Removing the key does not last: the next upgrade adds it again.

## Considered options

- **Set it only for the sessions docket opens, with `--settings`.** Rejected: the user could not change it in the space's own file.
- **Leave it to `/focus`.** Rejected: that choice covers every project, not only docket.
