# Instructions

- Always run `go fmt` when making changes
- Run tasks through mise (`mise run test`, `mise run build`); there is no Makefile
- Use the terms in `CONTEXT.md`; read ADR 0011, the current design (it supersedes every earlier ADR), before changing the space layout, frontmatter fields, commands or Claude's authority
- docket has exactly the nine commands in ADR 0011; add one only where a rule or date logic lives, never for an edit Claude can make to a file
- Every change to a space ends in a git commit with a reason and an actor, made by `docket commit` or a state command
- Tests use temporary spaces with git isolated from the user's config; never a real space
- Docket skills ask the user one question at a time, with the facts from the item's file, folder and `git log` that bear on it

## Agent skills

### Domain docs

Single-context: one root `CONTEXT.md` and `docs/adr/`. See `docs/agents/domain.md`.
