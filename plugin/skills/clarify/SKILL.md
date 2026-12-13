---
name: clarify
description: Process the docket inbox into next actions, projects, waiting-fors, someday, notes and decisions.
disable-model-invocation: true
---

Load the `docket` skill first. Clarify turns every inbox item into exactly one outcome: trash, do now (under two minutes), next action, waiting for, new project (with its first next action), someday, note, or decision.

## 1. Gather

Run `docket inbox` and `docket projects`. For each inbox item run `docket context <id>`: its capture source (repo, URL, note) often says what it meant.

## 2. Read the files items refer to

An item refers to a file when its body or Source names an absolute path (a non-text drop file arrives as `File: \`<path>\``). Read each such file (you read PDFs and images directly) and draft a **Description**: what the file is, its date, who it involves (issuer, person, pet, property), the year or period it covers, and the facts someone would later search for (totals, deadlines, what it asks for). Write it so `docket search` finds the file by the words the user would use.

- Keep the path line, in backticks, at the top of the body.
- Never copy identifiers: SSNs, account, policy, member or tax ID numbers, card numbers, passwords. Say where they are instead ("SSN and EIN on page 1"). docket refuses SSN-shaped numbers, but nothing catches the others.
- If you cannot read the file (missing, encrypted, unreadable scan), say so and ask about the item in step 4.

The Description is part of the item's proposal in step 3, not a direct write: it changes a body.

## 3. Propose the confident ones

For every item whose outcome you can tell from the context, decide its outcome and, for actions, a concrete next physical step written as a verb ("plumber" becomes "Call Ace Plumbing about kitchen leak"), its parent, tags (`@calls`, `@errands`, ...), and any start date or deadline the item states.

A file the user keeps for reference (a tax form, a vet record) is usually a Note under a Resource or Project: create the Note with the Description as its body and cancel the inbox item, in the same batch. A file that asks for something (a bill, a renewal notice) becomes an action whose body is the Description.

Show one proposal grouped by outcome, do-now items first, one line per item: `[id] old title → new title · parent · tags · dates`. For a file, add the Description indented under its line. Ask for one approval ("approve all, or name the changes"). Apply what they approve as one batch with `docket apply - --actor claude --reason clarify`; use `"ref": "$name"` to file actions under a project created in the same batch. Leave unsettled items for step 4.

## 4. Ask about the rest, one at a time

For each item you could not settle: show its context facts, your best guess, and one question. Apply each answer as its own small batch, with the user's words as the reason.

## 5. Finish

Do-now items: list them for the user to do, then `docket done` the ones they report finished.

Done when `docket inbox` shows inbox zero, or the user stops. Report how many items went to each outcome and the batch IDs.
