#!/bin/sh
# Prints everything the agenda needs in one go; clarify uses it too. It only reads the space.
# docket upgrade rewrites this file.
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
  find "$1" -name '*.md' -exec grep -lE '^kind: action$' {} + | while IFS= read -r a; do
    [ -z "$(state "$a")" ] || [ "$(state "$a")" = active ] && echo x
  done | wc -l | tr -d ' '
}

date '+Now: %Y-%m-%dT%H:%M:%S%z'
docket today
docket upcoming
docket waiting

echo '# Areas and open projects'
find . -path './.*' -prune -o -path ./_archive -prune -o \
  \( -name area.md -o -name project.md \) -print | sort | while IFS= read -r f; do
  s=$(state "$f")
  case $s in done|canceled) continue ;; esac
  case $f in */area.md) s="$(actions "${f%/*}") open actions" ;; esac
  echo "- ${f#./}${s:+ ($s)}"
done

echo '# Delegated items'
find . -path './.*' -prune -o -path ./_archive -prune -o -name '*.md' \
  -exec grep -lE '^waiting_on: .*-delegate-' {} + | sort | while IFS= read -r f; do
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
