---
name: docket-clarify
description: "Empty the docket inbox/ folder into actions, projects, waiting-fors, someday, notes and decisions. Use when the user asks to file, process or clear the inbox, or drops files there."
---

Load the `docket` skill first. Clarify turns every file in `inbox/` into exactly one outcome: trash, do now (under two minutes), action, waiting for, new project (with its first action), someday, note, or decision.

## 1. Gather

List `inbox/`. Read each file (you read PDFs and images directly). Look at the space's areas and projects (`Glob **/project.md`, `**/area.md`) and run `docket today` for today's date.

## 2. File the confident ones

For each file whose outcome you can tell, decide: the outcome, the title (a concrete next physical step for an action), where it goes, tags, and any dates the file states.

- A file the user keeps for reference (a tax form, a vet record) moves beside the items it concerns, with a Note describing it: what it is, its date, who it involves, the facts someone would search for. Never copy identifiers; say where they are.
- A file that asks for something (a bill, a renewal) becomes an action, with the file moved beside it.

Filing is routine (ADR 0011): make these changes directly and `docket commit "clarify inbox" --actor agent`. Then report them as one list grouped by outcome, do-now items first, one line each: `inbox/<file> → <outcome> · <path> · tags · dates`, and the commit hash, so the user can name anything to change (`git revert` undoes the lot).

Leave for step 3, not step 2: trashing anything that is not plainly junk, a new area, and anything you are unsure of.

## 3. Ask about the rest, one at a time

For each file you could not settle: show what it says and what bears on it, your best guess, and one question. Apply each answer and commit with the user's words as the reason.

## 4. Finish

List do-now items for the user; `docket done` the ones they report finished.

Done when `inbox/` holds nothing but `.gitkeep`, or the user stops. Report how many files went to each outcome and the commit hashes.
