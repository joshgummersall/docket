# Chief starts fresh, compacts early, and loads less

After ADR 0027 Josh asked what else would save tokens, in Chief or the delegates (2026-12-15). In his personal space since 2026-12-13, Chief's 24 sessions read 134M tokens of context, seven delegates 8M and four Scouts 2M. One Chief session of 210 prompts read 99M of it: every call rereads the whole conversation, and that one averaged 200k tokens a call. Most are cache reads, which cost less, but the ratio holds. Revises ADR 0012, ADR 0020 and ADR 0023: Chief is no longer one thread kept for weeks. No new commands, skills, kinds or fields.

## Decision

- **Compaction at 150k tokens.** `docket init` and `init --force` add `"autoCompactWindow": 150000` to the space's `.claude/settings.json`, beside `bashEditDiffEnabled` and by the same rule: only when the key is missing, so the user's value stays. Claude Code's own default is about 400k. It covers Scout and delegates too.
- **A fresh Chief each day.** The space is the memory, so `docket start` is the normal way in and `--resume` is for a crash or a restart. Chief says so once, at a break, when its session is from an earlier day or has finished a big job, after it files what only the conversation holds.
- **A running Scout outlives Chief.** A fresh Chief opens Scout only when the heartbeat's `next wake` is missing or more than 15 minutes past.
- **Bulky reads go to a subagent**: long PDFs, long transaction lists, web research. Chief keeps the answer and the sources.
- **`AGENTS.md` holds the main rules once.** Every session in the space loads it, so the `docket` skill now holds only what it lacks. The `agenda` and `scout` skills no longer load the `docket` skill.

## Consequences

- Compaction can drop detail that was never filed. Chief is told to file as it goes.
- To go back to Claude Code's default, set `autoCompactWindow` to 400000: a deleted key returns at the next `init --force`.
- The `docket` skill assumes `AGENTS.md` is loaded; it says to read it if not.

## Considered options

- **`CLAUDE_CODE_AUTO_COMPACT_WINDOW`.** Rejected: it overrides the user's `/autocompact` and `--autocompact`.
- **A window of 100k, the smallest allowed.** Rejected: an agenda alone reaches 70k to 80k, so it would compact often.
- **A `/tune` skill that walks the user through turning off plugins and skills for the space.** Left out for now by Josh: on his personal machine the three largest plugins cost about 3.8k tokens a session. Look again if a machine with many plugins makes it a problem; `claude plugin details <name>` shows a plugin's cost, and `claude plugin disable <name> --scope project` turns it off for one space.
- **A smaller model for delegates.** Rejected: they were 5% of the total, and they do the research and prepare the decisions.
