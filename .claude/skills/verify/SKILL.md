---
name: verify
description: Check a change to docket end to end. Builds the CLI from this checkout and drives it, and the docket cards page in a browser, in a throwaway space. Use after a change to the CLI, the cards page or a script in a docket skill, and before you say it works.
---

# Verify docket

`mise run test` checks the code. This checks what a user gets: the built binary, real git, and the cards page with real key presses. The Go tests never run the page's JavaScript, so a change to `cards_page.html` is untested until you do this.

It needs Go, git, curl, python3, Node 22 and Chrome (`CHROME=<path>` when it is not in the usual place). It takes about 10 seconds, costs nothing and never runs a real `claude`.

## 1. Run the walk

```
.claude/skills/verify/walk.sh
```

It prints `ok` or `FAIL` for each check, then the path of `in` for the space it made. Every check must pass. On a FAIL, find out whether docket or the walk is wrong; never loosen a check to make it pass.

## 2. Drive what you changed

The walk covers the main paths, not your change. Use the change as the user or Chief would, in the walk's space or a new one (`.claude/skills/verify/setup.sh` makes one and prints its `in`):

```
"<path>/in" docket today
"<path>/in" sh -c 'printf "..." >Home/x.md; docket commit "why" --actor agent'
"<path>/in" python3 -c 'import pty, sys; pty.spawn(sys.argv[1:])' docket chief
```

**Run every command through `in`, by its full path.** It puts the built `docket` first on `PATH`, a stub `claude` that prints its arguments, and an empty `HOME` and git config. Without it you run the user's installed `docket`, maybe on their real space. The third line gives `chief`, `scout` or `delegate` the terminal it needs.

Try what should be refused too, and check `git log` and `git status` in the space after it.

For the page, start `"<path>/in" docket cards .docket/triage/cards-verify.json --no-open` in the background, take the address it prints, and press keys:

```
node .claude/skills/verify/page.mjs "<address>" key:x key:u key:f "type: more" shot:<path>/after.png key:ctrl+Enter
```

It prints what the page shows after each step, any script error, and `tab closed` when the page closes itself. `js:<code>` runs code in the page: `js:history.pushState(1,"")` makes Chrome refuse to close the tab. Edit the cards file for the case you need. Compare the lines `docket cards` printed with the keys you pressed. When the look of the page changed, read the screenshots.

## 3. Finish

- Say what you ran and what you saw, failures included. "The tests pass" is not a verification.
- When your change adds a main path, or fixes a bug that the walk could have shown, add a check to `walk.sh`. Every name in it is invented; never copy text from a real space.
- Delete the `docket-verify.*` folders you made.

A change to the text of a skill needs `mise run eval` as well, which runs a real `claude` and costs money: ask first.
