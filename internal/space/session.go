package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// SessionsDir holds, for each session docket opens, the Claude Code ID of its
// latest conversation (ADR 0034). It is machine state: git ignores it.
const SessionsDir = MarkerDir + "/sessions"

// SessionArgs returns the claude arguments that open session, or with resume
// return to its latest conversation. Names repeat, since each fresh Chief has
// the same one and /clear keeps it, so resume goes by ID. The ID comes from a
// hook that saves what Claude Code tells it whenever a conversation starts;
// /clear starts one with a new ID.
func SessionArgs(root, session string, resume bool) ([]string, error) {
	dir := filepath.Join(root, SessionsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// The folder ignores itself, so a space needs no upgrade first.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return nil, err
	}
	// A session name needs no quoting (ADR 0012). tee overwrites even under
	// noclobber, and what a SessionStart hook prints would go to the agent.
	settings, err := json.Marshal(map[string]any{"hooks": map[string]any{"SessionStart": []any{
		map[string]any{"hooks": []any{map[string]any{
			"type":    "command",
			"command": `tee "$CLAUDE_PROJECT_DIR/` + SessionsDir + "/" + session + `.json" >/dev/null`,
		}}},
	}}})
	if err != nil {
		return nil, err
	}
	args := []string{"--settings", string(settings)}
	if resume {
		id, err := lastConversation(filepath.Join(dir, session+".json"))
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
	return start.ID, nil
}
