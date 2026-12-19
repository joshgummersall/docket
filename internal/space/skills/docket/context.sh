#!/bin/sh
# Tells Chief when its session has grown past the point where a fresh one is cheaper (ADR 0049).
# Chief cannot see its own context size; this reads it from the session's log, and prints one line
# only when the size is over context_nudge (config.toml, default 2.5) times what the session
# started with, and a second, stronger line past twice that. Under both it prints nothing; with -v
# it always prints the size. It reads logs and changes nothing. docket upgrade rewrites this file.
cd "$(dirname "$0")/../../.." || exit 1

verbose=0
[ "$1" = -v ] && verbose=1

nudge=$(sed -n 's/^context_nudge *= *\([0-9][0-9.]*\).*/\1/p' .docket/config.toml 2>/dev/null | head -n 1)
[ -n "$nudge" ] || nudge=2.5

# Claude Code keeps a session's log in a folder named for the space's path, every character but
# a letter or digit changed to a hyphen. Scout and delegates log there too: Chief's is the newest
# one whose first prompt says "You are <name>-chief".
dir="${CLAUDE_CONFIG_DIR:-$HOME/.claude}/projects/$(pwd -P | sed 's/[^A-Za-z0-9]/-/g')"
log=
for f in $(ls -t "$dir"/*.jsonl 2>/dev/null); do
  if grep -m 1 '"type":"user"' "$f" | grep -q 'You are [A-Za-z0-9._-]*-chief'; then
    log=$f
    break
  fi
done
[ -n "$log" ] || { [ "$verbose" = 1 ] && echo "context: no Chief session log found in $dir"; exit 0; }

# The first model call with real usage is the start; the last one is now. A call's context is its
# input, cache read and cache write tokens together. The log repeats a call's usage on each of its
# lines, which changes nothing here.
grep '"type":"assistant"' "$log" | grep -v '"isSidechain":true' | awk -v nudge="$nudge" -v verbose="$verbose" '
  function num(s, key,   m) { if (match(s, "\"" key "\":[0-9]+")) { m = substr(s, RSTART, RLENGTH); sub(/.*:/, "", m); return m + 0 } return 0 }
  /"model":"<synthetic>"/ { next }
  {
    t = num($0, "input_tokens") + num($0, "cache_read_input_tokens") + num($0, "cache_creation_input_tokens")
    if (t == 0) next
    if (!start) start = t
    now = t
  }
  END {
    if (!start) exit
    ratio = now / start
    k = int(now / 1000 + 0.5); s = int(start / 1000 + 0.5)
    if (ratio >= 2 * nudge)
      printf "Context: %dk tokens, %.1f times the %dk this session started with. Compaction is near. Tell the user at once, first in your message and in plain words: this session has grown to %dk tokens, every turn rereads all of it, and Claude Code will soon compact it and may lose what only the conversation holds. File what only the conversation holds first, then say everything is filed and they can close this session and run `docket chief` for a fresh one.\n", k, ratio, s, k
    else if (ratio >= nudge)
      printf "Context: %dk tokens, %.1f times the %dk this session started with. At the next break, tell the user, first in your message and in plain words, why: this session has grown to %dk tokens (it started at %dk), and every turn rereads all of it, so a fresh session is cheaper and faster. Then say everything is filed and they can close this session and run `docket chief`.\n", k, ratio, s, k, s
    else if (verbose)
      printf "Context: %dk tokens, %.1f times the %dk this session started with; the nudge comes at %.1f times.\n", k, ratio, s, nudge
  }'
