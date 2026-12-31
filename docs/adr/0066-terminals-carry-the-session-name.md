# Terminals carry the session name

Chief gave each terminal a short title of its own choice, such as "Weekly digest", so Josh could not match a tab to the session, delegate or item docket refers to (2026-12-31). Revises ADR 0057. No new commands, kinds, fields or settings.

## Decision

- **docket's `terminal.sh open` takes a session name and a command, and no title.** It passes the session name to the user's `.docket/terminal.sh` as the title. That file keeps its four verbs and does not change, so an upgraded space gets the new titles with no local edit.
- **Scout's title is its session name too**, with no exception (Josh, 2026-12-31).
- **A title given before `docket` is dropped**, since a user's own rules may still show the old call.

## Consequences

- A `.docket/terminal.sh` that opens a split when the title is `Scout` opens a tab instead, until its user makes it match a title that ends in `:scout`. The changelog gives the edit.

## Considered options

- **Keep the title `Scout` where the user's script contains that word.** Rejected by Josh: the script's one title argument picks the split and is the label, so that Scout would not have its session name.

- **Tell Chief to use the session name as the title.** Rejected: it is the same value twice, and a model can still choose another.
- **Set the title from inside the terminal, with an escape sequence.** Rejected: in Rex the tab's label wins over it.
