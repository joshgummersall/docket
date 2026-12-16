# The agenda gathers once, and Scout opens after it

Josh worried that some skills feel slow (2026-12-16). In his Chief sessions of 2026-12-15 and 16, an agenda at startup took 13 to 29 seconds over 4 to 6 model calls, and a repeat took 5 to 12 seconds over 2 to 3. The docket commands took almost none of it: the model calls did, plus 12.6 seconds once to open Scout in a split. Revises ADR 0023 and ADR 0026. No new commands, kinds or fields.

## Decision

- **A script in the agenda skill**, `gather.sh`, prints the lists, open projects, delegates and their reports, the inbox, Scout's findings and heartbeat, and the review dates. It only reads. Chief writes the agenda from its output alone.
- **`docket start` has Chief read its files and run the script in one step**, show the agenda, and only then open Scout.

## Consequences

- When the agenda needs a new fact, add it to the script, not to the skill as another command to run.

## Considered options

- **A `docket agenda` command.** Rejected: the script has no rule or date logic of its own; that stays in `today`, `upcoming` and `waiting`.
- **Check for an upgrade only at startup.** Rejected: the check reads one small file inside `docket today`, about 0.01 ms.
