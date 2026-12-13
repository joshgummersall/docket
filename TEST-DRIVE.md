# Test-driving docket

About 15 minutes. Everything runs in a throwaway space first.

## 1. Build (2 min)

```sh
mise run test
mise run install    # ~/.local/bin/docket and ~/.local/bin/dk
docket --version
```

## 2. A space by hand (5 min)

```sh
docket init /tmp/docket-try && cd /tmp/docket-try
mkdir -p 'Home/Kitchen repair'
printf -- '---\nkind: area\n---\n' > Home/area.md
printf -- '---\nkind: project\ndeadline: 2027-01-10\n---\nFix the leak.\n' > 'Home/Kitchen repair/project.md'
printf -- '---\nkind: action\ntags: ["@calls"]\n---\n' > 'Home/Kitchen repair/Call Ace Plumbing.md'
printf -- '---\nkind: action\nrepeat: every month\nstart: 2026-12-15\n---\n' > 'Home/Pay rent.md'
docket commit 'set up home'
docket today
```

| Try | Command |
|---|---|
| A repeat | `docket done 'Home/Pay rent.md'`, then look at `Home/_archive/` and the new `Home/Pay rent.md` |
| Hide something until Monday | `docket defer <id> mon` |
| Wait on someone | add `waiting_on: Dana` to an action, `docket commit 'waiting on Dana'`, then `docket waiting` |
| A safety check | `docket cancel 'Home/Kitchen repair'` while it holds an open action |
| A validation error | add `deadine: 2027-01-01` to a file and `docket commit x` |
| History and undo | `git log`, `git revert HEAD` |
| A handoff | write a brief in an action's body, `docket commit brief`, `docket handoff <id>`, then read the file and `docket waiting` |
| Update the scaffold | `docket init . --force`, then `git show HEAD` |

## 3. The Claude loop (8 min)

Install the plugin once (`/plugin marketplace add <this repo>`, `/plugin install docket@docket`), then run `docket start` **in `/tmp/docket-try`**: it opens the main thread, `docket-try-main` (the `name` in `.docket/config.toml`). `docket start --resume` returns to it. The space's `CLAUDE.md` tells Claude its role.

1. Tell Claude a few things on your mind. It files each one where it belongs and commits.
2. Drop a file in `inbox/` (a PDF, a note), then `/docket:clarify`.
3. `/docket:today 2 hours, low energy`.
4. `/docket:decide` after talking through a choice.
5. `/docket:review`.
6. Ask Claude to hand off some research; open the session it names with your cmux skill, and watch the report come back.
7. `git log --format='%h %s · %(trailers:key=Actor,valueonly)'` shows who changed what and why.

## Go live

`docket init` a real space (an iCloud Drive folder works: one device writes it). The old SQLite database stays where it is; Claude moves its items by hand, keeping their IDs (ADR 0011).

## What to watch for

- Does `today` with Anytime at the end give Claude what it needs, without `docket context`?
- Does Claude ask on the right things (judgment calls) and act on the rest?
- Do validation errors from `commit` say clearly what to fix?
