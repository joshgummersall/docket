---
name: review
description: "Run the docket review: nine checks, each finding a decision card on a keyboard page. Use when the user asks for a review of their space, or agrees to one Chief suggested. Not for reviewing code."
---

Load the `docket` skill if it is not loaded, and read its `cards.md`: it says how to write, run and apply cards. In one step, run `docket review`. It prints nine checks, each a list of findings. If it warns of uncommitted changes, find out what they are and commit them or ask first.

Check 1 (Inbox) goes to `/clarify`, which needs real dialog; do it first. For checks 2 to 9, make one card for each finding in one file, `.docket/review/cards-<date>.json`, in check order, with the check's number in `project` ("3 Waits"). Skip a check whose list is empty. Say the set and its size in one line.

Use the default moves (no `options`) unless the check below says otherwise. A finding that needs real dialog (break a project down, renegotiate a deadline, record or change a decision) is for `discuss`: the user presses C and you talk it through in chat.

2. **Projects with no next action**: `draft` is the next physical action you propose. Options: `next-action` (text), `keep` ("Keep as is": the project stays, with its deadline, and the finding returns next review), `someday`, `done`, `cancel`. Someday and cancel hide a deadline, so say so in `rec.reason` when the project has one.
3. **Waiting too long**: `draft` is the follow-up message to the person (read their `People/` file first). Options: `keep` ("Keep waiting"), `follow-up` (text), `cancel`. For a delegate (waiting on `docket:<name>:delegate:<id>`), read its `## Report`: with one, defaults with `done` suggested if they already accepted it (the `docket` skill's `sessions.md`, Delegates); without one, message the session by name and ask where it stands before you build the card.
4. **Deadlines**: defaults; `keep` means on track. Say a risk in `rec.reason`. Moving a deadline is the user's call.
5. **Deferred 3+ times**: defaults.
6. **Stale projects**: defaults.
7. **Decisions due for review**: `context` shows the decision and `git log` on its project since. Options: `keep` ("Holds, no revisit"), `holds` (date: the new `revisit:`). A decision that changed is `discuss`, then `/decide`, which replaces the old one.
8. **Someday**: one card for each someday item. Options: `keep`, `activate`, `cancel`.
9. **Areas**: the command lists every area; make a card only for an area whose line is marked `nothing active: anything missing?`, and none when no line is. A `note` card with the area's `id`. Options: `keep` ("Nothing missing"), `capture` (text: what is missing).

Apply the moves as `cards.md` says, plus:

- `next-action`, `capture`: create an action with the text as its title, in the project or area, and commit.
- `follow-up`: print the text and offer to copy it; never send it. The wait stays unless the user says otherwise.
- `activate`: remove `state: someday` and commit.
- On a decision, `keep` removes `revisit:` and commits; `holds <date>` is `docket defer <id> <date> -m "<reason>"`.

Done when every card has an answer or the user stops. Then write today's date (`YYYY-MM-DD`, from `docket today`) as the only line of `.docket/review/last-review` and run `docket commit "review done" --actor agent` (say "review stopped at check <n>" if the user stopped early); Scout and the agenda suggest the next review from that date. Finish with "🔍 Review done" (or "⏸️ Review stopped"), then what changed (commit hashes) and anything left open. After a finished review, add one last line: the review covers only what the space holds, and `/interview` asks about what it lacks. Do not start it unless the user says so.
