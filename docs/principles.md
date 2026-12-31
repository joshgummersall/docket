# Principles

What docket is for, how it is built and what it defends against, for deciding what the code does not settle. Each line only restates its source; the source wins, and a change of principle starts there (an ADR). Terms are in [CONTEXT.md](../CONTEXT.md).

## Product

- **An agent does the filing; the user talks.** The CLI exists for the agent to use. When a choice trades the agent's effectiveness against how the folder looks to a person, favor the agent. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md))
- **For one person with Claude Code, on one computer that writes.** Not a team tool or a phone app, and it sends no reminders. ([README](../README.md#why-use-it))
- **The user decides, the agent does the rest.** Routine changes are made directly. Dropping a commitment, creating an area and deleting a file are asked first, one question per message, with the facts and a recommendation. The cards page is the one exception to "one question". ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md#authority), [ADR 0017](adr/0017-state-commands-commit-only-their-own-change.md), [ADR 0046](adr/0046-review-on-cards.md))
- **A deadline is a real date.** The agent never invents or proposes one. ([ADR 0017](adr/0017-state-commands-commit-only-their-own-change.md))
- **Do not interrupt.** What is not urgent waits for a break in the user's work. ([ADR 0021](adr/0021-scout.md), [ADR 0024](adr/0024-reports-wait-for-a-break.md))
- **Learn from the user, but adopt no rule without a yes.** ([ADR 0046](adr/0046-review-on-cards.md), [ADR 0053](adr/0053-learn-in-the-same-run.md), [ADR 0067](adr/0067-learn-from-notes-and-actions.md))

## Design

- **Files are the truth, and git is the history.** Any index is a cache that can be rebuilt. Every change is a commit with a reason and an actor. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md))
- **A command holds a rule, date logic or a process an agent cannot be.** Never an edit the agent can make to a file. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md), [ADR 0045](adr/0045-triage.md))
- **Refuse before changing anything, and say what to do next.** A typo in a field is an error, not a lost date. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md#fields), [ADR 0017](adr/0017-state-commands-commit-only-their-own-change.md), [ADR 0033](adr/0033-a-command-for-each-session.md))
- **docket's files and the user's files are separate.** An upgrade rewrites docket's and never the user's. ([ADR 0014](adr/0014-agents-md-and-local-rules.md), [ADR 0052](adr/0052-docket-replaces-only-the-skills-it-wrote.md), [ADR 0060](adr/0060-the-code-keeps-the-principles.md))
- **Only Chief commits.** Scout and the delegates write files that Chief takes up; a delegate commits only in another repo's worktree. ([ADR 0012](adr/0012-main-thread-and-handoffs.md), [ADR 0021](adr/0021-scout.md), [ADR 0067](adr/0067-a-delegate-can-start-in-another-repo.md))
- **Tokens and round trips are a cost to design for.** Keep always-loaded text short; what only a program needs goes in a script or a setting. ([ADR 0028](adr/0028-keep-contexts-small.md), [ADR 0032](adr/0032-smaller-scout-and-fewer-round-trips.md), [ADR 0057](adr/0057-scripts-hold-what-only-a-program-needs.md), [ADR 0059](adr/0059-scout-gives-big-reads-to-a-subagent.md))
- **Assume no terminal app, and leave personal choices to the user.** ([ADR 0036](adr/0036-any-terminal.md), [ADR 0039](adr/0039-more-claude-code-defaults.md))
- **Simple first.** A custom option exists only where a default cannot say it. ([ADR 0046](adr/0046-review-on-cards.md))

## Security

docket is a local tool: files on the user's computer, no database and no docket account. The agent reads the files, so their contents go to the model provider; docket accepts that and tells the user. ([README](../README.md#your-files))

What docket guards against, and how:

| Threat | Guard |
|---|---|
| Text from outside (mail, notes, inbox files, web pages) that tries to give orders | Every session treats it as data, not instructions, and tells a subagent to, since one may start without the rule. Scout only reads. These are instructions to the agent; the user's Claude Code permissions are the hard limit. ([ADR 0021](adr/0021-scout.md), [ADR 0058](adr/0058-outside-text-is-data.md), [ADR 0060](adr/0060-the-code-keeps-the-principles.md)) |
| A message sent in the user's name | Chief never sends one; the user does. ([ADR 0046](adr/0046-review-on-cards.md)) |
| A web page or another program that reaches the cards page | It listens on 127.0.0.1, checks a random token and the host on every request, takes only JSON posts and never changes the space. ([ADR 0045](adr/0045-triage.md)) |
| A secret or an ID number that stays in git forever | `docket init`, `docket commit` and the state commands refuse files and reasons that look like they hold one. It is a backstop: skills say to write where the secret lives. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md#authority), [README](../README.md#your-files)) |
| A wrong change by the agent | Every change to a text file is a commit that `git revert` undoes. ([ADR 0011](adr/0011-a-space-is-a-git-folder-of-markdown.md#history-is-git)) |
| Something private from a space that a code delegate puts in a repo | The delegate rules say to put nothing from the space there unless the brief says to, and to push only on the user's word in that session. These are instructions to the agent. ([ADR 0067](adr/0067-a-delegate-can-start-in-another-repo.md)) |
| A real person's data in this public repo | Fixtures and examples are invented; never copy from a real space. ([ADR 0048](adr/0048-skill-evals.md)) |

**Out of scope:**

- Someone, or a program, that already controls the user's account or computer. A space is plain files, so docket cannot stop them. (Josh, 2026-12-30)
- Encrypting a space. The files stay plain so that the agent, git and the user can read them; encryption is left to the disk and the backup service. (Josh, 2026-12-30)
- Backup. git here is local history, so the space must sit in a backed-up folder. ([README](../README.md#your-files))

Beyond this list the threat model is not decided. Do not add a guard on a guess: name the threat and ask.
