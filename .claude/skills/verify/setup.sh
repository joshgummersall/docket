#!/bin/sh
# Builds docket from this checkout and makes a throwaway space for it, then prints the path of
# `in`, a script that runs a command in that space. Under `in`, docket is the one just built, claude is a stub that prints
# its arguments, and HOME and git's config are throwaway too. Every name in the space is invented.
set -eu
repo=$(cd "$(dirname "$0")/../../.." && pwd)
t=$(mktemp -d "${TMPDIR:-/tmp}/docket-verify.XXXXXX")
t=$(cd "$t" && pwd -P)
mkdir "$t/bin" "$t/home"
# Built as the changelog's newest version: a development build stamps no version, so upgrade would find nothing to do.
version=$(sed -n 's/^## \([0-9.]*\)$/\1/p' "$repo/CHANGELOG.md" | head -n 1)
(cd "$repo" && go build -ldflags "-X github.com/joshgummersall/docket/internal/cli.version=$version" -o "$t/bin/docket" ./cmd/docket)

cat >"$t/bin/claude" <<'STUB'
#!/bin/sh
echo "STUB claude in $PWD"
for a; do printf 'arg: %s\n' "$a"; done
STUB

cat >"$t/in" <<IN
#!/bin/sh
cd "$t/space" || exit 1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export HOME="$t/home" PATH="$t/bin:\$PATH" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=verify GIT_AUTHOR_EMAIL=verify@example.com GIT_COMMITTER_NAME=verify GIT_COMMITTER_EMAIL=verify@example.com
exec "\$@"
IN
chmod +x "$t/bin/claude" "$t/in"

mkdir "$t/space"
"$t/in" docket init . >/dev/null

day() { date -v"$1"d +%F 2>/dev/null || date -d "$1 day" +%F; } # macOS, then Linux
item() { # path, frontmatter lines, body
	mkdir -p "$t/space/$(dirname "$1")"
	printf -- '---\n%b\n---\n%b\n' "$2" "${3:-}" >"$t/space/$1"
}
item Home/area.md 'kind: area'
item Travel/area.md 'kind: area'
item 'Home/Kitchen repair/project.md' 'kind: project'
item 'Home/Kitchen repair/Call the plumber.md' 'kind: action\nid: p1mb' 'Ask for a quote.'
item 'Home/Kitchen repair/Book the repair.md' 'kind: action\nid: b2kt\nwaiting_on: "[p1mb]"'
item 'Home/Pay the water bill.md' "kind: action\nid: w4tr\ndeadline: $(day +2)\nrepeat: every month"
item 'Home/Get the desk quote.md' "kind: action\nid: d3sk\nwaiting_on: Jordan Reyes\nwaiting_since: $(day -20)"
item 'Home/Clean the gutters.md' "kind: action\nid: g5tr\nstart: $(day +10)"
item 'Home/Pick a paint color.md' "kind: decision\nid: c6dr\nrevisit: $(day -1)" '## Why\nIt hides marks.'
item 'Travel/Learn to sail.md' 'kind: action\nid: s7ak\nstate: someday'
"$t/in" docket commit 'Add the verify items' --actor agent >/dev/null

# Cards for docket cards: the default moves, a text option with a draft that tries to break the page, and a date option.
mkdir -p "$t/space/.docket/triage"
cat >"$t/space/.docket/triage/cards-verify.json" <<'JSON'
{"scope": "Verify", "cards": [
  {"id": "p1mb", "title": "Call the plumber", "rec": {"move": "keep", "reason": "The repair waits on it."}, "context": "First line.\nSecond line."},
  {"id": "d3sk", "title": "Get the desk quote", "waiting": "Jordan Reyes", "rec": {"move": "follow-up", "reason": "20 days."},
   "draft": "Hi Jordan, </script><b>any news</b>?",
   "options": [{"move": "keep-waiting", "label": "Keep waiting"}, {"move": "follow-up", "label": "Follow up", "input": "text"}]},
  {"id": "rule-1", "kind": "note", "title": "Adopt the rule?", "rec": {"move": "adopt"}, "options": [{"move": "adopt", "label": "Adopt"}, {"move": "on-date", "label": "On a date", "input": "date"}]}]}
JSON

echo "$t/in"
