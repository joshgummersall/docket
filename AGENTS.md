# Instructions

- Always run `go fmt` when making changes
- Run tasks through mise (`mise run test`, `mise run build`); there is no Makefile
- Use the terms in `CONTEXT.md`; read ADR 0011, the current design (it supersedes every earlier ADR), and ADRs 0012 to 0045, which revise it, before changing the space layout, frontmatter fields, commands, skills or Claude's authority
- docket has fourteen commands (ADR 0011 as revised by ADRs 0012, 0029, 0033 and 0045); a new command should hold a rule, date logic or a process an agent cannot be (such as the server of `docket triage`), never an edit the agent can make to a file
- Every change to a space ends in a git commit with a reason and an actor, made by `docket commit` or a state command
- Each release needs a `## <version>` section at the top of `CHANGELOG.md`, written with the change: what changed, what to watch for, and what Chief must do after upgrading. `docket upgrade` prints it to Chief and the release page shows it, so write for a reader who does not know the code
- Tests use temporary spaces with git isolated from the user's config; never a real space, and never a real `claude` (tests swap `App.claude`)
- The docket skills live in `internal/space/skills/`, embedded in the binary; `docket init` writes them to a space's `.claude/skills/` and `docket upgrade` refreshes them. There is no plugin
- Docket skills ask the user one question at a time, with the facts from the item's file, folder and `git log` that bear on it

## Agent skills

### Domain docs

Single-context: one root `CONTEXT.md` and `docs/adr/`. See `docs/agents/domain.md`.
