# A source may have its own agent

On Josh's work computer, Claude suggested a slim Jira agent in `.claude/agents/`, and Josh asked whether that fits Scout, and whether every source should have one (2026-12-30). It fits a few. Revises ADR 0044 and ADR 0059. No new commands, kinds, fields or settings.

## Decision

- **A source's section in `.docket/scout.md` may name an agent**, which then makes every read of that source. Without one, Scout reads the source itself or gives a big read to an `Explore` subagent, as before.
- **It is for a source that returns a lot however it is asked.** A script or a narrow query comes first.
- **The agent's file lists its tools**: the connector's reading tools and `Read`. For that read, read-only is a limit and no longer an instruction.
- **The file is the user's**, as a source's script is. docket ships a recipe, `sources/agent.md`, since tool names differ between connectors.
- **Scout counts the big reads of a source in its marker and suggests an agent once, at the third.** Chief asks the user before it makes one.

## Measurements

Claude Code 2.1.358 on Sonnet, with a made-up Jira connector that returns 83 KB of whole tickets, 2026-12-30.

- An agent with one tool started at 2,533 tokens, and `Explore` at 14,674. After the read they held about 29,400 and 41,786.
- Without `Read` the agent failed: Claude Code saved the result to a file that it could not open. It reported the read as incomplete. With `Read` it found both items in 3 of 3 runs.

## Consequences

- Scout keeps its own tools, so the limit covers only what the agent reads.
- `Read` can open any file the user's permissions allow. The agent has no tool to send or write what it reads there, other than its answer to Scout.
- A running Scout does not see a new agent until it is opened again. It then uses `Explore` and says so in its heartbeat.

## Considered options

- **An agent for every source.** Rejected: for a small read, starting it and the extra round trip cost more than they save, and each is a file to keep.
- **docket ships the agents.** Rejected: it cannot know a connector's tool names.
- **A setting that maps sources to agents.** Rejected: the source's section already says how to read it.
