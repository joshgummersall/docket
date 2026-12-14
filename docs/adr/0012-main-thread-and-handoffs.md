# A named main thread hands work to named sessions through waiting-fors

The user runs docket as one persistent Claude session, the main thread, working in the space. It hands specific work (mostly research and decisions, sometimes code) to other Claude sessions that the user opens in cmux splits or workspaces with their existing launch skills. Claude sessions reach each other by name: `claude --name <name>` sets it, `claude --resume <name>` reopens it, and SendMessage addresses it. Two commands make this reliable and leave a record. Revises ADR 0011: the command list grows from nine to eleven, and `init --force` updates an existing space's scaffold; no new kinds or fields.

## `docket start`

Starts the space's main thread in the current terminal (it replaces the docket process, like `exec`): `docket start` runs `claude --name <name>-main`, a new thread, and `docket start --resume` runs `claude --resume <name>-main`, returning to it after a crash or restart. docket trusts the user to choose; it does not check whether the thread exists. The name is the space's `name` in `.docket/config.toml` (see Details). Its first prompt, the same either way, tells Claude it is the main thread: read `CLAUDE.md`, empty `inbox/`, and check `docket waiting` for handoffs whose file has a `## Report` section.

## `docket handoff <id>`

A handoff is a Waiting for whose body is the brief: the goal, context, what is settled, and what done looks like. The main thread writes that action first. `docket handoff <id>` then:

1. refuses unless the item is an open action with a non-empty body;
2. names the session `<name>-<id>` (`docket-x8w5`), so the name leads back to its item;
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

When a report arrives, by the message or found at `start`, the main thread summarizes it for the user, files routine suggestions directly and asks about judgment calls one at a time (ADR 0011's authority rule), then runs `docket done <id>` once the user accepts the outcome. The report stays in the archived file as the record. The main thread is the only session that commits in the space, which keeps git single-writer. `docket waiting` lists open handoffs, and `review` flags stale ones like any old Waiting for.

## `docket init --force`

ADR 0011 had `init` never overwrite an existing `CLAUDE.md`, so existing spaces never received template changes such as this ADR's main thread and handoffs. On an existing space, `init` without `--force` still changes nothing. `init --force`:

- rewrites `CLAUDE.md` to the current template; the old one stays in git history, so the user's edits are recoverable (since ADR 0013 it also rewrites the docket skills in `.claude/skills/`);
- adds to `.gitignore` the template's lines it lacks, under a `# Added by docket init --force.` comment, and keeps the user's own lines: a rewrite could drop a pattern the user added to keep files out of git;
- writes missing scaffold files (`inbox/.gitkeep`, `_archive/.gitkeep`, `.docket/config.toml`), and adds a `name` line to a `config.toml` that lacks one, but never changes an existing value: they are the user's;
- commits only those files, with the reason "Update space scaffold to the current template" and `--actor`, leaving any other pending changes uncommitted.

## Details

- The space's name is `name` in `.docket/config.toml`. `init` writes it, derived from the folder name in lower case with every run of other characters made one hyphen (`My Docket` gives `my-docket`); the user may change it. `start` and `handoff` read it, so renaming the folder does not break `--resume`, and two folders with the same name can have different names. A config without `name` falls back to the derived folder name. A name must be letters, digits, `.`, `_` and `-`, starting with a letter or digit, so it needs no shell quoting.
- docket never reads Claude Code's files (`~/.claude`) and does not depend on its transcript format.
- `handoff` takes only an active action outside `inbox/` and `_archive/`, assigns an ID if the action lacks one, and refuses an action that already waits on someone else. Run again on an item already handed off, it changes nothing and prints the same name and prompt.
- When the brief's path holds a character unsafe inside shell quotes (`'`, `"`, `` ` ``, `$`, `\`, `!`), the prompt names the item by ID only: `Your brief is docket item [x8w5] in this space: the file whose frontmatter has id: x8w5.`

## Considered options

- **`start` detects an existing thread and chooses `--resume` or `--name`.** Rejected: `claude --resume` with an unknown name opens a picker instead of failing, so detection meant reading Claude Code's private transcript files, which can change without notice. The user knows whether a thread exists; `--resume` says so.
- **The name from the folder alone.** Rejected: renaming the folder would break `--resume`, and two spaces in folders with the same name would share session names.

- **docket launches cmux itself.** Rejected: the user already has split and workspace skills; docket stays free of cmux code and only prints what they take.
- **The handoff session commits its own report.** Rejected: two sessions committing to one repo risk lock clashes, and only the main thread, with the user, decides what enters the record.
- **The handoff session files its own actions and notes.** Rejected unless the user says so directly: one owner of the space avoids collisions and keeps every change under the main thread's judgment.
- **docket creates worktrees for code handoffs.** Rejected: most handoffs are not code, and worktrees are the main thread's concern.
- **The session exits after reporting.** Rejected: follow-ups would need a new brief; staying open costs nothing.
- **A new kind or fields for handoffs.** Rejected: a Waiting for with its brief in the body already is one.
- **`init --force` replaces `.gitignore` too.** Rejected: it would silently drop the user's own patterns and let files they kept out of git into the next commit.

## Revision: start opens with a briefing (2026-12-13)

The first prompt no longer has the main thread file the inbox and summarize reports. It reads `AGENTS.md` and `local.md` and gives the briefing the manual describes: reports ready, what is due in the next three days, the inbox listed with proposed places (filed only when the user says so), and an executive summary of one line per area. Then it waits. The user wanted "first, just a summary of what needs my attention"; the briefing lives in the manual, so `init --force` updates it and `start --resume` gives the same one.

## Revision: the briefing is the docket-agenda skill (2026-12-14)

The briefing moves from the manual into a read-only `docket-agenda` skill, and the first prompt and the manual name it. The user reached for `/docket-today` to see the agenda, but that skill plans the day and proposed new picks each run. Now the opening briefing and "what's my agenda" give the same output; `/docket-today` only plans. ADR 0013's skill list gains `docket-agenda`.
