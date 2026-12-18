---
name: triage
description: "Go through many of the user's open actions fast: build cards with a recommendation and the context needed to decide, show them on a local keyboard page, and apply the answers. Use when the user asks to triage, filter or go through their open items or a group of them, or says triage. For the nine review checks use /review."
---

`docket triage` serves a page of decision cards on this machine and prints each answer as a line. It changes nothing; you apply the answers. This skill walks open actions, where `/review` walks the nine review checks.

## Choose the set

- No scope given: the open actions of `docket today` that are started or Anytime. Leave out actions that start later, and waiting-for items with no `## Report`.
- A scope in the user's words: a project or area, a state ("waiting", "someday"), an age ("untouched 30 days"), a deferral count ("deferred 3+ times"), or a list of titles or ids. Find the files with `docket today`, `docket waiting`, front matter and `git log`. Someday items come in only when the user asks.
- Say the set and its size in one line ("34 actions in Taxes and Home"). Ask one question only when the words are ambiguous. There is no cap on the size.

## Build

1. Read `.docket/triage/judgment.md` if it exists and apply it.
2. Read each action's file, its folder and `git log -1 --format=%cs` on it, its deferral count, `waiting_on` and linked decisions.
3. Write `.docket/triage/cards-<YYYY-MM-DD>.json`:

```json
{"scope": "Taxes and Home", "cards": [
  {"id": "k3f9", "title": "Call the accountant", "project": "Taxes",
   "age": "last change 4d ago", "deferrals": 2, "waiting": "",
   "rec": {"move": "keep", "reason": "One or two sentences: the call and what decides it."},
   "context": "Plain text: why it exists, what changed since, what it blocks or waits on, the options for a Decide item. Evidence that weakens the recommendation goes first.",
   "links": [{"label": "Quote", "url": "https://example.com"}]}]}
```

- Order the cards: started first, then by project, deadlines first within a project.
- `rec.move` is `keep`, `later`, `someday` or `cancel`; never `discuss`. `id` is the item's id. `age`, `deferrals`, `waiting`, `context` and `links` may be left out.
- `context` is collapsed on the page, so it can be fuller than `rec.reason`. Never write a secret in it. People context may appear; the page stays on this machine and git ignores the file.
- A date in a card is a target unless it is a real deadline (`.docket/space.md` has the user's date rules). Never invent a deadline.

## Run

Run `docket triage .docket/triage/cards-<date>.json` in the background and watch its output with Monitor. It opens the page in the browser. Tell the user in one line how many cards. If the browser did not open, give the address from the first line.

Each answer arrives as a line:

`<id> <move> [<date>] [(suggested <move>)] | <title> [| note: <text>]`

and `<id> undo` when the user steps back; the last line for an id wins. `done <n>` ends the run, `stopped <n> of <m> answered` means it ended early. When `done` or `stopped` arrives, or the user stops the run, stop the Monitor and make sure `docket triage` has exited (stop it by its process or task id if it has not; it also exits by itself when idle). Without Monitor, tell the user to paste the lines the last card copies; they have the same form.

While the user walks, act only on `discuss` lines: raise that card in chat, one question per message, with the facts that bear on it and your earlier suggestion. Change nothing else until `done`, since the user can still undo.

## Apply

After `done`, for each id's final line, with the user's note (or words) as the reason:

- `keep`: change nothing.
- `done`: it is already finished. Run `docket done <id> --actor agent -m "<reason>"`; a repeating action starts its next one.
- `later <date>`: `docket defer <id> <date> -m "<reason>"`. It counts as a deferral.
- `someday`: set `state: someday` in the file and commit with `docket commit`.
- `cancel`: the user's choice on the card is the ask-first. Run `docket cancel <id> --actor agent -m "<reason>"`. If the note says otherwise, skip it and ask.
- `discuss`: raise it as above if you have not yet, then apply the user's answer and commit with their words.

An id that no longer exists: skip it and say so. Where a move differs from your suggestion, append one dated line to `.docket/triage/judgment.md` (what, and why if the user said); create the file with a heading and the two sections "Standing rules" and "Overrides" the first time. Report the counts and the commit hashes.
