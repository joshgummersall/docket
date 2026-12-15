# docket

**A personal GTD + PARA system that Claude runs as your chief of staff: a git folder of markdown files, with a small CLI that keeps the rules, the dates and the checks.**

GTD supplies the workflow (capture, clarify, organize, review, engage). PARA supplies the structure (Projects, Areas, Resources, Archive). Claude files, edits and moves the files directly; `docket` validates them, assigns IDs, answers date questions and commits every change to git with a reason and an actor.

The language is in [CONTEXT.md](CONTEXT.md) and the design in [ADR 0011](docs/adr/0011-a-space-is-a-git-folder-of-markdown.md), which supersedes every earlier ADR, as revised by [ADR 0012](docs/adr/0012-main-thread-and-handoffs.md) (Chief and delegates) [ADR 0013](docs/adr/0013-skills-live-in-each-space.md) (the skills live in each space) [ADR 0014](docs/adr/0014-agents-md-and-local-rules.md) (the manual in `AGENTS.md`, the space's own rules in `local.md`) [ADR 0015](docs/adr/0015-people-are-plain-files.md) (people) [ADR 0016](docs/adr/0016-agent-neutral-commands.md) (agent-neutral commands) [ADR 0017](docs/adr/0017-state-commands-commit-only-their-own-change.md) (state commands commit only their own change) [ADR 0018](docs/adr/0018-an-action-can-wait-on-an-item.md) (an action can wait on another item) [ADR 0019](docs/adr/0019-reference-material.md) (reference material) [ADR 0020](docs/adr/0020-init-hides-bash-diffs.md) (init hides Claude Code's Bash diffs) [ADR 0021](docs/adr/0021-scout.md) (Scout) [ADR 0022](docs/adr/0022-skills-drop-the-docket-prefix.md) (skill names without the `docket-` prefix) [ADR 0023](docs/adr/0023-chief-scout-and-delegates.md) (Chief, Scout and delegates) and [ADR 0024](docs/adr/0024-reports-wait-for-a-break.md) (reports wait for a break).

## Install

```
brew install --cask joshgummersall/docket/docket
alias dk=docket             # optional short name; add it to your shell profile
```

