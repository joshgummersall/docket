# Views are markdown files read in cmux, not a web UI

**Status: superseded by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md).**

docket regenerates `$XDG_STATE_HOME/docket/views/*.md` after every write. The user reads them in cmux's markdown viewer, which live-reloads, and acts through the CLI or Claude using Short IDs.

A local htmx web UI in the style of commonplace was considered and deferred: it duplicates surfaces cmux already provides. Because views are derived from the same queries, a web UI can be added later without changing the data model.
