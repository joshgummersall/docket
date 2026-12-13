# Claude writes low-risk changes directly and proposes the rest

**Status: revised by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md)**: Claude makes routine changes directly and asks first on judgment calls; git commits replace events, batches and `docket undo`.

Claude may directly create captures, write its own notes and add links. Changes to bucket, state, dates, parent, or supersedes links are shown to the user as a proposal and applied as one batch after approval in the chat. Every event records `actor` and `reason`, so `docket log --actor claude` audits Claude's changes and `docket undo <batch>` reverses one.

A wrong capture costs little; a wrong move to Someday or a changed deadline can silently drop a commitment.

## Considered options

- **Staged proposal queue stored in the instance and enforced by the CLI.** Needed for unattended runs (overnight clarify). Deferred: the user works interactively in cmux with Claude open, so chat approval is enough for v1.
