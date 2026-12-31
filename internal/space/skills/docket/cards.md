# Decision cards

`docket cards <file>` serves a page of decision cards on this machine and prints each answer as a line. It changes nothing; you apply the answers. `/review` and `/triage` both use it: each chooses the cards, and this file says how to write, run and apply them.

## Before you build

Read the skill's own `judgment.md` (`.docket/review/` or `.docket/triage/`), if it exists, and apply it: it sets the suggested move, the order of the options and the tone of a draft. Read the other skill's file too when a card touches the same kind of item. Name a rule that changed a suggestion in the card's `context` ("per your rule: ...").

For each item, read its file, its folder and `git log -1 --format=%cs` on it, its deferral count, `waiting_on` and linked decisions. Evidence that weakens your suggestion goes first in `context`.

Look for a reason to close an item before you suggest `keep`. Users most often change `keep` to a move that closes or parks the item. Ask of each one:

- Is it already done, or overtaken by something since? Suggest `done` or `cancel`.
- Does something else already track it or prompt for it: a ticket, a calendar, a provider's reminder, a device, another item, another person? Suggest `cancel`.
- For a question or a check: what would the user do differently with the answer? If nothing, suggest `cancel`.
- Has it sat with no date, no recent change and nothing waiting on it? Suggest `someday`.

Name the fact that answers the question in `rec.reason`; with no such fact, do not guess. `keep` needs a reason too: what happens next, or what depends on it. "Still open" is not one.

## The file

Write `.docket/<skill>/cards-<YYYY-MM-DD>.json` (git ignores it):

```json
{"scope": "Review, 2026-12-19", "cards": [
  {"id": "k3f9", "title": "Waiting on Dana for the quote", "project": "Kitchen",
   "age": "last change 12d ago", "deferrals": 0, "waiting": "Dana Lee",
   "rec": {"move": "follow-up", "reason": "One or two sentences: the call and what decides it."},
   "context": "Plain text: why it exists, what changed since, what it blocks or waits on. Collapsed on the page, so fuller than the reason.",
   "draft": "Hi Dana, any news on the quote?",
   "options": [
     {"move": "keep-waiting", "label": "Keep waiting"},
     {"move": "follow-up", "label": "Send follow-up", "input": "text"},
     {"move": "new-action", "label": "New action"}],
   "links": [{"label": "Quote", "url": "https://example.com"}]}]}
```

