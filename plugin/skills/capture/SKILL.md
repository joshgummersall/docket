---
name: capture
description: Add something to the docket inbox, with where it came from.
argument-hint: <what to capture>
disable-model-invocation: true
---

Load the `docket` skill first.

Capture the argument as written, without clarifying it:

```sh
docket capture '<text>' --actor claude --via claude --note '<one line: what the user is doing in this session>'
```

With no argument, capture the thing the conversation just surfaced (a follow-up, a promise, an idea). Several things: one capture each. Use `--kind note` for information and `--kind decision` for a choice already made; the default kind is action.

Reply with the captured IDs and titles, in one line each. Done when every distinct thing is in the inbox.
