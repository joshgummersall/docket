# Reviews run at any time, and the agenda plans the day

`/today` and `/agenda` read the same lists and answered nearly the same question, and the `today` skill changed files while the `docket today` command only showed them. The review was named for a week it does not need. Josh asked to fold `/today` into `/agenda`, to run a review whenever he wants, and suggested that Scout propose one every so many days (2026-12-15). Revises ADR 0012, ADR 0021 and ADR 0022; no new commands, kinds or fields.

## Decision

- **`/today` is gone.** `/agenda` has a "Plan the day" section, used only when the user asks. It suggests three to five actions and changes nothing; it sets start dates only when the user says to put the picks on today. The agenda itself stays read-only, with one format. The `docket today` command stays.
- **`/weekly-review` is `/review`**, with no schedule. ADR 0022 avoided that name because Claude Code's `/code-review` has the alias `/review`. Tested on Claude Code 2.1.347 in print mode (`claude -p /review`): the project's skill runs, not the alias. The documentation does not cover this case. `/code-review` keeps its own name.
- **A review leaves its date** in `.docket/last-review`, committed, even when it changed nothing else or stopped early.
- **Scout suggests a review** when `review:` in `.docket/scout.md` (14 days when missing, `off` to stop) has passed since the last review and since its last suggestion, which it keeps in `.docket/scout/review-suggested`. It is an ordinary queued finding, so Chief offers it at a break, and a declined one returns only after the same wait.
- `init --force` removes the `today` and `weekly-review` skill folders.

## Consequences

- With no sources, Scout does not run; only the agenda suggests a review (see the revision).
- If Claude Code later gives its alias precedence, typing `/review` would start a code review; asking for a review in words should still work.

## Considered options

- **Rename `/today` to `/plan-day`.** Rejected: it keeps a separate skill for a follow-up to the agenda.
- **Read the last review from `git log`.** Rejected: a review with no findings commits nothing, and commit reasons are free text.
- **A setting in `config.toml`.** Rejected: docket would carry a value only Scout reads; `scout.md` already holds its intervals.

## Revision: the agenda suggests a review too (2026-12-15)

Josh asked that `docket start` nudge a review when he has not done one in a while. The agenda, which `start` opens with, ends with one line when a review is due, by the same `review:` setting and `.docket/last-review` date as Scout. It covers spaces where Scout does not run. Scout keeps its suggestion for a Chief that stays open for weeks without a new agenda. When both apply, the agenda shows one line and deletes Scout's queued file. The rule is in the skill, not the start prompt, so the agenda reads the same whenever it is asked for.
