---
name: today
description: Plan the day: pick three to five docket actions to start today.
argument-hint: [time, energy or place constraints]
disable-model-invocation: true
---

Load the `docket` skill first. Run `docket today`, `docket anytime` and `docket waiting`.

Today already holds deadlines in the next few days and actions whose start date has arrived. Pick three to five more from Anytime that fit the day: the user's stated time, energy and place (from the argument or the conversation), deadlines coming up (`docket upcoming`), and projects with only one next action. Estimate each action's time and energy from its text.

Propose the picks, one line each with a reason ("unblocks Kitchen repair, 10 minutes"). On approval, set each pick's start date to today in one batch:

```json
{"reason": "plan today", "changes": [{"op": "update", "item": "k3f9", "set": {"start_date": "<today YYYY-MM-DD>"}}]}
```

Items left undone stay in Today; that is how they come back tomorrow. Done when the picks are applied and `docket today` shows them.
