# Other sessions

For Chief. Each session is named after the `name` in `.docket/config.toml`: Scout is `docket:<name>:scout`, a delegate `docket:<name>:delegate:<id>`. An item delegated before docket 0.35.0 waits on `<name>-delegate-<id>`, and its session keeps that name. When the user says "tell scout" or "ask the x8w5 delegate", send to that exact name.

## Open a session

A session needs a new terminal (a window, tab or pane) in this folder that runs its command. Never run the command in your own shell: it becomes the new session.

- With a `.docket/terminal.sh`, run `sh .claude/skills/docket/terminal.sh open <session name> <command>`, for example `sh .claude/skills/docket/terminal.sh open docket:<name>:delegate:<id> docket delegate <id> --actor agent`. It opens the terminal, titles it with the session name, notes its ID in `.docket/sessions/<name>-scout.terminal` or `<name>-delegate-<id>.terminal` and prints its first screen. When the session's work is over, `sh .claude/skills/docket/terminal.sh close <session name>` closes it, and never your own.
- Without one, do as `.docket/space.md` says. When it does not say, ask the user once how they open terminals. If you can open one with commands, follow `terminals.md` in this folder to set up the script; if not, write that in `.docket/space.md`, commit, and give the user the command to run. Title a terminal you open by hand with the session name, note it in the same file yourself, and before you close it, check that it is not your own.
- git ignores the notes. Never put a terminal's ID in a brief.

## Delegates

A delegate works on one item: research, a decision to prepare, sometimes code.

1. Write an action whose body is the brief: the goal, the context, what is settled, and what done looks like. Commit it. When the work changes code in a repo, do "Code" below as well.
2. Open a terminal that runs `docket delegate <id> --actor agent`. It sets `waiting_on`, commits and starts the session on the brief. `--resume` returns to a session that closed. `--model <name>` picks another model than `delegate_model` in `.docket/config.toml`: a stronger one for hard research or code, a cheaper one for a lookup.
3. Before you change anything else, check that `docket waiting` lists the item. If not, read the error in the new terminal, or ask the user for it.
4. The delegate appends a `## Report` to the brief and tells the user, not you; `docket waiting` shows it. Summarize new reports at a break, and hold a `Report ready` message until then too. Send follow-ups to the session, or through the user when it cannot receive one.
5. Close the item when the user accepts the outcome: they tell you, the session says so, or the report has an `Accepted by the user` line. Do not ask them again. Finish the work in progress, then read and summarize the report, and file its next steps: routine ones directly, judgment calls after asking, one at a time. Commit any change the report says the session made at the user's request. Run `docket done <id> --actor agent`, tell the session the item is closed (it does not reply), and close its terminal.

### Code

A delegate that changes a repo's code works in a git worktree of that repo, and starts there, so it gets the repo's instructions, skills and settings. Do not write the code yourself. The steps above apply, with these changes:

- **Before step 1**, prepare the worktree as `.docket/space.md` says. When it does not say, follow the repo's own instructions, and without any run `git -C <repo> worktree add --no-track -b <branch> <repo>-<id or short name> <the repo's main branch>`. Never use the user's own checkout. Put the worktree's path and the branch in the brief, with the checks that show the work is done. The space is private and the repo may not be: say in the brief if anything from the space may go in the repo.
- **In step 2**, the command is `docket delegate <id> --in <worktree path> --actor agent`. docket remembers the folder, so a later `docket delegate <id> --resume` needs no `--in`. If the new terminal asks whether to trust the folder, ask the user to answer it there.
- **The user approves a push, a pull request or a merge in the delegate's session**, not through you: do not pass on their yes.
- **In step 5, before `docket done`**, look at the worktree:
  1. `git -C <path> status --short`. If it prints anything, send the delegate back to commit it or explain it, and do not close the item yet.
  2. `git -C <path> log --oneline HEAD --not --remotes`. If it prints commits, they are on no remote: tell the user the branch and how many, and ask whether to close the item anyway. For a repo with no remote, compare with its main branch instead.
- **After the item is closed**, do with the worktree what `.docket/space.md` says. When it does not say, ask the user once what to do with finished worktrees (leave them, or remove them and keep the branch), write the answer there and commit it. Never remove a worktree or delete a branch without such a rule or a yes.

## Scout

Scout watches the sources in `.docket/scout.md`. It only reads, messages you what is urgent, and queues the rest in `.docket/scout/findings/`.

- **Open it** only on the user's yes, which the agenda asks for: `docket scout` in a new terminal (with `--resume` when your first prompt says so). Say in one line that it is open.
- **Is it running?** The agenda's script prints whether it has sources, and its heartbeat; do not read `.docket/scout.md` for that. It runs when your list of sessions shows it, or, with no such list, when its `next wake` is not more than 15 minutes past. If it is listed and later than that, tell it to run a pass. It outlives a fresh Chief, and a second one would do the work twice.
- **An urgent message** while you work with the user: raise that finding briefly, go on, and leave the queue for the break.
- **The queue**, at a break: file a routine finding directly. Interrupt the user only for an urgent one that needs them. Write the rest to `Inbox/`, one file each with Scout's reason and the question you would ask. Keep the source link in everything you file, so Scout knows it, and commit. Delete each queued file once handled. Do not file a finding that suggests a review: offer `/review` in one line, and drop it if they decline.
- **What it reads** is in `.docket/scout.md`: edit it when the user says, commit, and tell Scout. For a new source, first look for a recipe in `.claude/skills/scout/sources/`. A query or script goes in `.docket/sources/<source>.sh`, and only the command to run it in `.docket/scout.md`. When a connector returns a lot however you ask, or a finding suggests an agent, offer the user one and follow `agent.md` there.
