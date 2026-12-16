# Changelog

One section per release, newest first, written for Chief: `docket upgrade` prints the sections between a space's version and docket's, and the release page shows the newest.

## 0.13.2

The agenda comes up faster.

### What changed

- The agenda skill has a script, `.claude/skills/agenda/gather.sh`, that prints everything the agenda needs in one command. Chief writes the agenda from that and looks nothing else up.
- A fresh Chief shows the agenda first and opens Scout after it.

### Watch for

- Claude Code may ask once for permission to run the script.

### After upgrading

- If `.docket/space.md` says to open Scout before the agenda, or has its own commands for gathering the agenda, offer the user to remove that.
- Read the new `AGENTS.md` and agenda skill: this session still holds the old ones. A fresh `docket start` does the same.

## 0.13.1

docket no longer sets when Claude Code compacts a conversation.

### What changed

- `docket init` and `docket upgrade` no longer add `autoCompactWindow` to `.claude/settings.json`. Claude Code's own default applies, unless the user sets a value.

### After upgrading

- If `.claude/settings.json` has `"autoCompactWindow": 150000`, which docket 0.12.0 or 0.13.0 added, delete that line and commit, unless the user wants to keep it. `docket upgrade` leaves it in place.
- A user who wants early compaction can set `autoCompactWindow` in `.claude/settings.local.json`, on each machine.

## 0.13.0

`docket upgrade` brings a space up to the installed docket and prints what changed.

### What changed

- `docket upgrade` replaces `docket init --force`, which is gone. `docket init` now only creates a space.
- The space records its docket version in `.docket/version`. When the installed docket is newer, `docket today` says so, and the agenda offers the upgrade.
- `docket upgrade` prints these notes for every version the space skipped and keeps them in the commit message.
- An older docket refuses to upgrade a space that a newer one has upgraded.

### After upgrading

- If `.docket/space.md` or `.docket/scout.md` mentions `docket init --force`, change it to `docket upgrade`.
- Read the new `AGENTS.md`: this session still holds the old one. A fresh `docket start` does the same.

## 0.12.0

Chief starts fresh each day, compacts earlier and loads less.

### What changed

- Claude Code compacts every session in the space near 150k tokens: `"autoCompactWindow": 150000` in `.claude/settings.json`. A value already there is kept.
- `docket start` each day is the normal way in; `--resume` is for a crash or a restart. Chief says once, at a break, when a fresh start is due.
- A fresh Chief opens Scout only when Scout is not running.
- Bulky reads (long PDFs, long transaction lists, web research) go to a subagent that returns the answer and the sources.
- The `docket` skill no longer repeats `AGENTS.md`, and the agenda and Scout no longer load it.

### Watch for

- Compaction can drop detail that was never filed. File as you go.

### After upgrading

- File anything that only the conversation holds, then tell the user they can close this session and run `docket start`, which loads the new manual and settings.

## 0.11.0

Scout and the agenda use fewer tokens.

### What changed

- Scout sleeps until its next source is due. Sources due together share one wake.
- A source with 3 empty checks in a row is checked half as often, and after 6 a quarter as often, never past 2 hours. A finding resets it.
- Scout runs on Sonnet. `scout_model` in `.docket/config.toml` sets another model; `""` means the user's default.
- `docket upcoming` shows the next 30 days; `--all` lists every date.

### Watch for

- An urgent item in a quiet source can arrive later: a 10-minute source can stretch to 40 minutes. `backoff: off` in that source in `.docket/scout.md` stops it.

### After upgrading

- Restart Scout: close its session and run `docket start --scout`. Until then the agenda reports it as down, because its heartbeat changed.
- The text at the top of `.docket/scout.md` is the user's, so the upgrade leaves it. If it still says that Scout wakes at half the shortest interval, offer to correct it.
