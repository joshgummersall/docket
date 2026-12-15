# The sessions are Chief, Scout and delegates

Josh runs one session that works with him all day, Scout beside it, and sessions for specific work. ADR 0012 called these the main thread (`<name>-main`) and handoff sessions (`<name>-<id>`); ADR 0021 added Scout (`<name>-scout`). Josh wanted names he can say ("message chief the findings") and that read the same in the code. Revises ADR 0012 and ADR 0021; the command count stays at eleven.

## Decision

| Role | Session | Started by |
|---|---|---|
| Chief | `<name>-chief` | `docket start`, `--resume` |
| Scout | `<name>-scout` | `docket start --scout`, opened by Chief at start |
| Delegate | `<name>-delegate-<id>` | `docket delegate <id>` |

- The names keep the space's `name` as a prefix: Claude Code session names are shared by every session on a machine, so a bare `chief` would collide across spaces and projects. In speech and in the manual the role word is enough; the manual tells agents that "message chief" means `<name>-chief`.
- "Delegate" replaces "handoff". It is GTD's word for handing an action to someone and tracking it as a Waiting for, which is what docket records, and it covers research, decisions and code alike. `docket delegate` replaces `docket handoff`, which stays as an alias. The rules appended to a brief are headed `## Delegate rules`.
- The code says the same: `ChiefSession`, `ScoutSession`, `DelegateSession`, `Space.Delegate`.

## Consequences

- A running `<name>-main` session becomes Chief with `/rename <name>-chief`; `docket start --resume` looks for `<name>-chief`.
- An item delegated before this change waits on `<name>-<id>` under `## Handoff rules`. `docket delegate` treats it as delegated already and prints its old session name, so the running session keeps working.
- Earlier ADRs keep their words; `CONTEXT.md` lists "main thread" and "handoff" as terms to avoid.

## Considered options

- **Bare session names (`chief`, `scout`).** Rejected: they collide between spaces on one machine.
- **Delegates named `<name>-<id>`.** Rejected by Josh: the role belongs in the name.
- **Delegates named after the brief's title.** Rejected: titles change and two can share words; an ID never changes.
- **"Researcher", "helper" or "aide" for delegates.** Rejected: researcher names one kind of work; helper and aide say nothing about the relationship.
