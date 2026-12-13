---
name: review
description: Walk the docket weekly review checks with the user, one finding at a time.
disable-model-invocation: true
---

Load the `docket` skill first. Run `docket review`: ten checks, each a list of findings.

Walk the checks in order. For each finding, run `docket context <id>`, show the facts that matter, recommend one move, and ask **one question**:

1. **Inbox**: give each item one outcome (trash, do now, next action, waiting for, new project with a first action, someday, note, decision). Propose the ones you can tell from context as one list for one approval, then ask about the rest one at a time.
2. **Projects with no next action**: propose the next physical action, or ask whether the project should be someday, done or canceled.
3. **Waiting too long**: draft the follow-up message to the person, and propose either keeping the wait or a new action ("Email Dana about the quote").
4. **Deadlines**: confirm each is on track; propose breaking down or renegotiating ones at risk.
5. **Deferred 3+ times**: the item is stuck. Ask whether to drop it, break it into a smaller first step, or record a decision about it.
6. **Stale projects**: ask whether the project is still live; propose someday, done, or a next action.
7. **Decisions due for review**: show the decision body and what has happened since (`docket log` on its project); ask whether it holds. A changed decision becomes a new decision (Context, Options, Why, Revisit when) created and linked `supersedes` to the old one in one batch; a decision that holds gets its revisit date moved or cleared.
8. **Someday sample**: one question for the whole sample: which to activate, which to cancel, the rest stay.
9. **Areas**: for areas with nothing active, ask whether anything is missing; capture what the user names.
10. **Missing files**: an open item names a path that no longer exists. Look for the file (`mdfind -name '<file name>'`); if found, propose the body edit that points to the new path; if not, ask whether the file is gone for good, then propose removing the reference.

Apply each answer as its own batch with `docket apply - --actor claude`, with the user's words as the reason. Skip a check whose list is empty.

Done when every finding has an answer or the user stops. Finish with a summary: what changed (batch IDs), and anything left open.
