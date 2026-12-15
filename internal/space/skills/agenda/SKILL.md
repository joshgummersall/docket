---
name: agenda
description: "Show the docket agenda: what needs the user now, then one line per area. Read-only, the same format every run. Use when Chief starts and when the user asks for the agenda, what needs their attention or what is on their plate."
---

Load the `docket` skill first. This skill changes nothing: no edits, no commits, no proposals to plan the day (that is `/today`).

Run `docket today`, `docket upcoming` and `docket waiting` (each line names the item's area and project), read the file of each delegate they list, and list `inbox/`. Show only the sections that have something, in this order, with these headings:

1. **Reports ready**: each delegate whose file has a `## Report`, one line on what came back; say so if it has an `Accepted by the user` line.
2. **Due**: overdue items and deadlines in the next three days, actions whose start date has arrived, decisions to revisit. If `.docket/scout.md` lists sources, read `.docket/scout/heartbeat.md`: when it is missing or its `last pass` is older than twice its `wake`, add "Scout down since <time>" (say "Scout starting" instead if you opened it in this session within one wake), and add any source whose line shows an error. Under **Inbox**, add one line per file in `.docket/scout/findings/` (Scout's queued findings), with where you would file it.
3. **Inbox**: one line per file, with where you would file it. File nothing until the user says so.
4. **Areas**: an executive summary, one line per area with open items: what is in motion (up to three projects by name, then "and N more"), the next date that matters, and what is waiting on someone. Skip areas with nothing open; name them in one closing line ("Quiet: Car, Finances").

Cite items as `[k3f9] Call Ace Plumbing`. If the first three sections are empty, open with "Nothing needs you right now." Do not describe what you read or ran. Keep it under about 25 lines, ask no question, and wait for the user.
