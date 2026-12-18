# config.toml holds only overrides, and Scout does not compact early

Josh's personal space had every setting at its default but two: its `name`, and `scout_autocompact = 0`, which he set in his work space too (2026-12-17). He asked that `config.toml` hold only what a user changes, and that early compaction be off by default. Revises ADR 0032. No new commands, kinds or fields.

## Decision

- **`docket init` writes only `name`** into `.docket/config.toml`. Below it, each other setting is a comment at its default, so the user can see what exists and uncomment a line to change it. A missing key already meant its default.
- **`scout_autocompact` defaults to 0**: docket passes no `--autocompact`, and Scout compacts at the user's own Claude Code setting. ADR 0032 set 100000 to keep Scout's context small; neither of Josh's spaces kept it.

## Consequences

- A setting that was written at its default and never changed now silently follows docket's default if that changes. This is the point: only a choice the user made stays fixed.
- `docket upgrade` does not rewrite an existing `config.toml`; the changelog has Chief remove lines equal to the defaults, with the user's consent.
- A space that relied on the old default without writing it, if any, now compacts Scout later, so each wake reads more context. `scout_autocompact = 100000` restores it.

## Considered options

- **Have `upgrade` remove lines equal to the defaults.** Rejected: it would rewrite a file whose values are the user's, which `upgrade` never does.
- **Write no comments at all.** Rejected: the settings would then be found only in the docs, which a space does not have.
