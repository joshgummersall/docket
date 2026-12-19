---
name: capture
description: "File something the user wants to remember or do straight into the docket space. Use when the user mentions a task, promise, idea or fact to keep, or says to capture, note or remember something."
argument-hint: <what to capture>
---

If the `docket` skill is not loaded, load it in the same step as anything you read first.

Capture each distinct thing in the argument (or, with no argument, what the conversation just surfaced: a follow-up, a promise, an idea) as a file in the place it belongs:

- Something to do: an action file, titled as the next physical step, in its project's folder. More than one step: a project folder with `project.md` and its first action.
- Something to know: a Note in the project, area or resource it concerns.
- A choice already made: use `/decide`.

Decide the title, place, tags and dates on the spot. Ask only when you cannot tell where it goes or what the user meant. Ask one question per message, even when several things are unclear or the user asked to be interviewed: never a numbered list. Set a deadline only for a date the user stated or an outside one the item carries; never invent one. With no time to decide, write it as a plain file in `Inbox/`.

Then `docket commit "capture: <what, and where it came from: repo, branch, what the user was doing>" --actor agent`.

Reply with one line per item: `📌 [id] title · where`. Done when every distinct thing is filed and committed.
