# The agenda shows today, and the week on request

ADR 0054 showed today and tomorrow in full, then what was out of the ordinary for some days more. Josh wants the agenda's calendar to hold today only, and to ask for a weekly overview when he wants one. Revises ADR 0054. No new commands, kinds or fields.

## Decision

- **The Calendar section shows only today's events that are not over.** `gather.sh` drops the rest, so Chief does not choose.
- **`gather.sh --week` covers today and the next 7 days.** Chief runs it only when the user asks about the week, and writes one list by day of events and dated items. It never offers it.
- **A connector is always read again for the week.** Its cache may hold today alone, and a week request is rare. The agenda itself now reads one day, which costs less in a full calendar.
- **The recipes no longer ask how many days to show.** The Apple script reads 7 days ahead, which costs nothing.
- **Due keeps its three days.** A deadline needs warning before its day; an event needs only to be attended.

## Consequences

- The agenda no longer mentions an appointment two days away, the case that started ADR 0054. Asking about the week shows it. Scout, when it watches the calendar, still raises an event that needs something done first.
- A `.docket/calendar.sh` written with fewer than 7 days gives a short week, and the script cannot tell. The changelog tells Chief to change it.
- A `--week` run does not touch `.docket/agenda/last`, so `--if-changed` still compares with the last agenda.

## Considered options

- **Tell Chief to show only today, and leave the script as it was.** Rejected: ADR 0054 found that the script judges more reliably than Chief.
- **Record in the cache which days it covers.** Rejected: one more thing to judge, to save a rare read.
- **A `/week` skill.** Rejected: the same data and rules as the agenda.
