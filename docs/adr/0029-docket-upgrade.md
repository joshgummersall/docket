# docket upgrade brings a space up to date and says what changed

Each release reached a space by hand: brew, `docket init --force`, then release notes written for that release, sent to Chief on one machine and pasted on the other. Josh asked to build that in, whatever way docket is installed, and found `init --force` "a little wonky now that it's the main upgrade path" (2026-12-15). Revises ADR 0011, ADR 0012 and ADR 0020: one more command, twelve in all; no new kinds or fields.

## Decision

- **`docket upgrade`** does what `init --force` did. `init` only creates a space. There is no alias: Josh is the only user.
- **A stamp**: `init` and `upgrade` write docket's version to `.docket/version`, committed with the scaffold.
- **A notice**: `docket today` opens with one line when the installed docket is newer than the stamp, or when there is no stamp. The agenda reads `today`, so Chief offers the upgrade without a message from anyone.
- **A changelog for Chief**: `CHANGELOG.md`, embedded in the binary, has a section per release: what changed, what to watch for, what to do after upgrading. `upgrade` prints the sections the space skipped and puts them in the commit message, so `git show` has them later. The release page shows the same text, and the release workflow fails without a section for its tag.
- **No going back**: `upgrade` refuses when a newer docket wrote the space, and `today` says to upgrade docket.
- **Development builds** are not releases: they give no notice and leave the stamp, and their `upgrade` prints every section newer than it.

## Consequences

- A space from before 0.13.0 has no stamp, so its first upgrade prints every section, from 0.11.0 on, and says why.
- The first notice reaches a space that still has an old manual. The line names the command, so it needs no other text.
- A Chief that is open during an upgrade holds the old manual until it starts fresh or reads the new one.

## Considered options

- **`docket changes`, which only prints the changelog.** Rejected: something must still tell Chief to run it, and the upgrade itself is the moment the notes matter.
- **Keep `init --force` and add the notes to it.** Rejected by Josh: creating a space and upgrading one are different jobs, and the second runs at every release.
- **The stamp in `config.toml`.** Rejected: that file is the user's.
- **docket checks the network for a newer release.** Rejected: the package manager does that, and docket makes no network calls.
