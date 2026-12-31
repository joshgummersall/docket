# The cards page closes itself

Josh never used "Copy the answers", the button the cards page showed after a send, and asked that the page go away once Chief has the answers (2026-12-31). Revises ADR 0045: the page no longer copies the lines.

## Decision

- **The page closes its tab after `/finish` succeeds**, never before. By then `docket cards` has printed every answer and `done`.
- **A failed send changes nothing.** The page stays with its answers and the error, and the user can send again.
- **"Sent. You can close this tab." is the fallback.** The page shows it before it calls `window.close()`, so a browser that refuses leaves it on screen.
- **The copy button and its clipboard code are gone.** An agent without Monitor runs `docket cards` as a background task and reads its output.

## Consequences

- Browsers limit `window.close()` on a tab that no script opened. Chrome and Safari allow it while the tab has one history entry, which is how `docket cards` opens it; links on a card open in new tabs, so they do not add one. An address typed into a used tab gets the fallback.
- An agent that can neither watch nor read a command's output cannot use the page.
