# Terminals carry the session name

Chief gave each terminal a short title of its own choice, such as "Weekly digest", so Josh could not match a tab to the session, delegate or item docket refers to (2026-12-31). Revises ADR 0057. No new commands, kinds, fields or settings.

## Decision

- **docket's `terminal.sh open` takes a session name and a command, and no title.** It passes the session name to the user's `.docket/terminal.sh` as the title. That file keeps its four verbs and does not change, so an upgraded space gets the new titles with no local edit.
- **Scout's title stays `Scout`.** A user's script may look for that title, for example to open Scout in a split.
- **A title given before `docket` is dropped**, since a user's own rules may still show the old call.

## Considered options

- **Tell Chief to use the session name as the title.** Rejected: it is the same value twice, and a model can still choose another.
- **Set the title from inside the terminal, with an escape sequence.** Rejected: in Rex the tab's label wins over it.
