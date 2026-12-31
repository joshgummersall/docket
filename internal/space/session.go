package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SessionsDir holds, for each session docket opens, the Claude Code ID of its
// latest conversation (ADR 0034). Chief notes there too, in <session>.terminal,
// where the session opened (ADR 0056). It is machine state: git ignores it.
const SessionsDir = MarkerDir + "/sessions"

// clearSeed introduces the first prompt a cleared session is given again.
const clearSeed = "The user cleared this session to start fresh, and their next message may be only a nudge to begin. Start as you would have on this first prompt:\n\n"

// conversationID matches Claude Code's IDs, which are UUIDs, and never a flag.
var conversationID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

// validSession matches a session's name: words as in validName, separated by
// colons.
var validSession = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(:[A-Za-z0-9][A-Za-z0-9._-]*)*$`)

// sessionStem names a session's files in SessionsDir: <name>-chief for
// docket:<name>:chief. It is the session's name before ADR 0062, so files
// from before it still count, and it has no colon, which some disks refuse.
// terminal.sh does the same.
func sessionStem(session string) (string, error) {
	if !validSession.MatchString(session) {
		return "", fmt.Errorf("session name %q: use letters, digits, '.', '_' and '-', in parts separated by ':'", session)
	}
	return strings.ReplaceAll(strings.TrimPrefix(session, "docket:"), ":", "-"), nil
}

// SessionArgs returns the claude arguments that open session, or with resume
// return to its latest conversation. Names repeat, since each fresh Chief has
// the same one and /clear keeps it, so resume goes by ID. The ID comes from a
// hook that saves what Claude Code tells it whenever a conversation starts;
// /clear starts one with a new ID. After /clear a second hook prints seed, the
// session's first prompt, so the cleared session still knows what it is
// (ADR 0050); the user's next message, whatever it is, starts it. allow holds
// Claude Code permission rules, for a session that works outside the space.
func SessionArgs(root, session, seed string, resume bool, allow ...string) ([]string, error) {
	// The name goes into the hook's shell command and a file path. A delegate's
	// holds an ID from a file that may not have passed docket commit.
	stem, err := sessionStem(session)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, SessionsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// The folder ignores itself, so a space needs no upgrade first.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return nil, err
	}
	// tee overwrites even under
	// noclobber, and what a SessionStart hook prints would go to the agent.
	// The seed goes in a file so the hook's command needs no quoting.
	seedFile := SessionsDir + "/" + stem + ".seed"
	if err := os.WriteFile(filepath.Join(root, seedFile), []byte(clearSeed+seed+"\n"), 0o644); err != nil {
		return nil, err
	}
	// Full paths, since a delegate may start in another repo (ADR 0067).
	set := map[string]any{"hooks": map[string]any{"SessionStart": []any{
		map[string]any{"hooks": []any{map[string]any{
			"type":    "command",
			"command": "tee " + shellQuote(filepath.Join(dir, stem+".json")) + " >/dev/null",
		}}},
		map[string]any{"matcher": "clear", "hooks": []any{map[string]any{
			"type":    "command",
			"command": "cat " + shellQuote(filepath.Join(root, seedFile)),
		}}},
	}}}
	if len(allow) > 0 {
		set["permissions"] = map[string]any{"allow": allow}
	}
	settings, err := json.Marshal(set)
	if err != nil {
		return nil, err
	}
	args := []string{"--settings", string(settings)}
	if resume {
		id, err := lastConversation(filepath.Join(dir, stem+".json"))
		if err != nil {
			return nil, err
		}
		if id == "" {
			// Opened before docket kept IDs: claude finds it by name, and
			// shows a list when several share it.
			return append(args, "--resume", session), nil
		}
		args = append(args, "--resume", id)
	}
	return append(args, "--name", session), nil
}

// shellQuote makes s one word of a shell command.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// lastConversation reads the ID the hook saved, or "" when there is none.
func lastConversation(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var start struct {
		ID string `json:"session_id"`
	}
	if err := json.Unmarshal(b, &start); err != nil {
		return "", fmt.Errorf("%s: %v; delete it to pick the session by name", path, err)
	}
	if !conversationID.MatchString(start.ID) {
		return "", fmt.Errorf("%s: session_id %q is not a conversation ID; delete the file to pick the session by name", path, start.ID)
	}
	return start.ID, nil
}

// modelFile holds the model a session last opened with, so --resume
// keeps it (ADR 0042). It sits beside the session's ID, in machine state.
func modelFile(root, session string) (string, error) {
	stem, err := sessionStem(session)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, SessionsDir, stem+".model"), nil
}

// SaveSessionModel records the model session opens with; "" for none.
func SaveSessionModel(root, session, model string) error {
	p, err := modelFile(root, session)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(model+"\n"), 0o644)
}

// SessionModel returns the model session last opened with, and false when
// docket has no record of it.
func SessionModel(root, session string) (string, bool, error) {
	p, err := modelFile(root, session)
	if err != nil {
		return "", false, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	m := strings.TrimSpace(string(b))
	if !ValidModel(m) {
		return "", false, fmt.Errorf("%s: %q is not a model name; delete the file to use the setting in .docket/config.toml", p, m)
	}
	return m, true, nil
}

// dirFile holds the folder a delegate opened in when that is not the space
// (ADR 0067). Claude Code keeps conversations by folder, so --resume must
// start there.
func dirFile(root, session string) (string, error) {
	stem, err := sessionStem(session)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, SessionsDir, stem+".dir"), nil
}

// SaveSessionDir records the folder outside the space that session opens in.
func SaveSessionDir(root, session, dir string) error {
	p, err := dirFile(root, session)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(dir+"\n"), 0o644)
}

// SessionDir returns the folder outside the space that session last opened
// in, or "" when it opened in the space.
func SessionDir(root, session string) (string, error) {
	p, err := dirFile(root, session)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSuffix(string(b), "\n"), err
}
