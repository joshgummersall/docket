#!/bin/sh
# Prints everything the agenda needs in one go; clarify uses it too. It only reads the space, and
# keeps one ignored file, .docket/agenda/last, to tell a repeat run that nothing changed (ADR 0047).
# With --if-changed it prints one line instead of the output when that output is the same as the
# last run's. With --week the calendar covers the next 7 days, not only today (ADR 0055), and the
# output is not kept for that comparison. docket upgrade rewrites this file.
cd "$(dirname "$0")/../../.." || exit 1

# show prints each file's path and, for a text file, its first lines.
show='for f; do
  echo "== $f"
  case $f in *.md|*.txt)
    head -n 20 "$f"; echo
    n=$(wc -l < "$f"); [ "$n" -le 20 ] || echo "($((n - 20)) more lines)" ;;
  esac
done'

# state prints a file's state: from its frontmatter, nothing when active.
state() { sed -n '2,/^---/s/^state: *//p' "$1"; }

# actions counts the active actions under a folder. A decision is a record, not work. The lists
# above show only 30 days, so an area can have open work that they lack.
actions() {
  find "$1" -name _archive -prune -o -name '*.md' -exec grep -lE '^kind: action$' {} + | while IFS= read -r a; do
    [ -z "$(state "$a")" ] || [ "$(state "$a")" = active ] && echo x
  done | wc -l | tr -d ' '
}

# calendar prints today's events that are not over, or with --week those of the next 7 days too, or
# one line that says why there are none (ADRs 0054 and 0055).
# .docket/calendar.sh reads a calendar on this machine; .docket/calendar.md tells Chief how to read
# one through a connector into a cache, which counts only when it is from the last hour, today.
# That cache may hold today alone, so the week is always read again.
calendar() {
  cache=.docket/agenda/calendar.md
  through=$(date +%Y-%m-%d) left='nothing left today'
  if [ -n "$week" ]; then
    through=$(date -v+7d +%Y-%m-%d 2>/dev/null || date -d '7 days' +%Y-%m-%d)
    left="no events through $through"
  fi
  if [ -f .docket/calendar.sh ]; then
    fix='check .docket/calendar.sh'
    echo '# Calendar'
    if ! events=$(sh .docket/calendar.sh 2>&1); then
      echo "calendar: could not be read: $(printf '%s\n' "$events" | head -n 1)"
      return
    fi
  elif [ -f .docket/calendar.md ]; then
    fix='for the agenda, read it now as .docket/calendar.md says'
    echo '# Calendar'
    if [ -n "$week" ]; then
      echo "calendar: for the week, read it now through $through as .docket/calendar.md says, whatever number of days it gives"
      return
    fi
    if [ ! -f "$cache" ]; then
      echo "calendar: not read yet; $fix"
      return
    fi
    at=$(sed -n 's/^read at *//p' "$cache" | head -n 1)
    read_at=$(epoch "$at")
    age=$(( $(date +%s) - ${read_at:-0} ))
    if [ "${at%%T*}" != "$(date +%Y-%m-%d)" ] || [ "$age" -gt 3600 ] || [ "$age" -lt -60 ]; then
      echo "calendar: out of date; $fix"
      return
    fi
    events=$(grep -v '^read at' "$cache")
  else
    return
  fi
  # A time that ends before it starts ends the next day, so last night's event may still be going.
  yesterday=$(date -v-1d +%Y-%m-%d 2>/dev/null || date -d yesterday +%Y-%m-%d)
  printf '%s\n' "$events" | awk -v yesterday="$yesterday" -v today="$(date +%Y-%m-%d)" -v through="$through" -v left="$left" -v now="$(date +%H:%M)" -v fix="$fix" '
    BEGIN { d = "[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]"; t = "[0-9][0-9]:[0-9][0-9]" }
    !NF { next }
    $0 ~ "^- " d " to " d " ." { if ($4 >= today && $2 <= through) out[++n] = $0; next }
    $0 ~ "^- " d " all day ." { if ($2 >= today && $2 <= through) out[++n] = $0; next }
    $0 ~ "^- " d " " t "-" t " ." {
      from = substr($3, 1, 5); to = substr($3, 7, 5)
      if (($2 > today && $2 <= through) || ($2 == today && (to < from || to > now)) || ($2 == yesterday && to < from && to > now)) out[++n] = $0
      next
    }
    { if (!bad) bad = $0 }
    END {
      if (bad) { print "calendar: a line is not in the format; " fix ": " bad; exit }
      if (!n) print "calendar: read, " left
      for (i = 1; i <= n; i++) print out[i]
    }'
}

