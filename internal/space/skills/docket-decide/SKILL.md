---
name: docket-decide
description: Record a decision from this conversation in the docket space.
argument-hint: [the decision]
disable-model-invocation: true
---

Load the `docket` skill first.

1. **Find what it touches.** Search the space (Grep, two or three phrasings of the subject) for the project or area it belongs in and any earlier decision on the same question.
2. **Draft it** from the conversation, in the user's words where possible. The file name is the choice itself ("Use Ace Plumbing, not Smith.md"):

   ```markdown
   ---
   kind: decision
   revisit: 2027-06-01
   ---
   ## Context
   <the situation and the question>
   ## Options
   - <each option considered, with its main trade-off>
   ## Why
   <the reason for the choice>
   ## Revisit when
   <the condition or date that should reopen it>
   ```

   Set `revisit:` only for a date; a condition stays in the body. Link the actions it drives and, if it replaces one, the earlier decision: "Replaces [k3f9]".
3. **Show** the draft, where it goes, and the earlier decision it replaces (its title and date). Ask one question: approve or change.
4. **Write** it on approval and `docket commit "record decision: <title>" --actor claude`. If it replaces an earlier decision, then `docket cancel <old id> --actor claude --reason "replaced by <new title>"`.

Done when the decision is committed and the user has its ID.
