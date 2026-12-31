#!/bin/sh
# Walks the main paths of the built docket in a throwaway space, as Chief and the user would, and
# prints ok or FAIL for each check. Exits 1 on a FAIL. It leaves the space for a closer look.
here=$(cd "$(dirname "$0")" && pwd)
in=$("$here/setup.sh") && [ -x "$in" ] || { echo "FAIL setup"; exit 1; }
t=$(dirname "$in")
fails=0
check() { # name, text the output must hold, command...
	name=$1 want=$2; shift 2
	got=$("$in" "$@" 2>&1)
	case $got in
	*"$want"*) echo "ok   $name" ;;
	*) fails=$((fails + 1)); printf 'FAIL %s\n  want: %s\n  got:  %s\n' "$name" "$want" "$got" ;;
	esac
}
tty() { check "$1" "$2" python3 -c 'import pty, sys; pty.spawn(sys.argv[1:])' docket $3; } # in a terminal
put() { printf '%b\n' "$2" >"$t/space/$1"; }

check 'the docket under test is the built one' "$t/bin/docket" sh -c 'command -v docket'

# Lists and the script the agenda runs.
check 'today: a near deadline' '**due ' docket today
check 'upcoming: a later start' '[g5tr] Clean the gutters' docket upcoming
check 'waiting: longest first' 'for 20 days' docket waiting
check 'review: a decision due' '[c6dr] Pick a paint color' docket review
check 'the agenda script runs docket' '[w4tr] Pay the water bill' sh .claude/skills/agenda/gather.sh

# State commands: archive, unblock, repeat, count, commit.
check 'done unblocks what waited' 'Now a next action: [b2kt]' docket done p1mb --actor agent -m 'Called the plumber'
check 'done repeats a repeating action' 'Next repeat Home/Pay the water bill.md' docket done w4tr --actor agent
check 'done archives the file' 'Pay the water bill.md' ls Home/_archive
check 'defer counts' '(deferrals: 1)' docket defer g5tr +2w
check 'the reason and the actor are in git' 'Called the plumber|agent' git log -3 '--format=%s|%(trailers:key=Actor,valueonly,separator=)'

# Refusals: nothing may reach git.
before=$("$in" git rev-parse HEAD)
put Home/Typo.md '---\nkind: action\ndeadine: 2027-01-01\n---'
check 'commit refuses an unknown field' 'deadine: not a field' docket commit typo
rm "$t/space/Home/Typo.md"
put Home/note.md 'SSN 123-45-6789'
check 'commit refuses a secret' 'looks like it contains' docket commit secret
check 'done refuses other pending changes' 'other changes are pending' docket done g5tr
put Home/note.md 'See [zz9z].'
check 'commit refuses a dead link' '[zz9z] matches no item' docket commit link
rm "$t/space/Home/note.md"
check 'a reason with a secret changes nothing' 'the reason looks like' docket defer g5tr +3w -m 'password: hunter2'
check 'cancel refuses a project with open items' 'still holds 1 open item' docket cancel 'Home/Kitchen repair/project.md'
check 'the refusals committed nothing' "$before" git rev-parse HEAD
check 'the refusals left the space clean' 'clean' sh -c 'test -z "$(git status --porcelain)" && echo clean'

# Sessions, with the stub claude.
check 'chief needs a terminal' 'needs a terminal' docket chief
tty 'chief opens its session' 'arg: docket:space:chief' chief
tty 'scout opens its session' 'arg: docket:space:scout' scout
printf 'Compare gutter guards.\n' >>"$t/space/Home/Clean the gutters.md"
check 'commit saves an edit' 'Committed' docket commit 'Write the brief' --actor agent
tty 'delegate opens on the brief' 'arg: Your brief is docket item [g5tr]' 'delegate g5tr'
check 'the item waits on the delegate' 'waiting on docket:space:delegate:g5tr' docket waiting

