# Instructions

- Always run `go fmt` when making changes
- Run tasks through mise (`mise run test`, `mise run build`); there is no Makefile
- Use the terms in `CONTEXT.md`; read ADR 0011, the current design (it supersedes every earlier ADR), and ADRs 0012 to 0018, which revise it, before changing the space layout, frontmatter fields, commands, skills or Claude's authority
- docket has exactly the eleven commands in ADR 0011 as revised by ADR 0012; add one only where a rule or date logic lives, never for an edit the agent can make to a file
- Every change to a space ends in a git commit with a reason and an actor, made by `docket commit` or a state command
- Tests use temporary spaces with git isolated from the user's config; never a real space, and never a real `claude` (tests swap `App.claude`)
- The docket skills live in `internal/space/skills/`, embedded in the binary; `docket init` writes them to a space's `.claude/skills/`. There is no plugin
- Docket skills ask the user one question at a time, with the facts from the item's file, folder and `git log` that bear on it

## Agent skills

### Domain docs

Single-context: one root `CONTEXT.md` and `docs/adr/`. See `docs/agents/domain.md`.
