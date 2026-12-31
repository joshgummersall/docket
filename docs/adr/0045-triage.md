# Triage: a skill and a command to go through open actions on a page

Josh built a `triage` skill in his own space and asked to ship it (2026-12-18). `/review` walks nine fixed checks, not the whole action list, and one chat question per item is slow for 60 or more open actions. He asked that Chief run a local server, open the page and watch its output, and said the rule that a command holds only what an agent cannot do was a default for the first design, not a limit. Revises ADR 0011, ADR 0012, ADR 0029 and ADR 0033: a fourteenth command; no new kinds or fields. ADR 0046 renames the command `docket cards` and lets review use it.

## Decision

- **A `triage` skill** (`.claude/skills/triage/`) chooses the set (the open actions by default; a project, state, age, deferral count or list when the user names one), writes a card for each with a suggested move and the context to decide, and applies the answers.
- **`docket triage <cards.json>` serves the cards.** It embeds the page, listens on 127.0.0.1 with a token in the address, opens the browser, and prints one line per answer on stdout: `<id> <move> [<date>] [(suggested <move>)] | <title> [| note: <text>]`, `<id> undo`, then `done <n>`. Chief watches the output (Monitor in Claude Code). The page also copies the lines at the end, for an agent that cannot watch (ADR 0065 removes this).
- **The command never changes the space.** Chief applies the answers, so every change is still a Chief commit with the user's words as the reason, and a cancel is still asked first (the card is the user's yes).
- **Moves:** Keep (change nothing), Done (already finished; `docket done`), Later (`docket defer`, `triage_later_days` days, 7 by default, in `.docket/config.toml`), Someday, Cancel, and Discuss (talk it through in chat). Keep and Later differ because Later moves the start date; Keep is the skip. Later counts as a deferral.
- **Undo (`U`)** steps back a card. Chief applies Done, Later, Someday and Cancel only after `done`, from the last line for each id, because a cancel cannot be taken back. Chief acts on Discuss lines while the user walks.
- **`.docket/triage/judgment.md`** holds the user's rules and the overrides (where the move differed from the suggestion). Chief reads it before each run. It lives outside the skill folder because `docket upgrade` replaces the skill folders; upgrade never touches it. git tracks it.
- **`docket init` and `docket upgrade` ignore `.docket/triage/cards-*.json`**, which hold item context.

## Consequences

- Some of docket is now a process, not only edits and checks. The rule in `AGENTS.md` changes to say so: a command holds a rule, date logic, or something an agent cannot be.
- A bulk run of Later adds deferrals, and `docket review` flags an action deferred three times. The count is true; a user who runs it often may see more flags.
- The server holds item titles and context in memory while it runs. It binds to loopback, checks the token and Host on every request, takes only JSON posts, and exits when done, when interrupted or after two idle hours (`--idle`).
- The page takes any free port unless `cards_port` in `.docket/config.toml` or `--port`, which wins, names one (Josh, 2026-12-30). A browser extension that takes over keys, such as Vimium, is turned off by address, and a rule for one address needs one port. 0.32.1 had Chief read the port in `.docket/space.md` and pass it; every session loads that file, and only docket needs the value, so 0.33.0 made it a setting. A port in use is an error, which tells Chief what to do: a silent fallback would escape the user's rule. A fixed path on any port was not chosen: Josh prefers one port.
- The run ends when the user sends the answers, on a screen after the last card, not at the last answer (2026-12-30). The server used to exit at once, so the last card had no undo, which ADR 0046 requires. The cost is one more key press.
- The page is one file with no dependencies, so it works offline.

## Considered options

- **A skill alone, with the answers pasted back.** Rejected: it costs a paste and lets Chief act only after the whole run. It stays as the fallback (until ADR 0065).
- **The server applies the answers.** Rejected: it would commit without Chief's reasons and skip the ask-first for a cancel.
- **A "Decision context" section on every action.** Not decided here: it would be a second copy of facts that goes stale. Revisit if Chief keeps rewriting the same context.
