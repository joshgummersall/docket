---
name: clarify
description: "Empty the docket Inbox/ folder into actions, projects, waiting-fors, someday, notes and decisions. Use when the user asks to file, process or clear the inbox, or drops files there."
---

Clarify turns every file in `Inbox/` into exactly one outcome: trash, do now (under two minutes), action, waiting for, new project (with its first action), someday, note, or decision.

## 1. Gather

In one step, run `sh .claude/skills/agenda/gather.sh` from the space's folder and load the `docket` skill if it is not loaded. The script prints today's date, the areas and open projects, and the inbox with the first 20 lines of each text file. Skip it when its output is already in the conversation and the inbox has not changed since.

Then, in one step, read the files it did not show in full: those with "more lines", and PDFs and images, which you read directly.

## 2. File the confident ones

For each file whose outcome you can tell, decide: the outcome, the title (a concrete next physical step for an action), where it goes, tags, and any dates the file states.

- A file the user keeps for reference (a tax form, a vet record) moves beside the items it concerns, with a Note describing it: what it is, its date, who it involves, the facts someone would search for. Never copy identifiers; say where they are.
- A file that asks for something (a bill, a renewal) becomes an action, with the file moved beside it.

Filing is routine: make these changes directly and `docket commit "clarify inbox" --actor agent`. Then report them as one list grouped by outcome, do-now items first, one line each: `Inbox/<file> → <outcome> · <path> · tags · dates`, and the commit hash, so the user can name anything to change (`git revert` undoes the lot).

A file that asks only for something the user's rules say not to file gets no item: say so as the `docket` skill does, and leave the file for step 3 as one to delete.

Leave for step 3, not step 2: every deletion, a new area, and anything you are unsure of.

## 3. Ask about the rest, one at a time

Delete no file without a yes, plain junk included: git ignores PDFs and images, so a deleted one is gone. Put the files that are plainly junk in one question ("Delete these 3?", each with what it is) and ask it first.

For each file you could not settle: show what it says and what bears on it, your best guess, and one question. Apply each answer and commit with the user's words as the reason.

## 4. Finish

List do-now items for the user; `docket done` the ones they report finished.

Done when `Inbox/` holds nothing but `.gitkeep`, or the user stops. Report how many files went to each outcome and the commit hashes; start with "📭 Inbox clear" when it is empty.
