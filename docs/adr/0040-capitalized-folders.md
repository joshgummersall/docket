# Folder names start with a capital

Josh wanted "folder names like Inbox and People and projects/areas to be capitalized" (2026-12-16). `Resources/` and every example area already were; `inbox/` and `people/` were not. Revises ADR 0011 and ADR 0015. No new commands, kinds, fields or settings.

## Decision

- **`inbox/` is now `Inbox/`, and `people/` is `People/`.** `docket upgrade` renames them, keeps files and uncommitted edits as they are, and commits the rename.
- **The manual says to start area, project and topic folder names with a capital.** docket does not check it: a name such as "iPhone repair" is right as it is.
- **`_archive/` stays.** The underscore already marks it as docket's, and one sits in most folders.
- **docket reads the inbox under any case**, so a space works before its upgrade, and a phone that still writes to `inbox/` does not turn its files into tracked items.

## Consequences

- macOS ignores case in file names, so git does not notice a rename that changes only case. Upgrade changes git's index itself. An agent that fixes a folder's case needs two `git mv` steps.
- iOS does tell case apart: a shortcut that saves to `inbox` must be changed to `Inbox`.

## Considered options

- **`docket commit` refuses a lowercase folder.** Rejected: it would refuse right names, for a matter of looks.
