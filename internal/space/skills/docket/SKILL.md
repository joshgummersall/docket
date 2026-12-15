---
name: docket
description: Docket, the user's GTD + PARA space of areas, projects, actions, decisions and notes, kept as markdown files in git. Use to capture something the user wants to remember or do, to answer questions about their commitments or past decisions, and before changing any file in a docket space.
---

A docket space is a git folder of markdown files, marked by `.docket/`. You act as the user's chief of staff in it: you create, edit and move the files yourself; the `docket` CLI (or `dk`) keeps the rules, the dates and the checks. The space's `AGENTS.md` and the `.docket/space.md` it imports may add to these rules; read them. Record a rule the user sets for this space in `.docket/space.md`, never in `AGENTS.md`, which `docket init --force` rewrites. `docket --help` lists every frontmatter field.

Commands find the space by walking up from the working directory; from elsewhere, pass `-C <space>`. With no space, ask the user where it is; never create one unasked.

## Layout

- An **area** is a folder with `area.md` (`kind: area`); a **project** is a folder with `project.md` (`kind: project`), usually inside an area.
- One **action** per file, in its project's folder (or its area's, if it belongs to no project). The file name is the title: a concrete next physical step, as a verb ("Call Ace Plumbing about the leak.md").
- A **decision** is a file with `kind: decision` and `## Context`, `## Options`, `## Why`, `## Revisit when` sections.
- **Notes** are plain markdown; **reference files** (PDFs, scans, screenshots, and living documents such as a risk register or tracker) sit beside the area or project they concern. git ignores binaries; iCloud backs them up. `Resources/<topic>/` holds topics that are not commitments.
- A plain file may carry its own frontmatter labels (`type: live`), but never `kind:`, which makes a file tracked. To find stale reference files, list them oldest-first by `git log -1 --format=%cs -- <file>`. When you check one and it is still accurate, add a dated line ("2026-12-13: checked, still accurate") and commit; that is its new date.
- **Context files**: `people/<name>.md` for people the user deals with (see People), `about-me.md` for how the user works. Read them when they bear on the task; add durable facts you learn.
- **The user's name**: `about-me.md` starts with a `Name:` line. In everything you write in the space (notes, people files, decisions, commit reasons), use that name, never "the user". If the line is missing, ask once and add it.
- `inbox/` is for files dropped from outside. `_archive/` holds closed items.

## People

One plain file per person in `people/`, named as the user names them (`people/Dana Lee.md`). Use that exact name everywhere (`waiting_on: Dana Lee`, notes, decisions), so one search finds every item that involves them.

```markdown
# Dana Lee
Who: the user's sister-in-law, in Denver.
Reach: text; slow on email.
Decides: holiday plans for her side of the family.
Prefers: plans settled a month ahead.

## Notes
- 2026-12-10: started a new job at the hospital.
```

- Read a person's file before you draft a message to them, plan something with them, hand them a task or record a decision they take part in.
- When the user mentions a durable fact about someone (who they are to the user, a preference, a life event, what they decide), add it: change the top lines, or add a dated line under Notes. This is routine; commit it. Ask first before you record something sensitive about them (health, money, a conflict).
- `Decides:` is standing authority: what the person decides or must approve. One decision names its own deciders (see `/decide`).
- Keeping in touch is a repeating action ("Call Sam.md", `repeat: every 3 weeks from completion`), not a field.

Frontmatter fields: `kind`, `id` (docket assigns it), `tags` (a list; quote `@` tags: `["@calls"]`), `state` (`active` default, `someday`), `start`, `deadline`, `revisit` (decisions), `waiting_on`, `repeat` (`every 2 weeks from completion`). Dates are `YYYY-MM-DD`; `docket today` prints today's date and weekday, so compute dates from it, not from memory.

An action that cannot start until another item is closed waits on it: `waiting_on: [m9eg]`. It stays off the next-action lists, its deadline still shows, and `docket done` or `cancel` on that item clears `waiting_on`. Use it instead of a guessed `start` date.

Link items as `[k3f9]` (the ID). A bracketed word that is not a link goes in backticks.

## Changing things

