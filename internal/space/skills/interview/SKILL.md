---
name: interview
description: "Get everything the user owes, plans or worries about out of their head and into the docket space, then file it. Use for a new space, to probe the user again for what the space lacks, when the user wants to do a brain dump or mind sweep, or says they are getting started or feel overwhelmed."
---

The space is useful only once it holds what is on the user's mind. This interview gets it there: listen first, sort second. Setup that is not needed to file the list can wait for another day.

`Inbox/Brain dump.md` is the record of progress: one line per thing, added as the user talks and removed when it is filed. If it already has lines, a session stopped partway: say how many are left, and go on from step 3 (or step 2, if the user has more to add).

If the user wants to skip or stop at any point, stop. Commit what you have and say that `/interview` picks it up again.

## In a space that has items

The user is back to be probed again, so use what the space knows. In one step, load the `docket` skill if it is not loaded, and run `sh .claude/skills/agenda/gather.sh` (skip it when its output is already in the conversation) and `git log --since='60 days ago' --format='%cs %s'`. Then follow the steps below with these changes:

- **Step 1**: two or three lines. Ask what is on their mind that is not in here yet, and give two or three openings drawn from the space in place of the examples: an area with little in it or no recent change, a project that just closed and may have loose ends, a date coming up that may need preparation.
- **Step 2**: aim each prompt the same way, at one named area, project or date, and then at parts of life the space has no area for. Ask what is missing there, not for the status of items it holds: that is `/review`. If they mention something the space holds, say so in a few words ("already have the tap") and leave it out of the dump file, unless they add a fact: then put the fact in that item.
- **Step 3**: skip the map. File the clear lines straight away (step 4) and report them as one list, one line each: `[id] title · where`. Only a new area needs a yes first: hold back the lines that need one, and ask about it as the first question of step 5.
- **Step 6**: replaced by its last paragraph.

## 1. Ask for the dump

In one short message:

- In a new space only, one line on what you are: their chief of staff, who keeps track of what they owe and what comes next.
- Ask for everything on their mind, in any order and any wording: what they owe, plan, put off or worry about, at home and at work. Fragments are fine, and they need not sort anything: you will.
- They can also paste a list from another app, or drop an export or screenshots in `Inbox/`.
- Give two or three short examples of different sizes, such as "renew passport", "Mom's birthday" and "that noise in the car".

Ask nothing else, and do not explain docket, its folders or its commands. Then wait.

## 2. Keep them going

After each answer, in one step:

- Add each distinct thing to `Inbox/Brain dump.md`, one line each, in the user's words, with any date, person or reason they gave. Load the `docket` skill if it is not loaded.
- `docket commit "brain dump" --actor agent`.
- Reply with the count so far and one prompt for more. Do not sort, comment on the items or ask for details yet: a question about one item ends the flow.

Aim each prompt at a part of life they have not mentioned, with a few concrete triggers: "14 so far. Anything about money: bills, taxes, a subscription to cancel?" Other parts: work, promises made to people, things they are waiting for, home and car, health, family and friends, trips and dates ahead, things they keep putting off, things they would like to do someday.

Stop when they say that is all, or after two prompts in a row bring nothing new, or after five prompts. If they said at the start that the list is complete, prompt once at most.

## 3. Show them the map

Now sort the whole list and propose it in one message, changing nothing yet:

- **Areas**: three to seven ongoing parts of life, named from what is on the list (Home, Health, Work). Use the areas the space has first. Never propose one that would be empty.
- Under each area, its projects and actions, one short line each. An action is the next physical step ("Call Ace about the car noise"), a project an outcome of more than one step, with its first action. Mark what waits on someone, what is for someday, and any date the user gave.
- **Not sure yet**: the lines you cannot turn into something without asking.

Keep to the user's list: add no project, step or deadline that it does not support. For a long list, show the projects and dated items and count the rest ("and 6 single actions").

End with one question: whether to set it up this way. Their yes covers creating these areas.

## 4. File it

Apply their corrections, then file everything but the "Not sure yet" lines, and take each filed line out of `Inbox/Brain dump.md` in the same commit: `docket commit "set up areas and file the brain dump" --actor agent`. Check before you write that nothing the space already holds is filed twice.

- Write what the user said about an item (the reason, the worry, the person) in its body.
- Add a `People/` file only for someone whom an item waits on or about whom the user said something lasting.
- If `about-me.md` has no `Name:` line, use the first name from `git config user.name` and say so in your next message, so they can correct it. With none there, never guess one: word the notes without a name, and ask at the end of step 5.

## 5. Ask about the unclear ones

Ask about the "Not sure yet" lines one at a time, those with a date or a person waiting first, each with your best guess. File each answer and commit. Stop after five questions, and leave the rest in the file for `/clarify`. Delete the file when it is empty.

## 6. Show what they have

In a new space, follow the `agenda` skill, so they see their own list working. After it, in place of its "nothing needs you" line if it has one, add:

- the one action you would start with, and why;
- one line on what comes next: tell you things as they come up, and open `docket chief` tomorrow for a fresh agenda.

Do not offer Scout, delegates, a review or any setting now. Done when the list is filed and nothing is uncommitted.

In a space that had items before, show no agenda and nothing that was already there, due or not. End with how many things were added, and which of them to start with.