- `related` lists other items that bear on the card (a possible duplicate, a sibling action): `[{"id": "m2e4", "title": "Confirm 401k totals"}]`. Add it when you notice a likely duplicate or an item the user will want to compare.
- `id` is the item's id (an area's too). A card that names no item has `"kind": "note"` and any short unique `id` (`rule-1`); its `context` names the file you will change.
- Without `options` a card offers `keep`, `done`, `later`, `someday` and `cancel`. With `options`, only those. Every card also offers `discuss`; never suggest it. `rec.move` must be one of the card's moves.
- An option's `input` is `"date"` or `"text"`. A text option starts from the card's `draft` (a message to send, or a proposed next action) and the user may edit it. `later` takes no input: it defers by `triage_later_days` days.
- Keep an option's label to one or two short words ("Keep waiting", "New action"): a button never wraps. The page picks each option's letter from its label; set `"key": "f"` to choose one (not `c`, `u`, `i` or `n`). `keep`, `done`, `later`, `someday` and `cancel` keep K, D, L, S and X.
- A move is a lower-case word (`keep-waiting`). Everything else may be left out. Never write a secret in `context`; people context may appear, since the page stays on this machine.
- A date in a card is a target unless it is a real deadline (`.docket/space.md` has the user's date rules). Never invent a deadline.

## Run

Run the cards under Monitor, in this order:

1. If Monitor is a deferred tool (its schema is not loaded), load it with ToolSearch first. Do not skip this step: it is one extra call, and the run is useless without it.
2. Call Monitor with the command `docket cards <file> 2>&1`. Monitor is the background run: do not start the command in a detached shell, and do not send its output to a file (`> out.txt`, `&`, `nohup`, `tee`). A file nothing reads hides every answer, and a user's shell may refuse to overwrite it (`noclobber`). Never `tail -f` a file either: it does not end when the run does.
3. Only when the Monitor is running, tell the user in one line how many cards, and give the address from the first event if the browser did not open. Never say you will apply the answers until a Monitor is watching.

If a run was started any other way, or you cannot say whether anything is watching it, stop it and start it again under Monitor before you tell the user anything.

Each answer is a line:

`<id> <move> [<value>] [(suggested <move>)] | <title> [| note: <text>]`

The value is a date, or a JSON string for text (decode it: it may hold newlines). `<id> undo` steps a card back; the last line for an id wins. `overrides: keep->cancel 3 (k3f9 m2e4 x8w5)` comes just before the end when answers differed from your suggestions: use it under Learn. `done <n>` ends the run, when the user sends the answers from the last screen: with every card answered and no `done`, they have not sent them yet, and can still undo; `stopped <n> of <m> answered` means it ended early. When `done` or `stopped` arrives, stop the Monitor and make sure `docket cards` has exited (stop it by its process or task id if not; it also exits by itself when idle). The page closes its tab once the answers are sent. Without Monitor, run the command as a background task whose output you can read, and read it when the user says they sent the answers.

While the user walks, act only on `discuss` lines: raise that card in chat, one question per message, with the facts that bear on it and your suggestion. Change nothing else until `done`, since the user can still undo.

## Apply

After `done`, take each id's final line, with the user's note (or words) as the reason:

- `keep`: change nothing. `done`: `docket done <id> --actor agent -m "<reason>"`. `later <date>`: `docket defer <id> <date> -m "<reason>"`; it counts as a deferral. `someday`: set `state: someday` and commit with `docket commit`. `cancel`: the card is the ask-first; `docket cancel <id> --actor agent -m "<reason>"`. If the note says otherwise, skip it and ask.
- `discuss`: raise it as above if you have not yet, then apply the user's answer and commit with their words.
- A move the skill defines (`/review` lists them) is applied as that skill says.
- Chief never sends a message. For a `send` answer, print the text, copy it, or open a draft in the user's own app; the user sends it.

`docket cancel` or `docket done` on a project refuses when it holds open items, such as a decision. Never pass `--force` on your own: ask the user in chat whether to archive them with the project or keep the project. An id that no longer exists: skip it and say so. Commit every change with the user's words as the reason, and report the counts and the hashes.

## Learn

The last line for a `discuss` card says `discuss`, whatever the user then decided in chat. Judge and log the outcome they chose, not `discuss`.

Append one dated line to the skill's `judgment.md` for each **override**: the move or text differed from your suggestion. Name the check or skill, the kind of item and the user's reason, if given. Do not log a move that matched. Commit the line (and the new file, the first time) with `docket commit "<what you learned>" --actor agent`, so the run leaves nothing uncommitted. Create the file with a heading and the sections "Standing rules" and "Overrides" the first time; it lives in `.docket/<skill>/` because `docket upgrade` replaces the skill folders and never touches `.docket/`.

Then look for a rule, in the same run. The `overrides:` line counts this run by move (count the lines yourself if it is missing); add the outcomes of `discuss` cards and the overrides already in `judgment.md`. When three or more share a move and a reason or a kind of item, propose a rule: after you report what you applied, state it in one sentence with the items behind it, and ask whether to adopt it. With several, ask about the one with the most items and take the next after the answer. A yes adds it to "Standing rules". On a no, add a line that says not to propose it again; on "not yet", wait for three more. Commit either way. Never adopt a rule on your own. Three of the same move with nothing else in common is not a rule: say nothing.

When Overrides pass about 100 lines, add a `note` card that lists what you would fold into the standing rules or drop because a rule already covers it; the user accepts or edits it. Never discard history on your own; git keeps the old text.
