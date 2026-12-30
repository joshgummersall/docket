# Scripts hold what only a program needs

Josh asked what else could leave `.docket/space.md` and `.docket/scout.md`, as the cards port did, and that docket ship it so every user gets it (2026-12-30). In his space, Scout wrote about 2,300 tokens of SQL on each pass, the same queries each time. The commands for his terminal, 1.2 kB, loaded in every session, though only Chief uses them, and Chief once closed its own pane by a wrong ID. Revises ADR 0021, ADR 0036, ADR 0044 and ADR 0045. No new commands, kinds or fields; one setting, `cards_port`.

## Decision

- **A value or command that only a program needs goes where the program reads it.** Text that the model acts on stays prose: in TOML it would cost the same tokens.
- **A source's query is in `.docket/sources/<source>.sh`**, tracked by git. `.docket/scout.md` holds the command and the rules for what is actionable. It takes the time to read from and goes further back itself where a source syncs late. The recipes write it. It is not in `.docket/scout/`, which git ignores.
- **Terminals have two scripts.** `.claude/skills/docket/terminal.sh` is docket's: it notes the new terminal's ID, checks it, and refuses to close Chief's own, or to do anything when it cannot tell which is its own. `.docket/terminal.sh` is the user's: four verbs (`self`, `open`, `show`, `close`) for one terminal app. `terminals.md` describes them, with a Rex version. docket still assumes no terminal tool (ADR 0036), and a space without the script works as before.
- **`cards_port`** is a setting (ADR 0045).
- **The `.docket/scout.md` template** no longer repeats the scout skill or carries an example.

## Consequences

- `docket upgrade` does not convert a space. Chief does, by the changelog, and compares the output of the old query and the new script, since the query holds the user's privacy filters.
- A fix to a recipe still does not reach a source already written (ADR 0044).
- Scout can no longer see a source's query as it runs it. The skill tells it not to open the script; an error counts as a failed check.

## Considered options

- **Scout's `interval`, `quiet`, `lookback` and `backoff` in `config.toml`.** Rejected: only Scout reads them, so nothing is saved, and each source would be split over two files (ADR 0026).
- **A script for Scout's markers and next-check times.** Not now: about 500 tokens a pass, for more code. Revisit if Scout gets a date wrong.
- **Wake Scout only when a query returns rows.** Rejected: in ten days of Josh's logs no pass found all five sources empty, and connectors cannot be polled by a script.
- **docket holds the code for each terminal app.** Rejected, as in ADR 0036.
- **Only a Rex script in Josh's space.** Rejected: the safety rules are the same for every app.
