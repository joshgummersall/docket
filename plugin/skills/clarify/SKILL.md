---
name: clarify
description: Process the docket inbox into next actions, projects, waiting-fors, someday, notes and decisions.
disable-model-invocation: true
---

Load the `docket` skill first. Clarify turns every inbox item into exactly one outcome: trash, do now (under two minutes), next action, waiting for, new project (with its first next action), someday, note, or decision.

## 1. Gather

Run `docket inbox` and `docket projects`. For each inbox item run `docket context <id>`: its capture source (repo, URL, note) often says what it meant.

## 2. Propose the confident ones

For every item whose outcome you can tell from the context, decide its outcome and, for actions, a concrete next physical step written as a verb ("plumber" becomes "Call Ace Plumbing about kitchen leak"), its parent, tags (`@calls`, `@errands`, ...), and any start date or deadline the item states.

Show one proposal grouped by outcome, do-now items first, one line per item: `[id] old title → new title · parent · tags · dates`. Ask for one approval ("approve all, or name the changes"). Apply what they approve as one batch with `docket apply - --actor claude --reason clarify`; use `"ref": "$name"` to file actions under a project created in the same batch. Leave unsettled items for step 3.

## 3. Ask about the rest, one at a time

For each item you could not settle: show its context facts, your best guess, and one question. Apply each answer as its own small batch, with the user's words as the reason.

## 4. Finish

Do-now items: list them for the user to do, then `docket done` the ones they report finished.

Done when `docket inbox` shows inbox zero, or the user stops. Report how many items went to each outcome and the batch IDs.