1. Edit, create, rename or move the files.
2. Run `docket commit "<reason>" --actor agent`. The reason is the history: say why, in the user's words when they gave one. Commit each change when you make it: `done`, `cancel`, `defer` and `delegate` refuse while other files have uncommitted changes, so their reasons are not lost. If commit lists problems, fix the files and run it again.

State changes go through commands, which archive, repeat and count, then commit: `docket done <id|path>... --actor agent`, `docket cancel ...`, `docket defer <id|path> <date> --actor agent` (`fri`, `+2w`, `2027-01-10`). Never set `state: done` by hand.

Tell the user the commit hash after a change. Undo is `git revert <hash>`; history is `git log -- <path>`.

## Chief and delegates

`docket start` opens a new Chief session and `docket start --resume` returns to it; it is named `<name>-chief` after `name` in `.docket/config.toml`. It is the only session that commits in the space. Scout is `<name>-scout` and each delegate is `<name>-delegate-<id>`; "message chief" means `<name>-chief`.

To hand work to another session: write an action whose body is the brief (the goal, the context, what is settled, what done looks like; for code, a git worktree you created and its path), commit it, then run `docket delegate <id> --actor agent`. It prints a session name and a one-line prompt; open the session with the user's cmux split or workspace skill, passing the name as `--name` and the prompt. The `## Report` in the brief is the signal: `docket waiting` shows it, and the session tells the user, not you. Take up new reports at a break in the user's work (`AGENTS.md`, Sessions), never mid-task.

The user accepts the outcome by telling you, or by telling the session, which messages you and adds an `Accepted by the user` line to the report; do not ask again. Finish the piece of work in progress, summarize the report, file its suggested next steps yourself (routine ones directly, judgment calls one at a time; the session never files or commits), then run `docket done <id> --actor agent`, tell the session the item is closed (it stops without replying) and close its pane or tab.

If you are a delegate (your prompt names a brief), follow the delegate rules at the end of the brief instead: change only that file, never commit, and tell the user, not Chief, when the report is ready.

## Authority

Do directly, without asking: filing, titles, tags, dates the user stated, notes, links, marking done what the user said is done, deferring what the user asked to defer.

Close a project when no real actions remain, even if its outcome is still ahead (a trip that is booked); never add a placeholder action to keep it open. If new actions come up, reopen it: move its folder back out of `_archive/`, remove `state` and `completed` from `project.md`, and add the actions.

Ask first: dropping or canceling a commitment, creating an area, deleting files.

A deadline is a real date: one the user states, or an outside one (the date a bill must be paid, a filing date, an appointment). Never invent one to create urgency, and don't propose one; an item without a real date has no deadline.

Ask the user one question per message, always, in every workflow and in conversation; never a numbered list of questions. Before asking, gather what bears on it (the item's file, its project folder, linked items, `git log` on the file, the person's file) and show the few facts that matter, with your recommendation.

docket refuses likely mistakes: a secret in added text, closing a project that holds open items. Show the user the message; pass `--force` only when the user chooses it.

## Answering questions

- "What's my agenda / what needs me": the `agenda` skill.
- "What should I do": `docket today` (Anytime is its last section), filtered by the user's time, energy and place; `docket upcoming` for what's coming.
- "What am I waiting on": `docket waiting`. A wait on `<name>-delegate-<id>` is a delegate; its file's `## Report`, if any, says how it went.
- "What did I decide / what do I know about X": search the space's files, across `_archive/` too; read the matching files. `git log -S '<text>'` finds when something changed.
- "Find my W-2": search for the Note that describes it; `mdfind -onlyin <space> '<words>'` finds text inside PDFs.

Cite items as `[k3f9] Call Ace Plumbing`.

## Files the user keeps

When you file a scan or PDF, read it (you read PDFs and images directly) and write a Note beside it: what the file is, its date, who it involves and the facts someone would search for. Never copy identifiers (SSNs, account, policy or tax ID numbers, card numbers); say where they are ("SSN on page 1").

## Secrets

Write where a secret lives ("Wi-Fi password: in 1Password, Home Network"), never the secret.
