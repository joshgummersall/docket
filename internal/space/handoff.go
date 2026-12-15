package space

import (
	"fmt"
	"strings"
	"time"
)

// A space's agent sessions are named after the space's name, from
// config.toml (ADR 0012): the main thread is <name>-main and a handoff is
// <name>-<id>.

// MainSession names the space's main thread.
func MainSession(name string) string { return name + "-main" }

// HandoffSession names the session that works an item handed off.
func HandoffSession(name, id string) string { return name + "-" + id }

// ScoutSession names the space's Scout (ADR 0021).
func ScoutSession(name string) string { return name + "-scout" }

// MainPrompt is the first prompt docket start gives the main thread. A
// resumed main thread resumes Scout too.
func MainPrompt(name string, resume bool) string {
	scout := "docket start --scout"
	if resume {
		scout += " --resume"
	}
	return "You are " + MainSession(name) + ", the main thread of this docket space. " +
		"Read AGENTS.md and local.md. If " + ScoutFile + " lists sources, open Scout in a split by running `" + scout + "` there (AGENTS.md, Scout). " +
		"Then give me the agenda (the agenda skill, .claude/skills/agenda/SKILL.md), and wait."
}

// ScoutPrompt is the first prompt docket start --scout gives Scout.
func ScoutPrompt(name string) string {
	return "You are " + ScoutSession(name) + ", the Scout of this docket space. " +
		"Follow the scout skill (.claude/skills/scout/SKILL.md) and " + ScoutFile + ": message " + MainSession(name) + " only urgent findings, and queue the rest in " + ScoutDir + "/findings/. " +
		"Read only: never post, reply, react, mark read or change anything in a source, and in the space write only " + ScoutDir + "/."
}

// HandoffRulesHeading starts the rules docket handoff appends to a brief.
const HandoffRulesHeading = "## Handoff rules"

// HandoffRules is the text appended to every brief.
func HandoffRules(id, main string) string {
	return HandoffRulesHeading + `

- Change only this file: append a ` + "`## Report`" + ` section with what you did, where the work lives, what is open, the next steps you suggest, and the decisions the user must make. Change anything else in the space only when the user tells you to directly, and then list every such change in the report.
- Never commit, merge or push in the space, and never ask the main thread to file or commit anything: it decides what to file from your report.
- The report is the signal: the main thread finds it with ` + "`docket waiting`" + `. If you can message the main thread, ` + "`" + main + "`" + `, by name, also send it one line: ` + "`Report ready in [" + id + "]`" + `.
- Stay open. Answer follow-ups, by message or from the user, by appending to the report. When the main thread says the item is closed, stop without replying.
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
	session := HandoffSession(sp.Cfg.Name, it.ID)
	if it.WaitingOn != "" && it.WaitingOn != session {
		return "", fmt.Errorf("%s already waits on %s; clear waiting_on first to hand it off", it.Path, it.WaitingOn)
	}
	if it.WaitingOn == session && strings.Contains(doc.Body, HandoffRulesHeading) {
		return session, nil
	}
	doc.Set("waiting_on", session)
	if !strings.Contains(doc.Body, HandoffRulesHeading) {
		doc.Body = strings.TrimRight(doc.Body, "\n") + "\n\n" + HandoffRules(it.ID, MainSession(sp.Cfg.Name))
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
	tail := " Follow the handoff rules at its end; report to " + MainSession(sp.Cfg.Name) + "."
	p := sp.Abs(it)
	if !strings.ContainsAny(p, "'\"`$\\!\n\r") {
		if s := "Your brief is docket item [" + it.ID + "] at " + p + "." + tail; len(s) <= maxPrompt {
			return s
		}
	}
	return "Your brief is docket item [" + it.ID + "] in this space: the file whose frontmatter has id: " + it.ID + "." + tail
}
