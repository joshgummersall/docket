# Recipe: Apple Calendar in the agenda

Chief reads this when the user wants their Apple Calendar in the agenda. It writes `.docket/calendar.sh`, which the agenda's script runs each time, so the events are never out of date. It covers every account the Calendar app shows, Google and Exchange ones too, as long as the app is set to sync them.

## Before you ask

List the calendars. This changes nothing:

```sh
sqlite3 "file:$HOME/Library/Group%20Containers/group.com.apple.calendar/Calendar.sqlitedb?mode=ro" "select c.title, count(i.ROWID) from Calendar c left join CalendarItem i on i.calendar_id=c.ROWID group by c.ROWID order by 2 desc"
```

If it fails with "authorization denied" or "unable to open", the terminal needs Full Disk Access (System Settings, Privacy & Security), and must be opened again after. Tell the user, and stop until they grant it.

## Ask, one question at a time

- Which calendars to leave out? Suggest the ones the system makes (Birthdays, Holidays, Scheduled Reminders, Found in Mail), and any of workouts or classes.
- How many days after today to show? Suggest 7; 1 for a calendar full of meetings.

## Write the script

Write `.docket/calendar.sh` with the user's values: SKIP is a list such as `'Birthdays','US Holidays'` (double a quote inside a name: `'Dana''s'`), and DAYS is the number of days.

```sh
#!/bin/sh
# Prints the calendar's events for docket's agenda, one a line. Reads only.
sqlite3 "file:$HOME/Library/Group%20Containers/group.com.apple.calendar/Calendar.sqlitedb?mode=ro" "
with e as (
  select distinct i.ROWID id, i.all_day, i.has_recurrences, c.title cal,
    replace(replace(coalesce(i.summary,'(no title)'),char(10),' '),char(13),' ') title,
    coalesce(o.occurrence_start_date,o.occurrence_date)+978307200 s,
    coalesce(o.occurrence_end_date,o.occurrence_start_date,o.occurrence_date)+978307200 f
  from OccurrenceCache o join CalendarItem i on i.ROWID=o.event_id join Calendar c on c.ROWID=i.calendar_id
  where c.title not in (SKIP)),
t as (select *, case when all_day then max(f,s+86399) else f end z from e)
select '- '||date(s,'unixepoch','localtime')||
  case when z-s>86400 then ' to '||date(z-1,'unixepoch','localtime')
       when all_day then ' all day'
       else strftime(' %H:%M-',s,'unixepoch','localtime')||strftime('%H:%M',z,'unixepoch','localtime') end||
  ' '||title||' ('||cal||case when has_recurrences then ', repeats' else '' end||')'
from t where z>unixepoch() and s<unixepoch('now','localtime','start of day','+1 day','+DAYS days','utc')
order by s, all_day desc, title"
```

## Check it

1. Run `sh .docket/calendar.sh`. It must print events or nothing, not an error. On an error about a column or table name, macOS changed the schema: delete the script and tell the user.
2. Show the user the lines and ask whether anything is missing or should not be there. If an invitation they declined shows, look at how its `invitation_status` or `status` in `CalendarItem` differs from an accepted one's, and leave that value out in the `where` line.
3. Commit it. The next agenda has the Calendar section.
