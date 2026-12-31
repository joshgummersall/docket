# docket

**Tell Claude what is on your mind. It keeps track of your commitments, shows you what needs attention, and remembers why you decided what you did.**

docket turns Claude Code into a personal chief of staff. You talk; Claude files your tasks, projects, decisions and notes as markdown in a folder you own. A small command-line tool checks its work and saves every change to git.

```
You:    The sink is leaking again. Dana knows a plumber, I'll ask her. Oh, and the
        water bill is due on the 20th.

Claude: [k3f9] Ask Dana for her plumber's number · Home/Kitchen repair
        [m9eg] Pay the water bill · Home · deadline 2026-12-20
```

## Why use it

Task apps fail when keeping them up becomes a chore. docket gives that chore to Claude.

- **You don't do the filing.** Claude picks the title, the place and the dates you stated. It asks only when it cannot tell, one question at a time.
- **Context stays with the work.** The quote, the notes, the decision and the next step for a project sit in one folder, so Claude can use them when it helps you.
- **Dates and rules don't depend on Claude's memory.** The `docket` tool works out what is due, repeats what repeats, and rejects invalid changes.
- **You can see and undo changes.** Each change to your text files is a git commit with a reason. There is no database and no docket account.

It combines two known methods: [Getting Things Done](https://gettingthingsdone.com/) for the workflow (capture, clarify, review) and [PARA](https://fortelabs.com/blog/para/) for the folders (projects, areas, resources, archive). You don't need to know either one.

**It is a good fit if** you already use Claude Code and are happy to run your day from a terminal. **It is not** a team tool or a phone app, it sends no reminders, and only one computer should write to a given space.

## Get started

You need macOS or Linux, git, and [Claude Code](https://code.claude.com/docs). The Homebrew cask is the simplest install:

```
brew install --cask joshgummersall/docket/docket
docket init ~/docket
cd ~/docket && docket chief
```

`init` creates your **space**, the folder that holds everything. `docket chief` opens **Chief**, the Claude session you talk to. Start a fresh one each day: your space holds everything, and long conversations cost more tokens. After a crash, `docket chief --resume` returns to the same conversation.

The first time, Chief interviews you:

1. **Empty your head.** Say everything you owe, plan or worry about, in any order: "I need to renew my passport, plan Mom's birthday, and find out why the car is making that noise." You can paste a list from another app too. Chief asks about parts of life you left out until you run dry.
2. **Agree on the map.** Chief sorts your list into areas, the parts of life you keep up (Home, Health, Work), with the projects and next steps in each. Nothing is filed until you say yes.
3. **See your first agenda.** Chief asks about the few things that were unclear, then shows what needs you.

You can stop at any point: what you said is saved, and `/interview` picks it up again. After that, tell Claude how you work as it comes up ("Never suggest calls before 10"). It saves such rules in `.docket/space.md` and follows them in later sessions.

## Use it day to day

Just talk. Claude matches what you say to a workflow, or you can type its command.

| When | Say | Or type |
|---|---|---|
| You sit down | "What needs my attention?" | `/agenda` |
| You want a plan | "I have an hour and low energy. What should I do?" | `/agenda` |
| You look ahead | "How does my week look?" | `/agenda week` |
| Something comes up | "I promised to send Sam the photos" | `/capture` |
| You finish something | "I paid the water bill" | |
| You settle a question | "We're going with Ace Plumbing because they can come this week" | `/decide` |
| Too much is on your mind | "Let me do a brain dump" | `/interview` |
| Files pile up in `Inbox/` | "Clear my inbox" | `/clarify` |
| The lists feel stale | "Let's do a review" | `/review` |
| Many open actions to sort | "Triage my open actions" | `/triage` |
| Your rules for Claude have piled up | "Prune my rules" | `/prune` |

You can also ask about the past: "What am I waiting on?", "Why did we choose Ace?", "Where is my W-2?"

### Habits that make it work

- **Capture at once, even if it is vague.** Claude turns it into a next step.
- **Do a review now and then.** There is no set day. It finds projects with no next step, people who have not replied, and things you keep putting off, and shows each as a card on a keyboard page. Claude learns from the answers that differ from its suggestion. The agenda reminds you when 14 days have passed since the last one.
- **Run `/interview` again now and then.** Claude looks at what your space holds and asks about what may be missing: a quiet area, loose ends of a project you just closed, a date coming up. A finished review reminds you.
- **Give a deadline only when the date is real.** Claude never invents one, so a deadline in your agenda means something.
- **Say why.** Your reason goes into the history, where you can find it months later.
- **Use `Inbox/` as a drop box.** Save scans, PDFs and notes there from any app, then have Claude file them.
- **Correct Claude once.** If the correction should last, ask it to add the rule to `.docket/space.md`.

### What Claude does without asking

Claude files, renames, tags, and closes what you say is done. It asks before it drops a commitment, creates an area or deletes a file. If it gets something wrong, say "undo that".

## When you want more

### Hand off bigger work

Ask Chief to delegate research, a decision to prepare, or code: "Have a delegate compare heat pumps for the house." Chief writes a brief. Then run `docket delegate <id>` in another terminal, which opens a Claude session on that brief. It runs on your default model, or on `delegate_model` in `.docket/config.toml`; `--model <name>` picks another for one brief, and `--resume` keeps it. If your terminal can be driven by commands or a skill, tell Chief how to open a new one, and it does that for you; it saves the way in a small script, `.docket/terminal.sh`.

For code, the session opens in the repo it changes: Chief creates a git worktree there and runs `docket delegate <id> --in <worktree>`. The session follows that repo's instructions, commits in the worktree, and pushes only when you tell it to. It can read your space but edits only its brief there without asking. If you have a way you like to make or reuse worktrees, tell Chief once.

The delegate writes its report in the brief and tells you there, without interrupting Chief. When you are satisfied, tell it "done". Chief then files the next steps and closes the item.

### See your calendar in the agenda

Ask Chief: "Show my calendar in the agenda." It asks which calendars to leave out, then sets it up. The agenda shows today's events; ask "How does my week look?" for the next 7 days. There are two ways:

- **The Calendar app on a Mac**: read straight from the app's local database, so it is always current. This covers any account the app syncs, Google included. Your terminal needs Full Disk Access.
- **Google Calendar through a connector** (an MCP server) you set up in Claude: Chief reads it again when its copy is more than an hour old.

Docket only reads the calendar, and when it cannot, the agenda says so.

### Watch Slack, email and more

**Scout** is a second Claude session that checks your sources and picks out what needs you. Describe each source in `.docket/scout.md`, in plain words:

```
### Slack #infra
interval: 10m
Read #infra. Actionable: a question to me, or a decision I own. Skip bot posts.
```

Then run `docket scout` in another terminal. When Scout is not running, the agenda asks whether to open it, and Chief does so if it knows how to open a terminal. Urgent findings reach you at once; the rest wait for a break in your work. It gives a big read, such as a week of long threads, to a subagent, so its own context stays small. Scout can read only what your Claude session can reach, such as local folders and the connectors you set up. It is told never to reply or change anything there; your Claude Code permissions are the hard limit. It runs only while its session is open, on Sonnet to save tokens; `scout_model` in `.docket/config.toml` sets another model, and `docket scout --model <name>` picks one for a single run.

To let Scout sleep at night, add `quiet: 22:00-07:00` at the top of `.docket/scout.md`. It checks nothing in those hours, then catches up, so an urgent finding waits until morning. Put `quiet: off` under a source that cannot wait.

Scout also suggests a review when one is due, in case Chief stays open for weeks. To change the 14 days for both Scout and the agenda, set `review_days = 14` in `.docket/config.toml` to another number of days, or to `0` for never. A `review:` line in `.docket/scout.md` still works when `review_days` is not set.

## Your files

```
~/docket/
  Inbox/                     drop anything here
  Home/
    area.md                  an area: something you keep up
    Kitchen repair/
      project.md             a project: an outcome with an end
      Call Ace Plumbing.md   an action: one next step
      quote.pdf              a file, beside what it concerns
  People/Dana Lee.md         what Claude should know about Dana
  Resources/                 topics you keep notes on
  about-me.md                how you work
  _archive/                  closed projects
  AGENTS.md                  docket's instructions to Claude; upgrades rewrite it
  .docket/
    space.md                 your rules for Claude in this space
    scout.md                 what Scout watches
    sources/                 scripts that read those sources, where one is needed
    terminal.sh              how Claude opens a terminal here, if you set it up
    delegate.md              docket's rules for delegates; upgrades rewrite it
    config.toml              settings
```

You can open and edit any of it yourself, except `AGENTS.md` and `.docket/delegate.md`: put your own rules in `.docket/space.md`. Finder hides `.docket/`; press Cmd+Shift+. to show it, or ask Claude to make the change. After you edit, run `docket commit "<reason>"`.

- **Privacy:** the files stay on your computer, but Claude reads them to help you, so their contents go to your model provider. Don't store passwords; write where they live instead. `docket init` and `docket commit` refuse text that looks like a secret, but do not rely on it to catch every one.
- **Backup:** git here is local history, not a backup, and it skips PDFs, images and office files. Keep the space in a backed-up folder, such as iCloud Drive. In iCloud Drive, right-click the space in Finder on the Mac that writes to it and choose **Keep Downloaded**: if iCloud removes the local copy of a file in `.git` to save space, git can fail.

## Commands

Claude runs most of these for you. They also work by hand, from anywhere in the space or with `-C <space>`.

| Command | Does |
|---|---|
| `docket today` | Shows what is due, what has started, and what you could do next |
| `docket upcoming` | Shows dates in the next 30 days, then the next date in each area; `--all` covers every date |
| `docket waiting` | Shows what you are waiting on, longest first |
| `docket review` | Runs the review checks |
| `docket cards <file>` | Serves a page of decision cards that `/review` and `/triage` prepare, and prints each answer |
| `docket done <id>` | Closes an item; a repeating action gets its next date |
| `docket cancel <id>` | Drops an item and archives it |
| `docket defer <id> <date>` | Moves a start date: `fri`, `+2w`, `2027-01-10` |
| `docket commit "<reason>"` | Checks and saves your edits |
| `docket chief` | Opens Chief; `--resume` returns to it |
| `docket scout` | Opens Scout; `--resume` returns to it |
| `docket delegate <id>` | Hands an action to a new Claude session and opens it; `--resume` returns to it, `--model` picks its model, `--in` opens it in another repo's worktree |
| `docket init [dir]` | Creates a space |
| `docket upgrade` | Brings a space up to the installed docket and prints what changed |

`docket --help` lists every field a file can have. Settings, such as how soon a deadline shows or the port of the decision cards page (`cards_port`), are in `.docket/config.toml`. Sessions in a space open in Claude Code's focus view, which shows only your last prompt, a one-line summary of the work and the response. It needs the fullscreen renderer (`/tui fullscreen`). Run `/focus` to switch it in one session, or set `viewMode` to `"default"` in `.claude/settings.json` to turn it off. docket also turns off Claude's own memory here, since what it learns belongs in your files, and lets the `@` file picker show PDFs and scans; these are `autoMemoryEnabled` and `respectGitignore` in the same file. To have Claude Code compact long conversations earlier, which saves tokens but can lose detail, set `autoCompactWindow` in `.claude/settings.local.json`.

## Upgrade

```
brew update && brew upgrade --cask docket
docket -C ~/docket upgrade
```

Or run only the first: the next agenda offers the upgrade, and Chief does the rest. The second command updates Claude's instructions in your space: `AGENTS.md`, `.docket/delegate.md` and docket's skills. It keeps `.docket/space.md`, `.docket/scout.md` and your own skills. It prints what changed in each version you skipped, from [CHANGELOG.md](CHANGELOG.md), and what to do next.

Spaces made before v0.9.0 kept `local.md` and `scout.md` at the top level. The same command moves them to `.docket/space.md` and `.docket/scout.md` with your text unchanged. Then restart Chief and Scout, with `docket chief --resume` and `docket scout --resume`, so they use the new paths.

## Develop

With [mise](https://mise.jdx.dev/):

```
mise run test
mise run build
mise run install            # copies docket to ~/.local/bin and adds a dkt alias
```

[CONTEXT.md](CONTEXT.md) defines the terms. The design is in [ADR 0011](docs/adr/0011-a-space-is-a-git-folder-of-markdown.md), as revised by the [later ADRs](docs/adr/).

To release, add a section for the version to [CHANGELOG.md](CHANGELOG.md), then push a `v*` tag. The Release workflow publishes the binaries with that section as the notes, and updates the cask in [homebrew-docket](https://github.com/joshgummersall/homebrew-docket).
