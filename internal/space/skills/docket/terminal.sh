#!/bin/sh
# Opens and closes the terminals of Scout and the delegates (ADR 0057). Chief runs it.
#   terminal.sh open <session name> <title> <command...>   opens a terminal that runs the command,
#     notes its ID in .docket/sessions/ and prints its first screen
#   terminal.sh close <session name>   closes the terminal noted there and deletes the note
# How to drive the terminal app is in .docket/terminal.sh, which is the user's (see terminals.md).
# This file holds what must hold in any app: the ID is noted, and this session's own terminal is
# never closed. docket upgrade rewrites this file.
cd "$(dirname "$0")/../../.." || exit 1

die() { echo "terminal: $1" >&2; exit 1; }
usage() { echo "usage: terminal.sh open <session name> <title> <command...> | close <session name>" >&2; exit 2; }

tool=.docket/terminal.sh
case "$2" in ""|-*|*[!A-Za-z0-9._:-]*) usage ;; esac
# <name>:docket:scout is noted in <name>-scout.terminal, as docket names the session's other files.
note=.docket/sessions/$(printf '%s' "$2" | sed 's/:docket:/-/; s/:/-/g').terminal
[ -f "$tool" ] || die "no $tool; see .claude/skills/docket/terminals.md"
# Without its own ID it cannot tell its own terminal from another, so it does nothing.
self=$(sh "$tool" self) && [ -n "$self" ] || die "$tool self gave no ID, so nothing was done"

case "$1" in
  open)
    [ $# -ge 4 ] || usage
    title=$3; shift 3
    id=$(sh "$tool" open "$title" "$@") || die "$tool open failed; look for a new terminal before you try again"
    [ -n "$id" ] && [ "$(printf '%s\n' "$id" | wc -l)" -eq 1 ] || die "$tool open must print one ID and nothing else; it printed: $id"
    [ "$id" != "$self" ] || die "$tool open printed this session's own ID, not the new terminal's; fix it. Nothing was noted"
    mkdir -p .docket/sessions
    [ -f .docket/sessions/.gitignore ] || echo '*' >.docket/sessions/.gitignore
    printf '%s\n' "$id" >"$note" || die "opened $id, but could not write $note"
    echo "opened $id, noted in $note. Its screen:"
    sleep "${DOCKET_TERMINAL_WAIT:-3}"
    sh "$tool" show "$id" || die "cannot show $id; the command may have ended at once"
    ;;
  close)
    [ $# -eq 2 ] || usage
    [ -s "$note" ] || die "no terminal is noted for $note; find it by hand, and check that it is not $self, which is your own"
    id=$(cat "$note")
    [ "$id" != "$self" ] || die "$note names this session's own terminal; nothing was closed"
    sh "$tool" close "$id" || die "could not close $id; it may be closed already. If it is, delete $note"
    rm -f "$note"
    echo "closed $id"
    ;;
  *) usage ;;
esac
