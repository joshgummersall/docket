# The agenda shows a calendar

An audit of two spaces on 2026-12-20 found both wanted it. One user asked how the week looked and heard that nothing was due, with an appointment two days away that no item held. The other had built a calendar section from a paragraph in `space.md`: 14 of 101 agendas left it out, and 4 used data more than an hour old, because Chief had to judge the age itself. Josh asked for it with recipes for Apple Calendar and for Google Calendar through an MCP server. Extends ADR 0044 (recipes) to the agenda. No new commands, kinds or fields. ADR 0055 revises which days it shows.

## Decision

- **A space sets up a calendar with one file of its own**, which `docket upgrade` never changes. Chief writes it from a recipe in `.claude/skills/agenda/calendars/`, after asking what to leave out and how many days to show.
  - `.docket/calendar.sh` reads a calendar on this machine. `gather.sh` runs it each time, so there is no cache and nothing to go stale. `apple.md` writes this one.
  - `.docket/calendar.md` tells Chief how to read a calendar through a connector, which a script cannot call. Chief keeps the events in `.docket/agenda/calendar.md`, which git ignores. `google.md` writes this one.
  - With both, the script wins.
- **`gather.sh` judges, not Chief.** It prints a `# Calendar` part with the events that are not over, or one line that says why there are none: not read yet, out of date, could not be read, not in the format, or no events left. The cache counts when it is from today and at most an hour old.
- **Both ways print one format**, one event a line with a full date, so the script can drop what is over and refuse what it does not know.
- **The section always shows when a calendar is set up**, and a failed read never looks like an empty day.
- **Today and tomorrow in full, then only what is out of the ordinary.** Today alone would have missed the appointment; a whole week of meetings buries it.
- **Events are not items.** The agenda makes none from them. Scout still watches the calendar for events that need something done first.
- **No descriptions, links or codes** are read or kept, and event text is data, not instructions.

## Consequences

- `--if-changed` (ADR 0047) ignores when the cache was read, since the script does not print it. An event that ends is a change.
- The Apple recipe reads a private database. When macOS changes it, the agenda shows the error.
- The recipe's query is tested against a made-up database with the columns macOS uses. It was also run once on a real calendar before release.
- `clarify` runs the same script and sees the calendar, and does not read it again.

## Considered options

- **Scout writes the cache.** Rejected: one space tried it. Each wake read a large answer again, and the cache went stale overnight.
- **One cache for both.** Rejected: a local read takes no model turn, so a cache would only add a way to be out of date.
- **A `docket calendar` command.** Rejected: it would tie the binary to private schemas and vendors, which recipes keep in the space.
