package space

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Actors who make changes (ADR 0016).
const (
	ActorUser  = "user"
	ActorAgent = "agent"
)

// ParseActor checks an --actor value. "claude", the agent's name before
// ADR 0016, is still accepted and recorded as "agent".
func ParseActor(s string) (string, error) {
	switch s {
	case ActorUser, ActorAgent:
		return s, nil
	case "claude":
		return ActorAgent, nil
	}
	return "", fmt.Errorf("actor %q: want user or agent", s)
}

// Git runs git in the space root and returns trimmed stdout.
func Git(root string, stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// Commit is one docket commit.
type Commit struct {
	Reason string
	Actor  string
	Force  bool // commit text that looks like a secret
	Today  time.Time
}

// CommitResult says what a commit did.
type CommitResult struct {
	Hash  string   // empty when there was nothing to commit
	Fixes []string // IDs and dates docket filled in
}

// Commit validates the space, refuses added text that looks like a secret,
// fills missing IDs and waiting_since dates, and commits everything with
// the reason and actor in the message.
func (sp *Space) Commit(c Commit) (CommitResult, error) {
	var res CommitResult
	if strings.TrimSpace(c.Reason) == "" {
		return res, fmt.Errorf("give a reason: it is the commit message, and the history is only as useful as its reasons")
	}
	if c.Actor != ActorUser && c.Actor != ActorAgent {
		return res, fmt.Errorf("actor %q: want user or agent", c.Actor)
	}
	if errs := sp.Validate(); len(errs) > 0 {
		return res, fmt.Errorf("nothing committed; fix these first:\n  %s", strings.Join(errs, "\n  "))
	}
	if !c.Force {
		if err := sp.CheckSecrets(c.Reason); err != nil {
			return res, err
		}
	}
	fixes, err := sp.fill(c.Today)
	if err != nil {
		return res, err
	}
	res.Fixes = fixes
	if _, err := Git(sp.Root, "", "add", "-A"); err != nil {
		return res, err
	}
	staged, err := Git(sp.Root, "", "diff", "--cached", "--name-only")
	if err != nil {
		return res, err
	}
	if staged == "" {
		return res, nil
	}
	msg := strings.TrimSpace(c.Reason) + "\n\nActor: " + c.Actor + "\n"
	if _, err := Git(sp.Root, msg, "commit", "-q", "-F", "-"); err != nil {
		return res, err
	}
	res.Hash, err = Git(sp.Root, "", "rev-parse", "--short", "HEAD")
	return res, err
}

// fill assigns IDs to tracked files without one and keeps waiting_since in
// step with waiting_on.
func (sp *Space) fill(today time.Time) ([]string, error) {
	taken := map[string]bool{}
	for _, it := range sp.Items {
		taken[it.ID] = true
	}
	var fixes []string
	for _, it := range sp.Items {
		_, hasSince := it.fields["waiting_since"]
		needSince := it.WaitingOn != "" && it.WaitingSince == ""
		dropSince := it.WaitingOn == "" && hasSince
		if it.ID != "" && !needSince && !dropSince {
			continue
		}
		doc, err := sp.ReadDoc(it)
		if err != nil {
			return fixes, err
		}
		if it.ID == "" {
			it.ID = newID(taken)
			taken[it.ID] = true
			sp.ByID[it.ID] = it
			doc.InsertAfter("kind", "id", it.ID)
			fixes = append(fixes, fmt.Sprintf("[%s] %s", it.ID, it.Path))
		}
		if needSince {
			it.WaitingSince = today.Format(DateLayout)
			doc.Set("waiting_since", it.WaitingSince)
		}
		if dropSince {
			doc.Delete("waiting_since")
		}
		if err := sp.WriteDoc(it.Path, doc); err != nil {
			return fixes, err
		}
	}
	return fixes, nil
}

// secretPatterns match text that looks like a credential or an identifier.
// git keeps every version, so a secret committed once stays in history.
var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"private key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"AWS access key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}\b`)},
	{"Slack token", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	{"API key", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"Social Security number", regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)},
	{"password", regexp.MustCompile(`(?i)\b(password|passwd|passcode|pin)\s*[:=]\s*\S+`)},
}

// CheckSecrets refuses when the reason, or text added since the last commit,
// looks like a secret. It changes no file. A state command runs it before it
// changes anything, and Commit before it fills in IDs.
func (sp *Space) CheckSecrets(reason string) error {
	if name := secretIn(reason); name != "" {
		return fmt.Errorf("nothing changed: the reason looks like it contains a %s. git keeps every reason forever; "+
			"word it without the secret", name)
	}
	return checkAdded(sp.Root, "add", "-A")
}

// checkAdded stages with the git arguments add, looks at the added lines and
// unstages again.
func checkAdded(root string, add ...string) error {
	if _, err := Git(root, "", add...); err != nil {
		return err
	}
	diff, err := Git(root, "", "diff", "--cached", "-U0", "--no-color", "--text")
	if _, rerr := Git(root, "", "reset", "-q"); err == nil {
		err = rerr
	}
	if err != nil {
		return err
	}
	return checkSecrets(diff)
}

// secretIn names the kind of secret that text looks like it holds, or "".
func secretIn(text string) string {
	for _, p := range secretPatterns {
		if p.re.MatchString(text) {
			return p.name
		}
	}
	return ""
}

// checkSecrets looks at the added lines of a diff.
func checkSecrets(diff string) error {
	file := ""
	for _, l := range strings.Split(diff, "\n") {
		if strings.HasPrefix(l, "+++ ") {
			// git ends a name that has a space with a tab.
			file = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/"), "\t")
			continue
		}
		if !strings.HasPrefix(l, "+") {
			continue
		}
		if name := secretIn(l); name != "" {
			return fmt.Errorf("nothing committed: %s looks like it contains a %s. git keeps every version forever; "+
				"write where the secret lives instead (\"in 1Password: Home Wi-Fi\"). If it is not a secret, docket commit --force takes it, as does docket init --force", file, name)
		}
	}
	return nil
}

// PendingOutside lists the uncommitted paths that are not the items' own:
// a leaf's file, or anything in a project's or area's folder. State
// commands refuse to run while there are any, so a change never reaches
// history under another change's reason.
func (sp *Space) PendingOutside(items []*Item) ([]string, error) {
	changed, err := Git(sp.Root, "", "diff", "HEAD", "--name-only", "--no-renames", "-z")
	if err != nil {
		return nil, err
	}
	untracked, err := Git(sp.Root, "", "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	own := func(p string) bool {
		for _, it := range items {
			if it.Kind == KindProject || it.Kind == KindArea {
				if strings.HasPrefix(p, it.Dir()+"/") {
					return true
				}
			} else if p == it.Path {
				return true
			}
		}
		return false
	}
	var out []string
	for _, p := range strings.Split(changed+"\x00"+untracked, "\x00") {
		if p != "" && !own(p) {
			out = append(out, p)
		}
	}
	return out, nil
}
