# Opening terminals

Chief reads this once, to set up how it opens and closes the terminals of Scout and the delegates here. It writes `.docket/terminal.sh`, a small script for the user's terminal app. Chief never runs that file itself: it runs `.claude/skills/docket/terminal.sh`, which calls it, notes each new terminal's ID and refuses to close Chief's own.

## What the script does

`sh .docket/terminal.sh` runs in the space's folder and takes one of four verbs:

- `self` prints the ID of the terminal that this shell runs in.
- `open <title> <command...>` opens a new terminal in this folder that runs the command, without taking the focus, and prints the new terminal's ID and nothing else. The title is the session name, such as `docket:<name>:scout` or `docket:<name>:delegate:<id>`: show it whole and unchanged, so the user can match the terminal to its session.
- `show <id>` prints what is on that terminal's screen.
- `close <id>` closes that terminal.

`self` and `open` must print IDs of the same form, since they are compared. Take the new ID from the field that the app documents for it, never from the first ID in its output: that can be Chief's own terminal. Keep the command's words apart (`"$@"`), because the folder's path can hold spaces.

## Rex

```sh
#!/bin/sh
# Opens, shows and closes Rex terminals for .claude/skills/docket/terminal.sh. Needs jq.
case "$1" in
  self) printf '%s\n' "$REX_BLOCK" ;;
  open) title=$2; shift 2
    # The new pane is .block_ids[0]; anchor_id, which comes first, is the caller's own.
    out=$(rex window new "$title" -c "$PWD" --focus=false --json -- "$@") && printf '%s\n' "$out" | jq -er '.block_ids[0]' ;;
  show) rex capture -b "$2" --trim ;;
  close) rex block close "$2" ;;
  *) exit 2 ;;
esac
```

## Another app

Read the app's help or its skill for the four verbs, and write the script in the same form. If the app cannot do one of them, do not write the script: put in `.docket/space.md` how to open a terminal, or that the user opens them.

## Check it

1. Run `sh .claude/skills/docket/terminal.sh open check sh -c 'echo ready; sleep 60'`. It must print an ID and a screen that says `ready`.
2. Run `sh .docket/terminal.sh self`. The ID must differ from the one in step 1.
3. Run `sh .claude/skills/docket/terminal.sh close check`. The new terminal must close, and yours must stay.
4. Take out of `.docket/space.md` what the script now does, and commit both.
