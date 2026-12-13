---
name: docket
description: Docket, the user's GTD + PARA system of tasks, projects, waiting-fors, notes and decisions. Use to capture something the user wants to remember or do, to answer questions about their commitments or past decisions, and before changing any docket item.
---

Docket is a CLI (`docket`, or `dk`) over a SQLite database. Every change is an event with an actor, a reason and a batch. `docket <command> --help` documents each command; `docket --help` lists them. Vocabulary: items have stable short IDs (`[k3f9]`); kinds are area, project, resource (containers) and action, note, decision (leaves); actions sit in a bucket (inbox, active, someday) and a state (open, done, canceled). A decision's start date is its revisit date.

## Authority

Pass `--actor claude` on every command you run, and `--reason` with the why in a few words (quote the user's words when they gave a reason).

Write directly, without asking:
- `docket capture '<text>' --actor claude --via claude --note '<what the user was doing>'`
- notes you write: `docket new note ...`
- links other than supersedes: `docket link <a> relates_to|blocked_by <b>`

Everything else is a **proposal**: changing a bucket, state, date, parent, title or body; creating a project, area, resource or decision; superseding. Show the proposal as a short list (one line per change, item IDs and titles included), wait for the user's yes, then write it as one batch with `docket apply - --actor claude` (format: `docket apply --help`). The user's own direct instruction ("mark k3f9 done", "defer that to Friday") is approval: run the matching command (`done`, `defer`, `set`, ...) with `--actor claude`.

Every write prints `(batch xxxxxx: docket undo xxxxxx)`. Tell the user the batch ID after a write.

docket refuses likely mistakes: text that looks like a secret, closing a project or area that still holds open items, and an undo that would overwrite later changes. Show the user docket's message and the choice it offers; add `--force` only when the user chooses it.

## Asking the user

Ask **one question** per message. Before asking about an item, run `docket context <id>` and show the user the few facts from it that bear on the question (deadline, what it is waiting on, a related decision, what they said last time), then give your recommendation. Record their answer as the `reason` on the change it leads to, so the next context bundle carries it.

## Answering questions

- "What's on my plate / what should I do": `docket today`, then `docket anytime [@tag]`. Filter or rank by what the user says (time, energy, place); estimate time and energy from the action text.
- "What did I decide / what do I know about X": `docket search X` (try two or three phrasings: synonyms, the person, the place), then `docket show <id>`.
- "Find my W-2 / the vet records": `docket search` matches the Descriptions of files that items refer to, and lists **Unfiled files**: Spotlight matches under `file_search_dirs` that no item names yet. To answer from a file, read it at the path in the item's body. Offer to file an unfiled file: capture it with its path as the body (`` printf '%s\nFile: `%s`\n' '<file name>' '<path>' | docket capture - --actor claude --via claude --note '<what the user asked>' ``), then clarify it.
- Waiting-fors and blocked items: `docket waiting`. History of a change: `docket log <id>` or `docket log --by claude`.

Cite items by ID and title, as `[k3f9] Call Ace Plumbing`.

## Files

docket does not store files. An item refers to one by absolute path in backticks in its body, and a **Description** beside it says what the file is so search finds it (ADR 0009). When you write a Description, read the file first and never copy its identifiers (SSNs, account or policy numbers); say where they are instead. A Description on an existing item is a body change, so it is a proposal.

## Secrets

Store where a secret lives ("Wi-Fi password: in 1Password, Home Network"), never the secret itself. docket refuses text that looks like a credential.
