# docket assumes no terminal tool

The manual told Chief to open delegates and Scout with "the user's cmux split skill". Josh moved from cmux to Rex and asked for a tool that is "terminal- and multiplexer-agnostic" (2026-12-16). Revises ADR 0012, ADR 0014, ADR 0021 and ADR 0033, whose mentions of cmux are history. No new commands, kinds, fields or settings.

## Decision

- **Shipped text says what must happen, not with which tool**: a new terminal (a window, tab or pane) in the space's folder runs the command, and Chief notes where it opened and closes it when the item closes. One part of the manual's Sessions section says this for delegates and Scout alike.
- **`.docket/space.md` says how.** `docket upgrade` never changes that file, so a space's own tool survives.
- **When it names no way, Chief asks once** and records the answer there, which may be that the user opens terminals. Then Chief gives the user the command to run.
- **Chief checks that a terminal is not its own before closing it.** Chief closed its own pane once, when it took the wrong ID from its tool's output.

## Consequences

- A space whose `.docket/space.md` names no tool gets one question, the first time Chief opens a session.

## Considered options

- **Detect the terminal, or a setting for it.** Rejected: docket would need code for each tool; a line in `.docket/space.md` covers all of them.
- **Always give the user the command.** Rejected: Chief can open the terminal itself where a tool allows it.
