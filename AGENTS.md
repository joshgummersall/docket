# Instructions

- Always run `go fmt` when making changes
- Run tasks through mise (`mise run test`, `mise run build`); there is no Makefile
- Use the terms in `CONTEXT.md`; read `docs/adr/` before changing storage, events or Claude's authority
- Every change to an Item goes through an Event; never update `items` without writing one
- Docket skills ask the user one question at a time, with `docket context <id>` attached

## Agent skills

### Domain docs

Single-context: one root `CONTEXT.md` and `docs/adr/`. See `docs/agents/domain.md`.
