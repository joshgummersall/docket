# Events are generic field changes, not GTD verbs

**Status: superseded by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md).**

The event types are `item.create`, `item.update` (a partial set of fields), `link.add` and `link.remove`, each with `actor`, `reason`, `batch` and, on create, `source`. GTD meaning is derived when displaying or reviewing: `state: open -> done` is a completion; a later `start_date` is a deferral.

Domain events (`Captured`, `Deferred`, `Completed`, ...) read better but need a new event type and replay logic for every feature, and they would tie the core to GTD. Keeping the core generic lets the GTD opinions live in the skills.
