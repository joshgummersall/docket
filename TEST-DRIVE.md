# Test-driving docket

About 20 minutes from build to a first weekly review. Everything below runs in a **sandbox** first, so nothing touches your real database until you choose.

## 1. Build and install (2 min)

```sh
cd /Users/joshgu/src/github.com/joshgummersall/tmp-name   # rename the folder to docket whenever you like
mise run test       # all green
mise run install    # ~/.local/bin/docket and ~/.local/bin/dk
docket version
```

## 2. Try it in a sandbox (5 min)

```sh
export DOCKET_DATA_DIR=/tmp/docket-try   # database, views and mirror all go here
docket init

docket new area Home
docket new area Work
docket capture 'plumber kitchen leak'
docket capture 'renew passport' --tag @errands
docket capture 'idea: learn woodworking'
docket inbox
```

Open the views in cmux, side by side with the terminal. They live-reload after every command:

```sh
cmux markdown open /tmp/docket-try/state/views/today.md
cmux markdown open /tmp/docket-try/state/views/inbox.md
```

Things to try by hand (IDs are the `[xxxx]` codes in the output):

| Try | Command |
|---|---|
| Make a project with a deadline | `docket new project 'Kitchen repair' --parent <home> --deadline +5d` |
| File an inbox item under it | `docket set <id> parent=<project> bucket=active title='Call Ace Plumbing' +@calls` |
| Hide something until Monday | `docket defer <id> mon` |
| Wait on someone | `docket wait <id> Dana` |
| A repeating action | `docket new action 'Pay rent' --repeat 'every month' --start today` then `docket done <id>` |
| Edit a note in your editor | `docket new note 'Wi-Fi setup' --parent <home>` then `docket edit <id>` |
| See everything about one item | `docket show <id>`, `docket context <id>` |
| History and undo | `docket log`, then `docket undo <batch>` from any write's output |
| The review checks | `docket review` |
| A safety check | `docket archive <home>` while it holds open items: refused, unless `--force` |

## 3. Try the Claude loop (10 min)

Install the plugin once, from any Claude Code session:

```
/plugin marketplace add /Users/joshgu/src/github.com/joshgummersall/tmp-name
/plugin install docket@docket
```

Then, in a Claude session **started with `DOCKET_DATA_DIR=/tmp/docket-try` exported** (so Claude uses the sandbox too):

1. **Brain dump.** Tell Claude five or six things on your mind, then `/docket:capture`. Each becomes an inbox item with the repo and what you were doing.
2. **`/docket:clarify`.** Claude proposes outcomes for the obvious items in one list; approve or adjust in one reply. Then it asks about the rest **one at a time**, showing the context for each. Watch `inbox.md` empty and `projects.md` fill.
3. **`/docket:today 2 hours, low energy`.** Claude picks 3 to 5 actions; approve, and `today.md` updates.
4. **`/docket:decide`** after talking through any choice. Claude drafts Context, Options, Why and Revisit when, and proposes where to file it.
5. **`/docket:review`.** One finding at a time.
6. Ask in plain words: "what am I waiting on?", "what did I decide about the plumber?". The `docket` skill loads by itself.
7. **Audit Claude.** `docket log --by claude` shows every change Claude made and why; `docket undo <batch>` reverses any of them.

## 4. Go live

```sh
unset DOCKET_DATA_DIR
docket init                     # real database in ~/.local/share/docket
$EDITOR ~/.config/docket/config.toml
```

In the config:

- `backup_dir`: an iCloud Drive folder, such as `~/Library/Mobile Documents/com~apple~CloudDocs/docket-backups`. Then install the nightly job (it also refreshes Today after midnight): see the comment at the top of [docs/launchd/com.docket.nightly.plist](docs/launchd/com.docket.nightly.plist).
- `drop_dir`: an iCloud Drive folder for phone capture, such as `.../CloudDocs/docket-inbox`. On the phone, make a Shortcut: **Ask for Input** → **Save File** to that folder (Ask Where to Save off, file name e.g. the current date). Add it to the home screen or the Action button. The next docket command on the Mac captures it.

Open the real views in cmux: `cmux markdown open ~/.local/state/docket/views/today.md` (`docket render` prints the folder).

## What to watch for

These are the places I am least sure about. Your reactions here decide what to change next:

- **Clarify's batch-then-questions rhythm.** Is one approval for the obvious items right, or do you want to see each?
- **Claude's write authority.** Captures, its own notes and plain links happen without asking; everything else is proposed. Too strict, or too loose?
- **The views.** Are Today, Anytime and Projects the lists you look at? Is anything missing that Things 3 had?
- **The context bundle** (`docket context <id>`). Does it hold what you need to decide, without noise?
- **Friction in the CLI by hand.** Which commands do you mistype or wish were shorter?

## Known gaps

- Sequential projects (only the first action showing) are not built; every startable action shows in Anytime.
- On-disk views refresh after each docket write and nightly; between those, `docket today` in a terminal is always current.
- No Alfred workflow yet: `docket capture "{query}" --via alfred` in an Alfred Run Script action works today.
- A monthly repeat on the 29th to 31st moves to the 28th after February and stays there, because each instance is dated from the one before.
- Unattended Claude runs (overnight clarify) need the proposal queue from ADR 0003, deferred.
