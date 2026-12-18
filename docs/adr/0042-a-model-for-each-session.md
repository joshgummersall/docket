# A model for each delegate, and for Scout

Josh asked, through his Chief, that a delegate run on a chosen model (2026-12-17). Scout had `scout_model` (ADR 0027), but a delegate ran on Claude Code's default model, and the only way to change it was `/model` in the delegate's terminal. Josh then asked that Scout work the same way. Revises ADR 0011, ADR 0027 and ADR 0034. No new commands, kinds or fields.

## Decision

- **`delegate_model` in `.docket/config.toml`** is the model each delegate opens with. Missing or `""`, docket passes no `--model`, so a delegate uses the user's default model. The default assumes no model: Josh runs Sonnet on one machine and Opus on another.
- **`docket delegate <id> --model <name>`** overrides it for one session, such as a stronger model for hard research or code, or a cheaper one for a routine lookup. `--model ""` means the user's default.
- **`docket scout --model <name>`** does the same for Scout, over `scout_model`, whose default stays `sonnet`. ADR 0027 rejected such a flag because Chief opens Scout bare; the setting still covers that, and the flag is for one run.
- **`--resume` keeps the model the session opened with**, unless `--model` names another. docket saves it in `.docket/sessions/<session>.model`, beside the conversation ID, which git ignores. With no such file, as for a session opened before this change, `--resume` uses the setting. For Scout this replaces ADR 0027's rule that `--resume` takes the current `scout_model`: a changed setting now applies at the next fresh start.

## Consequences

- Chief chooses the model when it opens a delegate. The manual tells it when to.
- A model changed with `/model` inside the session is not saved; `--resume` returns to the one docket opened it with.
- The saved model is machine state: a session resumed on another machine uses the setting.
- Existing spaces get no `delegate_model` line; it can be added by hand.

## Considered options

- **Pass the setting on `--resume`, as Scout did.** Rejected: a `--model` given for one session would be lost when it is resumed.
- **A `model:` field on the action.** Rejected: a new frontmatter field for a choice that matters only to the open session.
