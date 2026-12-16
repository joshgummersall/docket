package space

import (
	"fmt"
	"strings"
	"time"
)

// A space's agent sessions are named after the space's name, from
// config.toml (ADR 0023): Chief is <name>-chief, Scout is <name>-scout and
// a delegate is <name>-delegate-<id>.

// ChiefSession names the space's Chief.
func ChiefSession(name string) string { return name + "-chief" }

// DelegateSession names the session that works a delegated item.
func DelegateSession(name, id string) string { return name + "-delegate-" + id }

// oldDelegateSession is a delegate's name before ADR 0023; an item that
// waits on it counts as delegated already.
func oldDelegateSession(name, id string) string { return name + "-" + id }

// oldDelegateRulesHeading started the rules before ADR 0023.
const oldDelegateRulesHeading = "## Handoff rules"

// ScoutSession names the space's Scout (ADR 0021).
func ScoutSession(name string) string { return name + "-scout" }

// ChiefPrompt is the first prompt docket start gives Chief. A
// resumed Chief resumes Scout too, if it stopped.
func ChiefPrompt(name string, resume bool) string {
	scout := "docket start --scout"
	if resume {
		scout += " --resume"
	}
	return "You are " + ChiefSession(name) + ", Chief of this docket space. " +
		"In one step, read AGENTS.md (unless it is loaded), " + SpaceFile + " and the agenda skill (.claude/skills/agenda/SKILL.md), and run `sh .claude/skills/agenda/gather.sh`. Then give me the agenda. " +
		"Only after you have shown it, if the script's output does not say that Scout has no sources, and Scout is not running, open it in a split by running `" + scout + "` there (AGENTS.md, Scout). Then wait."
}

// ScoutPrompt is the first prompt docket start --scout gives Scout.
func ScoutPrompt(name string) string {
	return "You are " + ScoutSession(name) + ", the Scout of this docket space. " +
		"Follow the scout skill (.claude/skills/scout/SKILL.md) and " + ScoutFile + ": message " + ChiefSession(name) + " only urgent findings, and queue the rest in " + ScoutDir + "/findings/. " +
		"Read only: never post, reply, react, mark read or change anything in a source, and in the space write only " + ScoutDir + "/."
}

// DelegateRulesHeading starts the rules docket delegate appends to a brief.
const DelegateRulesHeading = "## Delegate rules"

// DelegateRules is the text appended to every brief.
func DelegateRules(id, chief string) string {
	return DelegateRulesHeading + `

- Change only this file: append a ` + "`## Report`" + ` section with what you did, where the work lives, what is open, the next steps you suggest, and the decisions the user must make. Change anything else in the space only when the user tells you to directly, and then list every such change in the report.
- Never commit, merge or push in the space, and never ask Chief to file or commit anything: it decides what to file from your report.
- When the report is written, do not message Chief: tell the user here that it is ready, and wait. The report is the signal; Chief, ` + "`" + chief + "`" + `, finds it with ` + "`docket waiting`" + ` at a break in the user's work.
- When the user tells you they are done ("let chief know we're done"), bring the report up to date and add the line ` + "`Accepted by the user: <date>`" + ` to it. Then message Chief one line: ` + "`The user accepts the outcome of [" + id + "]`" + `. If you cannot message Chief, ask the user to tell it. Never write that line or send that message unless the user said so.
- Message Chief before that only when you are blocked or something cannot wait for a break, in one line. If you cannot, tell the user here.
- Stay open. Answer follow-ups, by message or from the user, by appending to the report. When Chief says the item is closed, stop without replying.
`
}

// Delegate makes an open action with a brief in its body into a Waiting for
// on a named session: it sets waiting_on to the session name and appends the
// delegate rules. An item already delegated to that session is left as it
// is, so a rerun only prints the prompt again. It assigns IDs if the item
// has none. It does not commit.
func (sp *Space) Delegate(it *Item, today time.Time) (string, error) {
	switch {
	case it.Kind != KindAction:
		return "", fmt.Errorf("%s is a %s: only an action can be delegated", it.Path, it.Kind)
	case it.Archived:
		return "", fmt.Errorf("%s is in %s/: only an open action can be delegated", it.Path, ArchiveDir)
	case it.InInbox:
		return "", fmt.Errorf("%s is in %s/: file it first", it.Path, InboxDir)
	case it.State != StateActive:
		return "", fmt.Errorf("%s is %s: only an active action can be delegated", it.Path, it.State)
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
	session := DelegateSession(sp.Cfg.Name, it.ID)
	hasRules := strings.Contains(doc.Body, DelegateRulesHeading) || strings.Contains(doc.Body, oldDelegateRulesHeading)
	if old := oldDelegateSession(sp.Cfg.Name, it.ID); it.WaitingOn == old && hasRules {
		return old, nil // delegated before ADR 0023: its session keeps its name
	}
	if it.WaitingOn != "" && it.WaitingOn != session {
		return "", fmt.Errorf("%s already waits on %s; clear waiting_on first to delegate it", it.Path, it.WaitingOn)
	}
	if it.WaitingOn == session && hasRules {
		return session, nil
	}
	doc.Set("waiting_on", session)
	if !hasRules {
		doc.Body = strings.TrimRight(doc.Body, "\n") + "\n\n" + DelegateRules(it.ID, ChiefSession(sp.Cfg.Name))
	}
	it.WaitingOn = session
	return session, sp.WriteDoc(it.Path, doc)
}

// maxPrompt keeps the delegate prompt well under cmux's command size limit.
const maxPrompt = 512

// DelegatePrompt is the one line a delegate starts with. It names the
// brief's absolute path when that path is safe inside shell quotes and
// short; otherwise it names the item by ID alone.
func (sp *Space) DelegatePrompt(it *Item) string {
	tail := " Follow the delegate rules at its end; Chief is " + ChiefSession(sp.Cfg.Name) + "."
	p := sp.Abs(it)
	if !strings.ContainsAny(p, "'\"`$\\!\n\r") {
		if s := "Your brief is docket item [" + it.ID + "] at " + p + "." + tail; len(s) <= maxPrompt {
			return s
		}
	}
	return "Your brief is docket item [" + it.ID + "] in this space: the file whose frontmatter has id: " + it.ID + "." + tail
}
