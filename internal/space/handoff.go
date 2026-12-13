package space

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// A space's Claude sessions are named after its folder (ADR 0012): the main
// thread is <space>-main and a handoff is <space>-<id>.

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

// SessionPrefix is the space folder's name in lower case, with any run of
// other characters made one hyphen so the name is safe in a shell.
func SessionPrefix(root string) string {
	p := strings.Trim(nonName.ReplaceAllString(strings.ToLower(filepath.Base(root)), "-"), "-")
	if p == "" {
		return "docket"
	}
	return p
}

// MainSession names the space's main thread.
func MainSession(root string) string { return SessionPrefix(root) + "-main" }

// HandoffSession names the session that works an item handed off.
func HandoffSession(root, id string) string { return SessionPrefix(root) + "-" + id }

// MainPrompt is the first prompt docket start gives the main thread.
func MainPrompt(root string) string {
	return "You are " + MainSession(root) + ", the main thread of this docket space. " +
		"Read CLAUDE.md, empty inbox/, and run `docket waiting`: for each handoff whose file has a ## Report section, summarize the report for me."
}

// HandoffRulesHeading starts the rules docket handoff appends to a brief.
const HandoffRulesHeading = "## Handoff rules"

// HandoffRules is the text appended to every brief.
func HandoffRules(id, main string) string {
	return HandoffRulesHeading + `

- Change only this file: append a ` + "`## Report`" + ` section with what you did, where the work lives, what is open, and the decisions the user must make. Change anything else in the space only when the user tells you to directly, and then list every such change in the report.
- Never commit, merge or push in the space; the main thread commits.
- When the report is written, send the main thread, ` + "`" + main + "`" + `, one line by name: ` + "`Report ready in [" + id + "]`" + `.
- Stay open. Answer follow-ups from the main thread by appending to the report. Stop when the main thread says the item is closed.
`
}

// Handoff makes an open action with a brief in its body into a Waiting for
// on a named session: it sets waiting_on to the session name and appends the
// handoff rules. An item already handed off to that session is left as it
// is, so a rerun only prints the prompt again. It assigns IDs if the item
// has none. It does not commit.
func (sp *Space) Handoff(it *Item, today time.Time) (string, error) {
	switch {
	case it.Kind != KindAction:
		return "", fmt.Errorf("%s is a %s: only an action can be handed off", it.Path, it.Kind)
	case it.Archived:
		return "", fmt.Errorf("%s is in %s/: only an open action can be handed off", it.Path, ArchiveDir)
	case it.InInbox:
		return "", fmt.Errorf("%s is in %s/: file it first", it.Path, InboxDir)
	case it.State != StateActive:
		return "", fmt.Errorf("%s is %s: only an active action can be handed off", it.Path, it.State)
	}
	doc, err := sp.ReadDoc(it)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(doc.Body) == "" {
		return "", fmt.Errorf("%s has no brief: write the goal, context, what is settled and what done looks like in its body first", it.Path)
	}
	if it.ID == "" {
		if _, err := sp.fill(today); err != nil {
			return "", err
		}
		if doc, err = sp.ReadDoc(it); err != nil {
			return "", err
		}
	}
	session := HandoffSession(sp.Root, it.ID)
	if it.WaitingOn != "" && it.WaitingOn != session {
		return "", fmt.Errorf("%s already waits on %s; clear waiting_on first to hand it off", it.Path, it.WaitingOn)
	}
	if it.WaitingOn == session && strings.Contains(doc.Body, HandoffRulesHeading) {
		return session, nil
	}
	doc.Set("waiting_on", session)
	if !strings.Contains(doc.Body, HandoffRulesHeading) {
		doc.Body = strings.TrimRight(doc.Body, "\n") + "\n\n" + HandoffRules(it.ID, MainSession(sp.Root))
	}
	it.WaitingOn = session
	return session, sp.WriteDoc(it.Path, doc)
}

// maxPrompt keeps the handoff prompt well under cmux's command size limit.
const maxPrompt = 512

// HandoffPrompt is the one line a handoff session starts with. It names the
// brief's absolute path when that path is safe inside shell quotes and
// short; otherwise it names the item by ID alone.
func (sp *Space) HandoffPrompt(it *Item) string {
	tail := " Follow the handoff rules at its end; report to " + MainSession(sp.Root) + "."
	p := sp.Abs(it)
	if !strings.ContainsAny(p, "'\"`$\\!\n\r") {
		if s := "Your brief is docket item [" + it.ID + "] at " + p + "." + tail; len(s) <= maxPrompt {
			return s
		}
	}
	return "Your brief is docket item [" + it.ID + "] in this space: the file whose frontmatter has id: " + it.ID + "." + tail
}
