---
name: decide
description: Record a decision from this conversation in docket, superseding any earlier one.
argument-hint: [the decision]
disable-model-invocation: true
---

Load the `docket` skill first.

1. **Find what it touches.** Run `docket search` with two or three phrasings of the decision's subject, and `docket projects`. Note the project or area it belongs under, and any earlier decision on the same question.
2. **Draft it** from the conversation, in the user's words where possible:

   ```markdown
   ## Context
   <the situation and the question>
   ## Options
   - <each option considered, with its main trade-off>
   ## Why
   <the reason for the choice>
   ## Revisit when
   <the condition or date that should reopen it>
   ```

   The title is the choice itself ("Use Ace Plumbing, not Smith"). "Revisit when" with a date becomes the decision's start date; a condition stays in the body only.
3. **Propose** the draft, its parent, the revisit date, and whether it supersedes an earlier decision (show that one's title and date). Ask one question: approve or change.
4. **Apply** on approval, as one batch:

   ```json
   {"reason": "record decision", "changes": [
     {"op": "create", "ref": "$d", "kind": "decision", "bucket": "active", "title": "...", "body": "...",
      "set": {"parent_id": "<id>", "start_date": "<revisit YYYY-MM-DD>"}},
     {"op": "link", "from": "$d", "relation": "supersedes", "to": "<old id>"}
   ]}
   ```

   Link actions the decision drives with `relates_to`.

Done when the decision shows in `docket show <parent>` and the user has its ID.
