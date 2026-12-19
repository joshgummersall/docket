# Chief offers a fresh session when its context has grown

Josh asked how Chief could better nudge him to reset (2026-12-19), after we measured the cost: in the personal space a Chief session starts at a median of 44k tokens and ends near 100k, with one at 269k, and every turn rereads all of it. Claude Code's own prompt and tools are about 16k of the start, and Josh wants Chief to stay feature-rich (Monarch and other connectors stay loaded), so the lever is session length, not the start-up cost.

## Decision

- **Chief checks the size at each break.** The rule in `AGENTS.md` (Keep the context small) was a judgment ("a long piece of work") that Chief could not measure, said once, in a message focus view often hides. Now Chief runs `sh .claude/skills/docket/context.sh` at each break. It is a script in the `docket` skill, like the agenda's `gather.sh`, not a fifteenth command (it holds no rule an agent could not hold once it can see the number).
- **The script reads the session's own log.** Chief cannot see its context size; the log in `~/.claude/projects/<space path>/` has it. The script picks the newest log whose first prompt says "You are <name>-chief" (Scout and delegates log in the same folder), takes the first model call with real usage as the start and the last as now, and counts input, cache read and cache write tokens.
- **The threshold is a multiple of the start, not a number of tokens.** It nudges at `context_nudge` times the start (2.5, in `.docket/config.toml`), and again, more strongly, at twice that (5). The start is measured, so it follows the space's setup (connectors, skills, `space.md`) with nothing to retune. Cost per turn depends on absolute tokens, so a share of the context window would nudge a large-window user too late.
- **No context-window setting.** The model's window is discoverable (`claude -p --output-format json` reports `contextWindow`: 1,000,000 for Sonnet 5.5), but compaction fires at the user's own auto-compact window (400k in Josh's `/context`), which neither the log nor `settings.json` holds. The first nudge comes at about 110k in the personal space, long before any compaction, so the second line says "compaction is near" without naming a window.
- **Quiet under the threshold.** Under the multiple it prints nothing, so a short session pays nothing for the check. `-v` prints the size always, for a person to read.
- **The nudge is an offer.** Chief puts the line first in its message: everything is filed, close this session and run `docket chief`. After a decline it says nothing more until the second line.

## Consequences

- Existing spaces get the script and the new rule from `docket upgrade`; `context_nudge` is shown commented in `config.toml` for new spaces and defaults to 2.5 where missing. A value of 1 or less is an error.
- The check costs one command at each break. A hook that runs the script before every prompt (`UserPromptSubmit`) would catch a session between breaks, but it needs a write to `.claude/settings.json`, which docket does not do today. Left for the user to decide.
- The script depends on Claude Code's log format (`type`, `usage`, `isSidechain`). If the format changes it goes silent, not wrong; `-v` says "no Chief session log found". The test builds logs in that format.
- Unchecked: that a resumed session (`docket chief --resume`) starts a log whose first call holds only the new session's start. If Claude Code copies the old conversation into the new log, the start reads high and the nudge comes late.
