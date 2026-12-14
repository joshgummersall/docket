# Scout watches the user's sources and messages the main thread

The user's work setup runs a loop that reads a Slack channel, Gmail and Jira through MCP tools and picks out what needs them. Docket had no place for this: the main thread waited for the user, and `inbox/` filled only when something dropped a file into it. Revises ADR 0011 and ADR 0012: `start` gains a flag, `init` writes `scout.md`, and a `docket-scout` skill joins the others; no new commands, kinds or fields.

## Decision

- **Scout** is a persistent agent session, `<name>-scout`, apart from the main thread. It loops by itself (the session's own recurring-task tool, such as Claude Code's `/loop`), reads the user's **sources**, picks out **findings** (what the user must do, decide, answer or know soon) and messages the main thread by name.
- `docket start --scout` runs `claude --name <name>-scout` with Scout's first prompt; `--scout --resume` returns to it. At start, when `scout.md` lists sources, the main thread opens Scout in a split with the user's split skill, with `--resume` when it was itself resumed.
- **Sources** live in `scout.md` at the space root: one section per source in plain words: what to read (a Slack channel, Gmail, Jira, a local folder such as Downloads), what counts as actionable, and optionally its own `interval` (how often to check it) and `lookback` (how far back to read with no marker). The top of the file sets their defaults, 30 minutes and 2 days. Scout wakes at half the shortest interval and checks only the sources that are due, so a busy Slack channel and a quiet Downloads folder each get their own pace from one loop. Each check sets the source's next one at its interval times a random factor between 0.9 and 1.1, so sources that share an interval drift apart instead of firing together. docket never parses or connects to a source; the agent uses the tools its session has. `init` writes a template; `init --force` adds it when missing and never changes it.
- **Progress markers**: Scout keeps one file per source in `.docket/scout/` with whatever marker the source offers (a Slack cursor, a Gmail `after:` time, a Jira `updated >` query) and when it last checked. It advances a marker only after its message reaches the main thread. Without a marker it reads back over the look-back, and it skips a finding whose source link is already in the space. git ignores `.docket/scout/`; the template's `.gitignore` says so, and `init --force` adds the line.
- **Heartbeat**: after every pass, even an empty one, Scout writes `.docket/scout/heartbeat.md`: the time, the wake time and one line per source with its last and next check (new findings, or an error). The `docket-agenda` skill shows "Scout down since <time>" when `scout.md` lists sources and the heartbeat is missing or older than twice the wake time, and a source that keeps failing.
- **Messages**: one message per pass with findings, none for an empty pass. Each finding has a title, its source link, why it is actionable and whether it is urgent.
- **The main thread** clarifies each finding itself, under ADR 0011's authority rule: routine ones it files and commits directly; urgent ones that need the user interrupt them; the rest go to `inbox/` with the link, Scout's reason and the question it would ask, committed, for the next clarify or agenda. Every filed item keeps its source link.
- **Authority**: Scout only reads. It never posts, replies, reacts, marks read, labels, archives or changes a ticket in a source, and in the space it writes only `.docket/scout/`: it never edits other files or commits. Its first prompt and its skill say so; the user's Claude Code permissions, which ask before any mutation, are the hard limit. docket passes no permission flags. Scout runs in the main thread's permission mode, so messages between them are not held for approval.

## Consequences

- The main thread stays the only session that commits (ADR 0012).
- Scout runs only while its session is open; the agenda reports when it is not. It checks only when the agenda runs, since the main thread has no timer.
- Scout and the main thread must be the same agent to message each other (ADR 0016).
- A dismissed finding is not recorded in the space, so after the markers are lost it can return once, within the look-back.

## Considered options

- **Scout writes findings to `inbox/` or a report file.** Rejected by the user: Scout decides what is relevant and messages the main thread, which clarifies.
- **`inbox/` as one of Scout's sources.** Rejected: what is in `inbox/` was put there on purpose; Scout's value is filtering noisy streams.
- **A fresh subagent per run, or a background subagent of the main thread.** Rejected: a persistent session can be seen, talked to and tuned, and keeps its tool output out of the main thread's context.
- **An outside scheduler runs Scout headless.** Rejected: its findings could arrive with no main thread to take them, and docket ships no schedulers.
- **A `docket scout` command.** Rejected: launching Scout is `start`'s job with another name and prompt; the command list stays at eleven.
- **Sources in `local.md` or `config.toml`.** Rejected: `local.md` loads into every session, and criteria are prose, not TOML.
- **Markers only in Scout's context.** Rejected: a fresh session would lose them; a git-ignored folder keeps them without a second committer.
- **One interval for every source.** Rejected by the user: sources differ in pace, and one interval either polls a quiet source too often or a busy one too rarely.
- **A separate `loop` setting for how often Scout wakes.** Rejected: shorter than every interval, it wakes Scout for nothing; longer than one, it silently overrides it. Half the shortest interval follows from the sources.
- **A heartbeat message each pass.** Rejected: it adds noise to the main thread's context, and a dead Scout sends nothing; a stale file reports itself.
- **docket enforces read-only with a tool list.** Rejected: docket cannot know which MCP tools write, and the list would drift.