# A delegate that writes code starts in a worktree of another repo.
"$in" sh -c "git init -q '$t/app' && cd '$t/app' && git commit -q --allow-empty -m start && git worktree add -q -b leak '$t/app leak'"
put Home/Fix_the_app.md '---\nkind: action\nid: f1xa\n---\nFix the leak in the app.'
check 'commit saves the code brief' 'Committed' docket commit 'Brief the app fix' --actor agent
before=$("$in" git rev-parse HEAD)
inrepo() { check "$1" "$2" python3 -c 'import pty, sys; pty.spawn(sys.argv[1:])' docket delegate f1xa --in "$3"; }
inrepo '--in refuses a folder in the space' 'is in the space' "$t/space/Home"
inrepo '--in refuses a folder in no repo' 'not in a git worktree' "$t/home"
inrepo '--in refuses a missing folder' 'no folder at' "$t/none"
check 'the refusals did not delegate the item' "$before" git rev-parse HEAD
inrepo 'delegate --in starts in the worktree' "STUB claude in $t/app leak" "$t/app leak"
tty 'delegate --resume returns to the worktree' "STUB claude in $t/app leak" 'delegate f1xa --resume'
check 'the code delegate is a Waiting for' 'waiting on docket:space:delegate:f1xa' docket waiting

# Upgrade from an older space.
put .docket/version 0.31.0
"$in" sh -c 'git add -A && git commit -qm "An older space"'
check 'upgrade prints the skipped changelog' 'Changes since docket 0.31.0' docket upgrade
check 'a second upgrade changes nothing' 'already current' docket upgrade

# The cards page, in a browser, with the keys a user presses.
cards="$t/answers"
: >"$cards"
"$in" docket cards .docket/triage/cards-verify.json --no-open --idle 90s >"$cards" 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null' EXIT
i=0
until grep -q ' at http' "$cards" || [ $i -ge 50 ]; do sleep 0.1; i=$((i + 1)); done
url=$(sed -n 's/^cards: .* at //p' "$cards")
code() { check "$1" "$2" curl -s -o /dev/null -w '%{http_code}' "$3" ${4:+-H "$4"} ${5:+-d "$5"}; }
code 'the page refuses a wrong token' 403 "${url%\?*}?t=wrong"
code 'the page refuses another host name' 403 "$url" 'Host: example.com'
code 'the page refuses a form post' 415 "$(echo "$url" | sed 's|/?|/answer?|')" 'Content-Type: text/plain' '{}'
node "$here/page.mjs" "$url" key:x key:u key:i "shot:$t/card.png" key:Enter key:f 'type: Tuesday?' "shot:$t/draft.png" key:ctrl+Enter key:o key:Escape key:Enter key:u key:Enter 'js:window.realFetch=fetch;fetch=()=>Promise.reject(new Error("offline"))' key:Enter 'js:fetch=realFetch' key:Enter >"$t/page" 2>&1
check 'the browser ran without errors' 'clean' sh -c "grep -E 'PAGE ERROR|PAGE LOG|timed out|no Chrome' '$t/page' || echo clean"
check 'the last answer can be undone before it is sent' 'Ready to send' cat "$t/page"
check 'a failed send keeps the page and its answers' 'Not sent: offline' cat "$t/page"
check 'the page closes its tab after it sends the answers' 'tab closed' cat "$t/page"
i=0
while kill -0 $pid 2>/dev/null && [ $i -lt 30 ]; do sleep 0.1; i=$((i + 1)); done
check 'docket cards prints each answer, then done' "p1mb cancel (suggested keep) | Call the plumber
p1mb undo
p1mb keep (opened context) | Call the plumber
d3sk follow-up \"Hi Jordan, \\u003c/script\\u003e\\u003cb\\u003eany news\\u003c/b\\u003e? Tuesday?\" | Get the desk quote
rule-1 adopt | Adopt the rule?
rule-1 undo
rule-1 adopt | Adopt the rule?
done 3" cat "$cards"

echo "$fails failed. The space: $in <command>. Page: $t/page. Screenshots: $t/card.png $t/draft.png"
[ "$fails" = 0 ]
