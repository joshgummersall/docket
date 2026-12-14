---
name: docket-today
description: "Plan the day: pick three to five docket actions to start today. Use when the user asks to plan the day, what to do today or what is next. For the agenda alone, use docket-agenda."
argument-hint: [time, energy or place constraints]
---

Load the `docket` skill first. Run `docket today` and `docket upcoming`.

Today's list already holds deadlines in the next few days, actions whose start date has arrived and decisions to revisit. Pick three to five more from its Anytime section that fit the day: the user's stated time, energy and place (from the argument or the conversation), deadlines coming up, and projects with only one next action. Estimate each action's time and energy from its text.

Propose the picks, one line each with a reason ("unblocks Kitchen repair, 10 minutes"). On approval, set each pick's `start:` to today and `docket commit "plan today" --actor agent`.

Items left undone stay in Today; that is how they come back tomorrow. Done when the picks are committed and `docket today` shows them.
