# Commands and handoffs name no agent, but start still runs Claude Code

`AGENTS.md` (ADR 0014) made the manual agent-neutral; the commands, the handoff rules and the actor still assumed Claude. The user may run another agent, such as Codex, later, but not soon. This ADR removes the assumptions that cost nothing to remove, and records how a second agent would fit, without building for one. Revises ADR 0011 and ADR 0012; no new commands, kinds or fields.

## Decision

- **Actor.** `--actor` takes `user` or `agent`. `claude` is still accepted and recorded as `agent`, so new history is uniform; earlier commits keep `Actor: claude`, and a history query matches both.
- **The Report is the signal.** A handoff's `## Report` tells the main thread the work is back; `docket waiting` shows it, and `start` checks it. A session that can message the main thread by name also sends `Report ready in [<id>]`, but nothing depends on the message: messaging works only between sessions of the same agent, and not every agent has it. Follow-ups go by message, or through the user.
- **Closing a handoff.** The Report lists suggested next steps; the main thread decides what to file and files it. The session never asks the main thread to file or commit anything, and stops without replying when told the item is closed. This ends the crossed messages seen when a session asked for next steps the main thread had already filed.
- **Wording.** The manual, the skills and the help say "agent" where any agent is meant, and plain verbs ("search the space's files") where they named Claude Code tools.
- **Unchanged.** `start` runs `claude --name` or `claude --resume`; docket names sessions `<name>-main` and `<name>-<id>`; the skills stay in `.claude/skills/` and keep their `/docket-*` names.

## When a second agent arrives

Checked against Codex's source (openai/codex at 31cc1e2, 2026-12-13), not a running install:

- Codex has no flag to name a session at start, so docket's names do not carry over. Each agent does tell a session its own ID: Claude Code sets `CLAUDE_CODE_SESSION_ID`, Codex sets `CODEX_THREAD_ID`, in the shell commands they run. The plan: a session writes its agent and ID into the file docket reads (the brief for a handoff), and `start --resume` and the main thread resume or message it from there (`claude --resume <id>`, `codex resume <id>`, `codex queue --thread <id>`).
- Codex reads `AGENTS.md` but does not expand `@local.md`; the manual must tell it to read `local.md`.
- Codex reads skills from `.agents/skills/` and invokes them as `$docket-clarify`. Whether docket writes there too, or only there, waits until then.
- A Claude session and a Codex session cannot message each other; the Report covers it.

## Considered options

- **Support Codex now.** Rejected: it needs a session-naming workaround and a second skill location, built and tested for an agent the user does not run.
- **A launch-command setting for `start`.** Rejected: its only value would be the Claude one until a second agent exists, and that agent needs code for naming anyway.
- **Record the agent's name as the actor (`codex`, `claude`).** Rejected: the user/agent split is what history queries need, and a list of agents would grow with every new one.