gather() {
  date '+Now: %Y-%m-%dT%H:%M:%S%z'
  # A space with no item, open or archived, is new: the agenda gives way to the interview (ADR 0051).
  find . -path './.*' -prune -o -name '*.md' -exec grep -lE '^kind: ' {} + | grep -q . ||
    echo '# New space: no items yet'
  docket today
  docket upcoming
  docket waiting
  calendar

  echo '# Areas and open projects'
  find . -path './.*' -prune -o -name _archive -prune -o \
    \( -name area.md -o -name project.md \) -print | sort | while IFS= read -r f; do
    s=$(state "$f")
    case $s in done|canceled) continue ;; esac
    case $f in */area.md) s="$(actions "${f%/*}") open actions" ;; esac
    echo "- ${f#./}${s:+ ($s)}"
  done

  echo '# Delegated items'
  # A closed delegate keeps waiting_on and sits in its own folder's _archive/, so skip every one.
  find . -path './.*' -prune -o -name _archive -prune -o -name '*.md' \
    -exec grep -lE '^waiting_on: .*(-delegate-|docket:.*:delegate:)' {} + | sort | while IFS= read -r f; do
    echo "== ${f#./}"
    grep -E '^(id|deadline|waiting_on):|Accepted by the user:' "$f"
    sed -n '/^## Report/,$p' "$f" | head -n 30
  done

  echo '# Inbox'
  find Inbox -type f ! -name '.*' -exec sh -c "$show" sh {} +

  # The template's example source sits in an HTML comment.
  if sed -e '/<!--.*-->/d' -e '/<!--/,/-->/d' .docket/scout.md 2>/dev/null | grep -q '^### '; then
    echo '# Scout findings'
    [ -d .docket/scout/findings ] && find .docket/scout/findings -type f ! -name '.*' -exec sh -c "$show" sh {} +
    echo '# Scout heartbeat'
    cat .docket/scout/heartbeat.md 2>/dev/null || echo 'missing'
  else
    echo '# Scout has no sources'
  fi

  echo '# Review'
  # review_days in config.toml wins; scout.md's review: line is the fallback.
  days=$(sed -n 's/^review_days *= *\([0-9][0-9]*\).*/\1/p' .docket/config.toml 2>/dev/null | head -n 1)
  if [ "$days" = 0 ]; then
    echo 'review: off'
  elif [ -n "$days" ]; then
    echo "review: ${days}d"
  else
    grep '^review:' .docket/scout.md 2>/dev/null
  fi
  # The date moved from .docket/last-review in ADR 0046; docket upgrade moves the file.
  last=.docket/review/last-review
  [ -f "$last" ] || last=.docket/last-review
  if [ -f "$last" ]; then
    echo "last review: $(cat "$last")"
  else
    echo "no review yet; first commit: $(git log --reverse --format=%cs | head -n 1)"
  fi
}

# epoch prints a timestamp as seconds, on macOS or GNU date; nothing when it cannot.
epoch() {
  t=$(echo "$1" | sed 's/\([+-][0-9][0-9]\):\([0-9][0-9]\)$/\1\2/')
  date -j -f '%Y-%m-%dT%H:%M:%S%z' "$t" +%s 2>/dev/null || date -d "$1" +%s 2>/dev/null
}

# With no template, macOS's mktemp ignores TMPDIR, and Claude Code's sandbox refuses the write.
out=$(mktemp "${TMPDIR:-/tmp}/docket.XXXXXX") || exit 1
trap 'rm -f "$out"' EXIT
week=
[ "$1" != --week ] || week=1
gather > "$out"
if [ -n "$week" ]; then
  cat "$out"
  exit 0
fi

# Scout writes its heartbeat on every pass, so its times and counts would change the output each
# time. Take the times, the empty-check counts and the last-pass line out of the heartbeat for the comparison, and add one line for what a time decides:
# whether Scout's next wake is more than 15 minutes past.
late=
wake=$(sed -n 's/^next wake: *//p' .docket/scout/heartbeat.md 2>/dev/null | head -n 1)
if [ -n "$wake" ]; then
  w=$(epoch "$wake")
  [ -n "$w" ] && [ "$(( $(date +%s) - w ))" -gt 900 ] && late=' scout-late'
fi
sum=$(grep -v '^Now:' "$out" | awk '
  /^# Scout heartbeat/ { h = 1 }
  h && /^last pass:/ { next }
  h { gsub(/[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9:+-]+/, "T"); gsub(/[0-9][0-9]:[0-9][0-9]/, "HH:MM"); gsub(/\([0-9]+ empty\)/, "(N empty)") }
  { print }' | cksum | cut -d' ' -f1)"$late"

last=.docket/agenda/last
if [ "$1" = --if-changed ] && [ -f "$last" ] && [ "$(sed 's/ [0-9:]*$//' "$last")" = "$sum" ]; then
  echo "unchanged: the agenda is the same as the one printed at $(awk '{print $NF}' "$last")"
  exit 0
fi
mkdir -p .docket/agenda && echo "$sum $(date +%H:%M)" > "$last"
cat "$out"
