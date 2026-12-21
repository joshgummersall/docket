#!/bin/sh
# Tells Chief when its session has grown past the point where a fresh one is cheaper (ADR 0049).
# Chief cannot see its own context size; this reads it from the session's log, and prints one line
# only when the size is over context_nudge (config.toml, default 2.5) times what the session
# started with, and a second, stronger line past twice that. It says each once, then speaks again
# only at each further multiple; what it said is in .docket/sessions/<name>.nudged. Otherwise it
# prints nothing. With -v it prints the size, and never the nudge. "scout" or "delegate <id>" in place of Chief's own session measures that
# session instead (always printing). It changes nothing but that file. docket upgrade rewrites this file.
cd "$(dirname "$0")/../../.." || exit 1

verbose=0
[ "$1" = -v ] && { verbose=1; shift; }
case "$1" in
  ""|chief) who=chief; glob="*-chief" ;;
  scout) who=scout; glob="*-scout" ;;
  delegate) case "$2" in ""|*[!A-Za-z0-9._-]*) echo "usage: context.sh [-v] delegate <id>" >&2; exit 2 ;; esac
    who="delegate $2"; glob="*-delegate-$2" ;;
  *) echo "usage: context.sh [-v] [chief | scout | delegate <id>]" >&2; exit 2 ;;
esac

nudge=$(sed -n 's/^context_nudge *= *\([0-9][0-9.]*\).*/\1/p' .docket/config.toml 2>/dev/null | head -n 1)
[ -n "$nudge" ] || nudge=2.5
# The nudge is Chief's. For Scout or a delegate the script only measures.
[ "$who" = chief ] || { verbose=1; nudge=1000000; }

# docket opens each session with a hook that saves Claude Code's SessionStart input to
# .docket/sessions/<name>.json; its transcript_path is the session's own log, so a second session
# in the space cannot be mistaken for it. A new conversation (/clear, a fresh start) overwrites it.
note() { [ "$verbose" = 1 ] && echo "context: $1"; exit 0; }
sessionfile=$(ls -t .docket/sessions/$glob.json 2>/dev/null | head -n 1)
[ -n "$sessionfile" ] || note "no saved $who session in .docket/sessions"
log=$(sed -n 's/.*"transcript_path": *"\([^"]*\)".*/\1/p' "$sessionfile" | head -n 1)
[ -f "$log" ] || note "no log yet for $who ($sessionfile names ${log:-no transcript_path})"
[ "$verbose" = 1 ] && echo "context: $who log $log"

# The highest multiple already spoken of in this conversation, whose log the file names.
state="${sessionfile%.json}.nudged"
said=0
[ "$(sed -n 2p "$state" 2>/dev/null)" = "$log" ] && said=$(sed -n 1p "$state")

# The first model call with real usage is the start; the last one is now. A call's context is its
# input, cache read and cache write tokens together. The log repeats a call's usage on each of its
# lines, which changes nothing here.
grep '"type":"assistant"' "$log" | grep -v '"isSidechain":true' | awk -v nudge="$nudge" -v verbose="$verbose" -v said="$said" -v state="$state" -v log_path="$log" '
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
    if (verbose) {
      printf "Context: %dk tokens, %.1f times the %dk this session started with%s.\n", k, ratio, s, (nudge < 1000 ? sprintf("; the nudge comes at %.1f times", nudge) : "")
      exit
    }
    # Compaction makes a session small again, and the count starts over.
    level = int(ratio / nudge)
    if (level > said || level == 0) printf "%d\n%s\n", level, log_path > state
    if (level <= said) exit
    if (level >= 2)
      printf "Context: %dk tokens, %.1f times the %dk this session started with. Compaction is near. Tell the user in this message, as its last line, set apart and starting with 🌱, in plain words: this session has grown to %dk tokens, every turn rereads all of it, and Claude Code will soon compact it and may lose what only the conversation holds. File what only the conversation holds first, then say everything is filed and they can type `/clear` and send any message (\"go\") for a fresh start, or close this session and run `docket chief`.\n", k, ratio, s, k
    else
      printf "Context: %dk tokens, %.1f times the %dk this session started with. Tell the user, as the last line of this message, set apart and starting with 🌱, in plain words, why: this session has grown to %dk tokens (it started at %dk), and every turn rereads all of it, so a fresh session is cheaper and faster. Then say everything is filed and they can type `/clear` and send any message (\"go\") for a fresh start, or close this session and run `docket chief`.\n", k, ratio, s, k, s
  }'
