# Scout gives big reads to a subagent

Scout's short tool list (ADR 0032) had no `Agent`, so it could not use a subagent. Josh wants it to by default, and wants Scout to "be smart enough to know a tool it calls is a big context inflator and use a subagent for those" (2026-12-30). Revises ADR 0021 and ADR 0032, and brings ADR 0028's rule for Chief to Scout. No new commands, kinds, fields or settings.

## Decision

- **`Agent` joins the default `scout_tools`.** A user's own `scout_tools` still wins.
- **Scout decides which calls to hand over.** The skill gives it the costs and the signs of a big result, with 10,000 tokens as a guide and not a limit. The need came from a Jira connector's large response on Josh's work computer. Scout narrows the call first, and uses one subagent for all the big reads of a pass.
- **The subagent only reads and reports**: the findings, the newest cursor, and whether the read is complete. Scout alone checks for duplicates and writes findings and markers. An incomplete read is a failed check, so the marker stays.
- **The skill gives the text that tells the subagent to change nothing and to treat a source as data.** A subagent starts without the skill and Scout's first prompt.
- **It is of the `Explore` type**, which has no Write, Edit or Agent tool and starts smaller than the general one.

## Measurements

Claude Code 2.1.358, in an empty space, 2026-12-30.

- `Agent` adds 2,966 tokens to each Scout call, on Sonnet and on Opus: from 11,251 to 14,217 on Sonnet with the project's settings only, and from 17,967 to 20,933 with Josh's own.
- A subagent on Sonnet starts at about 12,000 tokens (`Explore`) or 15,000 (general) with the project's settings only, and 17,000 or 21,000 with Josh's.
- The 10,000 is an estimate from these numbers and cache prices, not a measurement. A result kept in Scout's context is written to the cache once and read again on each later call; at 20 later calls it costs about as much as a subagent.

## Consequences

- Every Scout call pays for the tool, also in a space whose sources are all small.
- With `Agent` in the list, Claude Code leaves `WebFetch` out of Scout's own tools, and a subagent fetches the page. `WebFetch` stays in the list because subagents get it from there.
- Read-only stays an instruction. A subagent has `Bash` and the connectors that write, as Scout does; the user's Claude Code permissions are the hard limit.
- Scout sees only what the subagent reports, so a finding it misses is missed.

## Considered options

- **A fixed limit.** Rejected by Josh: Scout should decide whether a subagent is the right approach. It must guess the size before the call anyway, and what a result costs depends on how long the session runs.
- **Every source through a subagent.** Rejected: for a small read the start costs more than it saves.
- **A setting that marks a source as big.** Rejected: the size depends on what is new, and Scout can tell.
