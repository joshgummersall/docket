---
name: review
description: "Run the docket review: nine checks, each finding a decision card on a keyboard page. Use when the user asks for a review of their space, or agrees to one Chief suggested. Not for reviewing code."
---

Load the `docket` skill if it is not loaded, and read its `cards.md`: it says how to write, run and apply cards. In one step, run `docket review`. It prints nine checks, each a list of findings. If it warns of uncommitted changes, find out what they are and commit them or ask first.

Check 1 (Inbox) goes to `/clarify`, which needs real dialog; do it first. For checks 2 to 9, make one card for each finding in one file, `.docket/review/cards-<date>.json`, in check order, with the check's number in `project` ("3 Waits"). Skip a check whose list is empty. Say the set and its size in one line.

Cards for each check (`rec` is your suggestion; the options are the card's `options`):

2. **Projects with no next action**: `draft` is the next physical action you propose. Options: `accept` (text: the next action, editable), `someday`, `done`, `cancel`.
3. **Waiting too long**: `draft` is the follow-up message to the person (read their `People/` file first). Options: `keep-waiting`, `follow-up` (text), `new-action` (queued). For a delegate (waiting on `<name>-delegate-<id>`), read its `## Report`: with one, options `accept` and `keep-waiting`, and close the item if they already accepted it (`AGENTS.md`, Delegates); without one, message the session by name and ask where it stands before you build the card.
4. **Deadlines**: `on-track`, `break-down` (queued), `renegotiate` (queued). Moving a deadline is the user's call.
5. **Deferred 3+ times**: `keep`, `drop`, `break-down` (queued), `record-decision` (queued).
6. **Stale projects**: `keep`, `someday`, `done`, `next-action` (text; `draft` is your proposal).
7. **Decisions due for review**: `context` shows the decision and `git log` on its project since. Options: `holds` (a new `revisit:` date, input `date`), `holds-no-date`, `changed` (queued: run `/decide`, which replaces the old one).
8. **Someday**: one card for each someday item. Options: `keep-someday`, `activate`, `cancel`.
9. **Areas**: for each area with nothing active, a `note` card with `id` the area's id: `nothing-missing` and `capture` (text; what is missing).

Apply the moves as `cards.md` says, plus:

- `accept`, `next-action`, `capture`: create the action with the text as its title, in the project or area, and commit. `new-action`, `break-down`: queued; ask for the wording in chat, then create it (after `break-down`, ask whether the original stays).
- `follow-up`: print the text and offer to copy it; never send it. Keep the wait unless the user says otherwise.
- `keep-waiting`, `on-track`, `keep`, `keep-someday`, `nothing-missing`: change nothing.
- `holds`: `docket defer <id> <date> -m "<reason>"`. `holds-no-date`: remove `revisit:` and commit. `renegotiate`, `record-decision`, `changed`: queued.
- `activate`: remove `state: someday`, commit. `drop` and `cancel`: `docket cancel`.

Done when every card has an answer or the user stops. Then write today's date (`YYYY-MM-DD`, from `docket today`) as the only line of `.docket/review/last-review` and run `docket commit "review done" --actor agent` (say "review stopped at check <n>" if the user stopped early); Scout and the agenda suggest the next review from that date. Finish with what changed (commit hashes) and anything left open.
