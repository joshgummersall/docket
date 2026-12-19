---
name: decide
description: "Record a decision from this conversation in the docket space. Use when the user makes or states a choice worth keeping, or asks to record a decision."
argument-hint: [the decision]
---

If the `docket` skill is not loaded, load it in the same step as the first search.

1. **Find what it touches.** Search the space's files (two or three phrasings of the subject) for the project or area it belongs in and any earlier decision on the same question. Read the `People/` file of each person who takes part; their `Decides:` line may say who must approve.
2. **Draft it** from the conversation, in the user's words where possible. The file name is the choice itself ("Use Ace Plumbing, not Smith.md"):

   ```markdown
   ---
   kind: decision
   revisit: <YYYY-MM-DD; leave the line out when a condition, not a date, should reopen it>
   ---
   ## Context
   <the situation and the question>
   ## Who decides
   <only when someone other than the user decides or must approve: their names, as in People/>
   ## Options
   - <each option considered, with its main trade-off>
   ## Why
   <the reason for the choice>
   ## Revisit when
   <the condition or date that should reopen it>
   ```

   Set `revisit:` only for a date; a condition stays in the body. Link the actions it drives and, if it replaces one, the earlier decision: "Replaces [k3f9]".
3. **Show** the draft, where it goes, and the earlier decision it replaces (its title and date). Ask one question: approve or change.
4. **Write** it on approval and `docket commit "record decision: <title>" --actor agent`. If it replaces an earlier decision, then `docket cancel <old id> --actor agent --reason "replaced by <new title>"`.

Done when the decision is committed and the user has its ID; say it as "⚖️ Decided: [id] title".
