package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A session's role comes from its first prompt, and after /clear from the prompt docket's hook
// gives it again.
func TestScanNamesTheRole(t *testing.T) {
	clear := `{"type":"user","message":{"content":"<command-name>/clear</command-name>"}}` + "\n"
	hook := func(prompt string) string {
		return `{"type":"attachment","attachment":{"type":"hook_success","hookName":"SessionStart:clear","content":"The user cleared this session to start fresh, and their next message may be only a nudge to begin. Start as you would have on this first prompt:\\n\\n` + prompt + `"}}` + "\n"
	}
	turn := `{"type":"assistant","message":{"usage":{"input_tokens":1,"output_tokens":2}}}` + "\n"
	for name, c := range map[string]struct{ log, want string }{
		"chief":            {`{"type":"user","message":{"content":"You are home-chief, Chief of this space."}}` + "\n", "chief"},
		"cleared chief":    {clear + hook("You are home-chief, Chief of this space."), "chief"},
		"new names":        {`{"type":"user","message":{"content":"You are home:docket:chief, Chief of this space."}}` + "\n", "chief"},
		"hook comes first": {hook("You are home:docket:scout, the Scout.") + clear, "scout"},
		"cleared delegate": {clear + hook("Your brief is docket item [k3f9]"), "delegate"},
		"no docket prompt": {clear, "other"},
	} {
		p := filepath.Join(t.TempDir(), "s.jsonl")
		if err := os.WriteFile(p, []byte(c.log+turn), 0o644); err != nil {
			t.Fatal(err)
		}
		if role, tot := scan(p, ""); role != c.want || tot.Turns != 1 {
			t.Errorf("%s: role %q, %d turns; want %q, 1", name, role, tot.Turns, c.want)
		}
	}
}
