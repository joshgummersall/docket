# `/clear` gives a session its first prompt again

Josh found it annoying to close Chief and run `docket chief` after the context nudge (2026-12-19). Chief cannot run `/clear`, but a cleared session can be told who it is.

## Decision

- **A second SessionStart hook, matched on `clear`, prints the session's first prompt.** docket writes the prompt to `.docket/sessions/<session>.seed` at launch (machine state, ignored by git, like the session ID) and the hook `cat`s it. Claude Code adds a SessionStart hook's output to the new conversation's context. It holds for Chief, Scout and delegates, each with its own prompt.
- **The nudge offers `/clear`.** Chief now says everything is filed and the user can type `/clear` and send any message ("go") for a fresh start, or close the session and run `docket chief`.
- **The hook's text is framed**: the user cleared the session, their next message may be only a nudge, start as on the first prompt.

## Consequences

- The user still sends one message after `/clear`. A hook's output is context, not a turn. This is believed, not tested against a live Claude Code.
- A session opened before upgrading has no clear hook (hooks are passed at launch), so `/clear` there leaves a blank session in the space; `docket chief` still works.
- The seed holds the prompt as launched, so a prompt change takes effect at the next `docket chief`.
