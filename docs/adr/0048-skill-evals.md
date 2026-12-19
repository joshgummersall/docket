# Evals for the skills, on a made-up space

Josh asked for evals he can use from now on that are relevant to his own space but safe to commit (2026-12-19). The skills are text that a model follows, so a change to them can only be checked by running them. Chief's test runs in his real space found real problems (a judgment line that was never committed, a cancel of a project that holds a decision, an area card with no rule), and each was found by hand. No new command, kind or field.

## Decision

- **`evals/` runs the skills with a real `claude -p`** against a fixture space, behind the build tag `eval`, through `mise run eval`. `mise run test` does not run it: it costs money and is not deterministic.
- **The fixture has the shape of the personal space and none of its content.** Six areas and one item for each review finding, built by `newFixture` with invented names, places and amounts. Dates are relative to today; commits are backdated so the review sees age. A real space's text never enters the repo. `TestFixture` checks that `docket review` finds what each case expects.
- **Checks are on files, git and the cards file, first.** A case reads the cards file the skill wrote and validates it with `docket cards` itself, checks that every finding has a card with a valid suggestion, and checks that git has the commits with the user's words and that nothing is left uncommitted. A model judge (Haiku, with a written rubric) grades only wording, such as a follow-up draft.
- **The run is boxed.** `claude -p` loads only the space's own settings, in `dontAsk` mode with a short list of tools; a refusal is printed. A case stops after it writes the cards file, since no one can open the page.
- **Cost is a result.** Every case records dollars, turns and tokens to `evals/results.jsonl` (ignored by git), so the token budget of the agenda and review can be watched.
- **New cases come from real failures**, written as the smallest invented space that shows them.

## Consequences

- A change to a skill has a way to be checked before it reaches a space. The first run already found a bug: the cards procedure told Chief to append to `judgment.md` but not to commit it.
- A case can fail by chance. A new case runs three times before it is trusted, and a flaky one is fixed or dropped.
- The evals use the `claude` on the machine and its sign-in, so they run only where Josh runs them.
- Tests in `internal/` still never call a real `claude` (`AGENTS.md`); this is a separate suite.

## Considered options

- **Copy a scrubbed slice of the real space.** Rejected: scrubbing can miss a name or an amount, and the repo is public.
- **Judge everything with a model.** Rejected: slow, costly and soft. Most of what a skill must get right is in files and git.
- **Run the evals in CI.** Not now: Josh is the only user, and a CI run needs an API key in the repo's secrets.
