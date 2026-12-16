# When to compact is the user's choice

ADR 0028 had docket set `"autoCompactWindow": 150000` in each space. After a day of use Josh found it "rough" (2026-12-16) and asked to leave the choice to the user. Revises ADR 0028; the rest of it stands.

## Decision

- **docket does not set `autoCompactWindow`.** `init` and `upgrade` add only `bashEditDiffEnabled` (ADR 0020). A user who wants early compaction sets it in `.claude/settings.local.json`.
- **The changelog has Chief remove the old value.** `upgrade` does not: it cannot tell docket's 150000 from one the user chose.

## Consequences

- A long session can cost more again. The fresh Chief each day and the subagents for bulky reads (ADR 0028) now carry the saving.
