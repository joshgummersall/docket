# docket

**A personal GTD + PARA system that Claude runs as your chief of staff: a git folder of markdown files, with a small CLI that keeps the rules, the dates and the checks.**

GTD supplies the workflow (capture, clarify, organize, review, engage). PARA supplies the structure (Projects, Areas, Resources, Archive). Claude files, edits and moves the files directly; `docket` validates them, assigns IDs, answers date questions and commits every change to git with a reason and an actor.

New here? Start with [TEST-DRIVE.md](TEST-DRIVE.md). The language is in [CONTEXT.md](CONTEXT.md) and the design in [ADR 0011](docs/adr/0011-a-space-is-a-git-folder-of-markdown.md), which supersedes every earlier ADR.

## Install

```
mise run install            # builds bin/docket, copies it to ~/.local/bin, adds the dk alias
docket init ~/docket        # creates a space; it may live in iCloud Drive
```

Claude plugin, from Claude Code:

```
/plugin marketplace add /path/to/this/repo
/plugin install docket@docket
```

## A space

```
~/docket/
  .docket/config.toml        marks the space; review settings
  .gitignore                 git keeps text; PDFs and images stay out
  CLAUDE.md                  Claude's operating manual for this space (yours to edit)
  inbox/                     anything may drop files here; Claude files them
  _archive/                  closed projects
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
| `init <dir>` | Creates a space |
| `commit "<reason>"` | Validates the space, assigns IDs, refuses secrets, commits everything |
| `today` | Deadlines near, started actions, decisions to revisit, then Anytime |
| `upcoming` | Future dates, by date |
| `waiting` | Actions waiting on someone, longest first |
| `review` | The nine weekly review checks |
| `done <id\|path>...` | Archives; a repeating action gets its next occurrence |
| `cancel <id\|path>...` | Archives |
| `defer <id\|path> <date>` | Moves a start or revisit date and counts it |

Pass `--actor claude` when Claude runs them. History is `git log`; undo is `git revert`.

## Claude skills

| Skill | Does |
|---|---|
| `docket` (model-invoked) | The shared rules: where things go, the fields, what Claude may change directly and what it asks first |
| `/docket:capture` | Files what you said straight into the space |
| `/docket:clarify` | Empties `inbox/`: one approval for the obvious files, then one question at a time |
| `/docket:review` | Walks the review checks, one finding at a time |
| `/docket:today` | Proposes 3 to 5 actions to start today |
| `/docket:decide` | Records a decision (Context, Options, Why, Revisit when) |

## Develop

```
mise run test
mise run build
```

Tests make temporary spaces with git isolated from your config.

## Not built yet

Moving items from the old SQLite database (by hand, per ADR 0011), scheduled runs, connectors (mail, calendar), sequential projects.
