# A new space starts with an interview

A new user's first `docket chief` ran the agenda on an empty space, and the steps for a first session were only in the README, which Chief does not read. Josh: docket is "only useful once you get through a brain dump" (2026-12-20). Revises ADR 0012 and ADR 0035 for a new space. No new commands, kinds or fields.

## Decision

- **A new skill, `/interview`, is a brain dump first.** It asks for everything on the user's mind, prompts for the parts of life they left out, proposes areas and items from that list, files them on one yes, and ends with the first agenda.
- **It starts by itself in a new space.** `gather.sh` prints `# New space` when no file has a `kind:`, and the agenda skill then follows `/interview` in place of the agenda. Any item at all ends this, so an existing space never sees it.
- **`Inbox/Brain dump.md` holds the progress.** Each line is committed as the user says it and leaves the file when it is filed. The user can stop, crash or `/clear` at any point, and there is no "finished" flag.
- **Listening and sorting are separate.** Chief asks nothing about an item until the user has run dry.
- **One yes covers the areas.** Chief still asks before it creates them (ADR 0011), once for the whole map.
- **Preferences, people and Scout are not asked about.** Chief learns them in use; asking first puts setup in front of the value.

- **In a space with items it probes from what is there** (0.28.1). Josh asked to be "re-probed" periodically (2026-12-20). Chief aims its prompts at quiet areas, projects that just closed and dates ahead, files clear lines without showing a map, and asks first only for a new area. A finished `/review` ends with a line that offers it, so it needs no schedule of its own.

## Consequences

- `/review` checks what the space holds; `/interview` asks for what it lacks. Neither does the other's work.
- Lines still unclear after five questions stay in the inbox, where the agenda shows them and `/clarify` files them.
- A user who skips gets the offer again at the next `docket chief`, until the space has an item.

## Considered options

- **A command, or questions in `docket init`.** Rejected: a brain dump needs an agent to listen and sort, and a command holds a rule, not a conversation.
- **A full setup interview** (name, hours, tone, people, sources). Rejected: a user who leaves after five minutes would have settings and no list.
- **Ask for the areas first.** Rejected: naming the parts of your life cold is harder than agreeing to ones drawn from your own list.
