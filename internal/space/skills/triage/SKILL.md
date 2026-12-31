---
name: triage
description: "Go through many of the user's open actions fast: build cards with a recommendation and the context needed to decide, show them on a local keyboard page, and apply the answers. Use when the user asks to triage, filter or go through their open items or a group of them, or says triage. For the nine review checks use /review."
---

Load the `docket` skill if it is not loaded, and read its `cards.md`: it says how to write, run and apply cards. `/triage` chooses a set of open actions and writes a card for each; `/review` makes cards from its nine checks.

## Choose the set

- No scope given: the open actions of `docket today` that are started or Anytime. Leave out actions that start later, and waiting-for items with no `## Report`.
- A scope in the user's words: a project or area, a state ("waiting", "someday"), an age ("untouched 30 days"), a deferral count ("deferred 3+ times"), or a list of titles or ids. Find the files with `docket today`, `docket waiting`, front matter and `git log`. Someday items come in only when the user asks.
- Say the set and its size in one line ("34 actions in Taxes and Home"). Ask one question only when the words are ambiguous. There is no cap on the size.

## Build

One card for each action, with the default moves (no `options`): `keep`, `done`, `later`, `someday`, `cancel`. Write them to `.docket/triage/cards-<YYYY-MM-DD>.json`, ordered started first, then by project, deadlines first within a project. `rec.move` is one of those five; `cards.md` says when `keep` is the right one.

## Run and apply

As `cards.md` says. The moves mean: Keep changes nothing (it is the skip); Done means it is already finished (a repeating action starts its next one); Later moves the start date by `triage_later_days` (7 by default, in `.docket/config.toml`) and counts as a deferral; Someday and Cancel are as named. Learn into `.docket/triage/judgment.md`, as `cards.md` says under Learn.
