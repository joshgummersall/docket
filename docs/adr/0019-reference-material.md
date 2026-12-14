# Reference material sits beside its work; Resources/ holds topics

A migration put seven living reference documents (a risk register, a tracker, a critical path…) in a `Resources/` folder it invented, and copied their `kind: live` frontmatter, which `commit` refused. ADR 0011 named Resources in the glossary but not where they live, and said nothing about frontmatter on plain files. Revises ADR 0011; no new commands, kinds or fields.

## Decision

- Reference material for one area or project, living documents included, sits in that folder beside its items, as notes and reference files already do.
- `Resources/<topic>/` holds topics that are not commitments (Cooking, Tax). `init` creates `Resources/` with a `.gitkeep`; `init --force` adds it to existing spaces.
- A plain file may carry any frontmatter for its own labels (`type: live`) except `kind:`, which makes a file tracked. docket ignores those labels. Tracked items still refuse keys they do not know, so a typo such as `deadlnie:` is caught.
- A file's staleness is its last git change. To find stale reference files, list them oldest first by `git log -1 --format=%cs -- <file>`. A check that finds a file still accurate adds a dated line, whose commit is the file's new date.

## Considered options

- **A `verified:` date and a review check for stale resources.** Rejected by the user: the check is of little use, and finding stale files by hand from time to time is enough.
- **All reference material in `Resources/`.** Rejected: it separates a risk register from the project it describes, so searches and the briefing would not connect them.
- **Ignore unknown keys on tracked items too.** Rejected: the refusal catches typos in dates and `waiting_on`, where a silent miss costs most.
