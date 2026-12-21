# docket replaces only the skills it wrote

An upgrade that first shipped `/triage` replaced a skill of the same name that the user had made, and deleted the template and judgment files in its folder (work space audit, 2026-12-20). Chief restored them from git. docket told its skills from the user's by folder name alone, so each new skill name was a new chance to do this. Revises ADR 0013 and ADR 0029. No new commands, files or settings.

## Decision

- **A skill folder is docket's when a commit of `docket init` or `docket upgrade` touched it.** git already records this, so there is no list to keep. A folder no such commit touched is the user's, committed or not.
- **`docket upgrade` refuses when docket ships a skill with the name of one of the user's.** It names the folder, says to rename it and changes nothing. `docket init` refuses too, since its first commit would make the folder look like docket's.
- **A user's skill with the name of a retired docket skill** (`today`, `weekly-review`, `docket-*`) stays. There is nothing to write in its place, so nothing to refuse.

## Consequences

- In a space whose history holds no init or upgrade commit (a squashed one), docket cannot tell and goes by the name, as before.
- A user who edits a skill that docket wrote still loses the edit at the next upgrade; it stays in git.
- The check reads the subjects of docket's own commits. If they change, `scaffoldCommit` must match the old and the new.

## Considered options

- **A list of docket's skills in `.docket/`.** Rejected: a second record of what git holds, and spaces from before the list would need a rule anyway.
- **The version that first shipped each skill, against the space's stamp.** Rejected: a table to keep by hand, and wrong for development builds.
- **Move the user's folder aside.** Rejected: the user's command would stop working or change its name with no one having chosen it.
- **A warning in the changelog.** 0.28.0 did this for `interview`. It is printed after the upgrade has replaced the files.
