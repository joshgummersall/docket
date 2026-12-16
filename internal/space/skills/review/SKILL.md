---
name: review
description: "Walk the docket review checks with the user, one finding at a time. Use when the user asks for a review of their space, or agrees to one Chief suggested. Not for reviewing code."
---

In one step, run `docket review` and load the `docket` skill if it is not loaded. The command prints nine checks, each a list of findings. If it warns of uncommitted changes, find out what they are and commit them or ask first.

Walk the checks in order. For each finding, read the item's file, its folder and `git log` on it in one step, show the facts that matter, recommend one move, and ask **one question**:

1. **Inbox**: follow `/clarify` for the files.
2. **Projects with no next action**: propose the next physical action, or ask whether the project should be someday, done or canceled.
3. **Waiting too long**: draft the follow-up message to the person, and propose keeping the wait or a new action ("Email Dana about the quote"). For a delegate (waiting on `<name>-delegate-<id>`), read its `## Report`: with one, bring it to the user, or close the item if they already accepted it (`AGENTS.md`, Delegates); without one, message the session by name and ask where it stands.
4. **Deadlines**: confirm each is on track; propose breaking down or renegotiating ones at risk. Moving a deadline is the user's call.
5. **Deferred 3+ times**: ask whether to drop it, break it into a smaller first step, or record a decision about it.
6. **Stale projects**: ask whether the project is still live; propose someday, done, or a next action.
7. **Decisions due for review**: show the decision and what has happened since (`git log` on its project folder); ask whether it holds. A changed decision becomes a new one (`/decide`) that replaces the old; one that holds gets a new `revisit:` date (`docket defer`) or none.
8. **Someday sample**: one question for the whole sample: which to activate, which to cancel; the rest stay.
9. **Areas**: for areas with nothing active, ask whether anything is missing; capture what the user names.

Apply each answer and commit it with the user's words as the reason. Skip a check whose list is empty.

Done when every finding has an answer or the user stops. Then write today's date (`YYYY-MM-DD`, from `docket today`) as the only line of `.docket/last-review` and run `docket commit "review done" --actor agent` (say "review stopped at check <n>" if the user stopped early); Scout suggests the next review from that date. Finish with what changed (commit hashes) and anything left open.
