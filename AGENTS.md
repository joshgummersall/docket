# Instructions

- Always run `go fmt` when making changes
- Run tasks through mise (`mise run test`, `mise run build`); there is no Makefile
- Use the terms in `CONTEXT.md`; read ADR 0011, the current design (it supersedes every earlier ADR), and ADRs 0012 to 0062, which revise it, before changing the space layout, frontmatter fields, commands, skills or Claude's authority
- docket has fourteen commands (ADR 0011 as revised by ADRs 0012, 0029, 0033, 0045 and 0046); a new command should hold a rule, date logic or a process an agent cannot be (such as the server of `docket cards`), never an edit the agent can make to a file
- Every change to a space ends in a git commit with a reason and an actor, made by `docket commit` or a state command
- Each release needs a `## <version>` section at the top of `CHANGELOG.md`, written with the change: what changed, what to watch for, and what Chief must do after upgrading. `docket upgrade` prints it to Chief and the release page shows it, so write for a reader who does not know the code
- To release: write the `## <version>` section in `CHANGELOG.md`, run `mise run test`, commit, then `git tag v<version>` and `git push origin main v<version>`. The Release workflow (`.github/workflows/release.yml`) runs on the `v*` tag: tests, `gofmt`, takes the notes from that changelog section (no section, no release), and runs GoReleaser to publish the binaries and update the Homebrew cask in `homebrew-docket`. Pushing is outward-facing: confirm with Chief first. Check the run with `gh run list --workflow Release`
- `mise run eval` runs the skills with a real `claude` against a made-up space (`evals/`, ADR 0048); run it after a change to a skill, and add a case for a real failure. It costs money, so `mise run test` never runs it
- After a change to the CLI, the cards page or a skill's script, run the `verify` skill (`.claude/skills/verify/`): it drives the built docket in a throwaway space. The Go tests do not run the page's JavaScript
- `docs/principles.md` has the product, design and security principles, the threat model included; read it when a choice is not settled by the code
- Tests use temporary spaces with git isolated from the user's config; never a real space, and never a real `claude` (tests swap `App.claude`)
- The docket skills live in `internal/space/skills/`, embedded in the binary; `docket init` writes them to a space's `.claude/skills/` and `docket upgrade` refreshes them. There is no plugin
- Docket skills ask the user one question at a time in chat, with the facts from the item's file, folder and `git log` that bear on it. The decision cards page (`docket cards`) is the exception: it shows many questions, each a single choice with its facts beside it (ADR 0046)
- A skill keeps the state it drops that must last in `.docket/<skill>/` (`judgment.md`, `last-review`), never as a loose file in `.docket/`

## Agent skills

### Domain docs

Single-context: one root `CONTEXT.md` and `docs/adr/`. See `docs/agents/domain.md`.
