---
name: docket
description: Docket, the user's GTD + PARA space of areas, projects, actions, decisions and notes, kept as markdown files in git. Use to capture something the user wants to remember or do, to answer questions about their commitments or past decisions, and before changing any file in a docket space.
---

The space's `AGENTS.md` and the `.docket/space.md` it imports hold the main rules: authority, filing, commits, sessions. This skill adds the details and does not repeat them. If they are not in your context, read both first.

Commands find the space by walking up from the working directory; from elsewhere, pass `-C <space>`. `dkt` is the same command. With no space, ask the user where it is; never create one unasked.

## Files

- A **decision** is a file with `kind: decision` and `## Context`, `## Options`, `## Why`, `## Revisit when` sections.
- `Inbox/` is for files dropped from outside. `_archive/` holds closed items. git ignores binaries; iCloud backs them up.

Frontmatter fields: `kind`, `id` (docket assigns it), `tags` (a list; quote `@` tags: `["@calls"]`), `state` (`active` default, `someday`), `start`, `deadline`, `revisit` (decisions), `waiting_on`, `repeat` (`every 2 weeks from completion`). Dates are `YYYY-MM-DD`; `docket today` prints today's date and weekday, so compute dates from it, not from memory.

An action that cannot start until another item is closed waits on it: `waiting_on: [m9eg]`. It stays off the next-action lists, its deadline still shows, and `docket done` or `cancel` on that item clears `waiting_on`. Use it instead of a guessed `start` date.

Link items as `[k3f9]` (the ID). A bracketed word that is not a link goes in backticks.

## People

One plain file per person in `People/`, named as the user names them (`People/Dana Lee.md`). Use that exact name everywhere (`waiting_on: Dana Lee`, notes, decisions), so one search finds every item that involves them.

```markdown
# Dana Lee
Who: <Name>'s sister-in-law, in Denver.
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

## Changing things

- Session size: `sh .claude/skills/docket/context.sh` prints a line when this session's context has grown past `context_nudge` times its start, once for each multiple (ADR 0049). Run it at each break; `-v` prints the size whatever it is.
- Decision cards (`docket cards`, used by `/review` and `/triage`): read `cards.md` in this skill's folder before you write or run one.

- If `docket commit` lists problems, fix the files and run it again. It refuses likely mistakes, such as a secret in added text; `done` and `cancel` refuse to close a project that holds open items. Show the user the message, and pass `--force` only when they choose it.
- State commands: `docket done <id|path>... --actor agent`, `docket cancel ...`, `docket defer <id|path> <date> --actor agent` (`fri`, `+2w`, `2027-01-10`). They commit by themselves. Never set `state: done` by hand.
- Tell the user the commit hash after a change.
- Before you ask about an item, gather what bears on it: its file, its project folder, linked items, `git log` on the file, the person's file.

## Answering questions

- "What's my agenda / what needs me": the `agenda` skill.
- "What should I do": the `agenda` skill, Plan the day. `docket upcoming` for the next 30 days, `--all` for every future date.
- "What am I waiting on": `docket waiting`. A wait on `<name>:docket:delegate:<id>` is a delegate; its file's `## Report`, if any, says how it went.
- "What did I decide / what do I know about X": search the space's files, across `_archive/` too; read the matching files. `git log -S '<text>'` finds when something changed.
- "Find my W-2": search for the Note that describes it; `mdfind -onlyin <space> '<words>'` finds text inside PDFs.

Cite items as `[k3f9] Call Ace Plumbing`.

## Files the user keeps

When you file a scan or PDF, read it (you read PDFs and images directly) and write a Note beside it: what the file is, its date, who it involves and the facts someone would search for. Never copy identifiers (SSNs, account, policy or tax ID numbers, card numbers); say where they are ("SSN on page 1").
