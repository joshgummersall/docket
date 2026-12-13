# A named main thread hands work to named sessions through waiting-fors

The user runs docket as one persistent Claude session, the main thread, working in the space. It hands specific work (mostly research and decisions, sometimes code) to other Claude sessions that the user opens in cmux splits or workspaces with their existing launch skills. Claude sessions reach each other by name: `claude --name <name>` sets it, `claude --resume <name>` reopens it, and SendMessage addresses it. Two commands make this reliable and leave a record. Revises ADR 0011: the command list grows from nine to eleven; no new kinds or fields.

## `docket start`

Resumes the space's main thread by name, or creates it, in the current terminal (it replaces the docket process, like `exec`). The name is `<space>-main`, from the space folder's name in lower case (`Docket` gives `docket-main`). Its first prompt tells Claude it is the main thread: read `CLAUDE.md`, empty `inbox/`, and check `docket waiting` for handoffs whose file has a `## Report` section. Rerunning `start` after a crash or restart returns to the same thread.

## `docket handoff <id>`

A handoff is a Waiting for whose body is the brief: the goal, context, what is settled, and what done looks like. The main thread writes that action first. `docket handoff <id>` then:

1. refuses unless the item is an open action with a non-empty body;
2. names the session `<space>-<id>` (`docket-x8w5`), so the name leads back to its item;
3. sets `waiting_on` to that name and appends the handoff rules (below) to the body;
4. commits, with `--actor` and the reason as for any command;
5. prints the session name and a one-line prompt, quote-safe and well under cmux's command size limit, such as: `Your brief is docket item [x8w5] at <absolute path>. Follow the handoff rules at its end; report to docket-main.`

docket never calls cmux or claude for a handoff: the user's split and workspace skills take that name (as `--name`) and prompt. The handoff session starts in the space folder. For code work, the main thread creates a git worktree first and writes its path in the brief.

## Handoff rules (appended to every brief)

- Change only this file: append a `## Report` section with what you did, where the work lives, what is open, and the decisions the user must make. Change anything else in the space only when the user tells you to directly, and then list every such change in the report.
- Never commit, merge or push in the space; the main thread commits.
- When the report is written, send the main thread one line by name: `Report ready in [<id>]`.
- Stay open. Answer follow-ups from the main thread by appending to the report. Stop when the main thread says the item is closed.

## The main thread

When a report arrives, by the message or found by `start`, the main thread summarizes it for the user, files routine suggestions directly and asks about judgment calls one at a time (ADR 0011's authority rule), then runs `docket done <id>` once the user accepts the outcome. The report stays in the archived file as the record. The main thread is the only session that commits in the space, which keeps git single-writer. `docket waiting` lists open handoffs, and `review` flags stale ones like any old Waiting for.

## Considered options

- **docket launches cmux itself.** Rejected: the user already has split and workspace skills; docket stays free of cmux code and only prints what they take.
- **The handoff session commits its own report.** Rejected: two sessions committing to one repo risk lock clashes, and only the main thread, with the user, decides what enters the record.
- **The handoff session files its own actions and notes.** Rejected unless the user says so directly: one owner of the space avoids collisions and keeps every change under the main thread's judgment.
- **docket creates worktrees for code handoffs.** Rejected: most handoffs are not code, and worktrees are the main thread's concern.
- **The session exits after reporting.** Rejected: follow-ups would need a new brief; staying open costs nothing.
- **A new kind or fields for handoffs.** Rejected: a Waiting for with its brief in the body already is one.