Or from source, with [mise](https://mise.jdx.dev/):

```
mise run install            # builds bin/docket, copies it to ~/.local/bin, adds the dk alias
```

Then:

```
docket init ~/docket        # creates a space; it may live in iCloud Drive
cd ~/docket && docket start # starts the space's Chief session, docket-chief
```

To upgrade, update the cask, then refresh each space's skills and `AGENTS.md`:

```
brew update && brew upgrade --cask docket
docket init ~/docket --force
```

Releases: push a `v*` tag; the Release workflow runs GoReleaser, which publishes the binaries and updates the cask in [homebrew-docket](https://github.com/joshgummersall/homebrew-docket).

`init` writes the Claude skills into the space's `.claude/skills/`. `init --force` rewrites them and `AGENTS.md` (the old versions stay in git) and keeps `local.md`, where your own rules for a space go, and `scout.md`.

## A space

```
~/docket/
  .docket/config.toml        marks the space; its name (for agent sessions) and review settings
  .gitignore                 git keeps text; PDFs and images stay out
  AGENTS.md                  the agent's operating manual; init --force rewrites it
  local.md                   this space's own rules, imported by AGENTS.md; init never rewrites it
  scout.md                   the sources Scout watches; init never rewrites it
  .docket/scout/             Scout's progress markers and heartbeat; git ignores it
  .claude/skills/docket*/    the docket skills; init --force refreshes them
  .claude/settings.json      init adds "bashEditDiffEnabled": false, so moves show no diffs; your keys stay
  inbox/                     anything may drop files here; the agent files them
  _archive/                  closed projects
  Resources/                 topics that are not commitments (Cooking/, Tax/)
  Home/
    area.md                  kind: area
    Kitchen repair/
      project.md             kind: project, deadline: 2027-01-10
      Call Ace Plumbing.md   kind: action, tags: ["@calls"], start: 2026-12-15
      quote.pdf              a reference file, beside what it concerns
      _archive/              closed actions
  people/Dana.md             plain context files
```

Commands find the space by walking up to `.docket/`, as git finds `.git`, or from `-C <path>`. `docket --help` lists every frontmatter field.

## Commands

| Command | Does |
|---|---|
| `init <dir>` | Creates a space; `--force` on an existing one updates `AGENTS.md` and the scaffold to the current template |
| `commit "<reason>"` | Validates the space, assigns IDs, refuses secrets, commits everything |
| `today` | Deadlines near, started actions, decisions to revisit, then Anytime |
| `upcoming` | Future dates, by date |
| `waiting` | Actions waiting on someone, longest first |
| `review` | The nine weekly review checks |
| `done <id\|path>...` | Archives; a repeating action gets its next occurrence |
| `cancel <id\|path>...` | Archives |
| `defer <id\|path> <date>` | Moves a start or revisit date and counts it |
| `start` | Starts a new Chief session (`<name>-chief`) in this terminal; `--scout` starts Scout (`<name>-scout`) instead; `--resume` returns to either |
| `delegate <id\|path>` | Makes an action's brief a Waiting for on session `<name>-delegate-<id>`, appends the delegate rules, commits, prints the name and prompt |

Pass `--actor agent` when the agent runs them (`claude` is read as `agent`). `done`, `cancel`, `defer` and `delegate` refuse while other files have uncommitted changes: commit those with their own reason first. History is `git log`; undo is `git revert`.

## Chief and delegates

`docket start` runs Claude as the space's Chief, named after `name` in `.docket/config.toml`; after a crash or restart, `docket start --resume` returns to it. To delegate research, a decision or code work, Chief writes an action whose body is the brief and runs `docket delegate <id>`; you open the printed session name and prompt with your cmux split or workspace skill. The session appends a `## Report` to the brief and tells you there; Chief is not interrupted and brings the report up at a break in your work. When you are satisfied, tell the session "let chief know we're done" (or tell Chief yourself): Chief files the next steps, closes the item with `docket done` and closes the session. Only Chief commits. See [ADR 0012](docs/adr/0012-main-thread-and-handoffs.md) and [ADR 0024](docs/adr/0024-reports-wait-for-a-break.md).

## Scout

Scout is a second persistent session, `<name>-scout`, that watches the sources you list in `scout.md`: a Slack channel, Gmail, Jira or a local folder, each with what counts as actionable in plain words. It checks each source at that source's own interval (30 minutes by default, with a little jitter so sources spread out), only reads, messages Chief urgent findings, and queues the rest in `.docket/scout/findings/` so they do not interrupt it mid-task. At a break in your work (a request done, a clarify session ended, after the agenda), Chief files routine findings and puts the rest in `inbox/` with the question it would ask; it interrupts you only for urgent ones. Chief opens Scout at `docket start` when `scout.md` lists sources; `docket start --scout` opens it by hand. Scout writes progress markers and a heartbeat to `.docket/scout/`, and the agenda says when Scout is down. Scout uses the connectors your Claude session has; your Claude Code permissions are the hard limit on what it may change. See [ADR 0021](docs/adr/0021-scout.md).

## Claude skills

`docket init` writes these into the space; they load in any Claude session started there. Type a command, or just ask: the agent runs the matching skill ("what needs my attention?" runs `/agenda`).

| Skill | Does |
|---|---|
| `docket` (shared rules) | The shared rules: where things go, the fields, what Claude may change directly and what it asks first |
| `/capture` | Files what you said straight into the space |
| `/clarify` | Empties `inbox/`: one approval for the obvious files, then one question at a time |
| `/weekly-review` | Walks the review checks, one finding at a time |
| `/agenda` | Shows what needs you and a line per area; read-only, the same form every run |
| `/today` | Proposes 3 to 5 actions to start today |
| `/scout` | Scout's loop: read the sources, send findings to Chief, write the heartbeat |
| `/decide` | Records a decision (Context, Options, Why, Revisit when) |

## Develop

```
mise run test
mise run build
```

Tests make temporary spaces with git isolated from your config.

## Not built yet

Scheduled runs, connectors (mail, calendar), sequential projects.
