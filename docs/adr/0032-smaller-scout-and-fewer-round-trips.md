# Scout carries less and wakes only when due, and skills gather in one step

Josh asked for an audit of token use and speed (2026-12-16). In his personal space every call starts at about 46k tokens, mostly Claude Code's own prompt, tools and plugins. That fixed part was about 71% of what Scout read since the evening of 2026-12-15, and 51% of what Chief read. The docket commands take 11 to 138 ms, so model calls are what the user waits for. Revises ADR 0021, ADR 0027, ADR 0028, ADR 0030 and ADR 0031. Two new settings; no new commands, kinds or frontmatter fields.

## Decision

- **Scout gets a short list of built-in tools.** `docket start --scout` passes `--tools` with `scout_tools` from `.docket/config.toml`; `""` passes nothing. In a test the list cut a call from 29.4k to 20.5k tokens. MCP tools still work with it.
- **Scout compacts at 100k tokens**, the smallest window allowed: `--autocompact` with `scout_autocompact`, where `0` passes nothing. ADR 0030 leaves compaction to the user because early compaction was rough in Chief. Scout differs: its state is in files, it outlives Chief, and its context only grows. The setting keeps the choice the user's.
- **Scout wakes with a one-shot job at the next due time**, not a self-paced loop. The loop's limit is one hour, so a space with six-hour sources woke five times in six for nothing. Each empty wake took three calls, and some reloaded the loop skill.
- **Scout rereads `scout.md` only when its hash changes.** ADR 0027 rejected this because the file is small; Josh's is now 10.5 KB.
- **Chief does not read `scout.md` at startup.** `gather.sh` already says whether it has sources.
- **Chief tells whether Scout runs from its list of sessions**, since a heartbeat whose next wake is hours away no longer shows that a closed Scout is gone.
- **`/clarify` uses `gather.sh`**, which now says how many lines it cut from a file. Skills load the `docket` skill in the same step as their first command.

## Consequences

- The prompt cache lasts an hour, so a wake after a longer gap writes the context again. We estimate a six-hour cycle costs about a quarter less than six hourly wakes at first, and less still as the context grows.
- We have not tested what a one-shot job does when the computer sleeps through its time. Chief tells a Scout that is late to run a pass.
- The agenda can miss a closed Scout until its next wake passes, but a starting Chief checks the list of sessions.
- A source that needs another built-in tool needs `scout_tools`.

## Considered options

- **Turn off plugins for the space.** Left to the user, as in ADR 0028: all four of Josh's cost about 4k tokens a call, 2.9k of it one plugin.
- **Move the Scout and Delegates sections out of `AGENTS.md`.** Rejected: it saves about 1% of Chief's average context, and Chief could miss the rules.
- **Shorten the paths in `today` and `upcoming`.** Rejected: about 700 tokens, and Chief edits files by those paths.
