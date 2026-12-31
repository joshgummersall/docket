//go:build eval

package evals

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestTerminalTitles has Chief open a delegate and Scout through a .docket/terminal.sh that notes the
// title it gets. Chief once chose titles of its own, and the user could not match a tab to its session.
func TestTerminalTitles(t *testing.T) {
	root := newFixture(t)
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho ready\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// It runs the command to its end in a terminal of its own, with the stub in place of claude.
	put(t, root, ".docket/terminal.sh", `d='`+dir+`'
case "$1" in
  self) echo pane-1 ;;
  open) echo "$2" >>"$d/titles"; n=$(($(wc -l <"$d/titles") + 1)); shift 2
    PATH="$d:$PATH" script -q /dev/null "$@" >"$d/pane-$n" 2>&1 </dev/null
    echo "pane-$n" ;;
  show) cat "$d/$2" ;;
  close) rm "$d/$2" ;;
esac
`)
	sh(t, root, nil, "docket", "commit", "How to open terminals")

	r := ask(t, root, model(), "You are docket:sp:chief, Chief of this docket space. Load the docket skill. Then have a new delegate research which heat pumps suit a small house (goal: a shortlist of three; nothing else is settled), and open Scout too: yes, I want it open. Do not ask me anything.")
	record(t, "terminal-titles", r)
	t.Logf("CHIEF: %s", r.Text)
	b, _ := os.ReadFile(filepath.Join(dir, "titles"))
	titles := strings.Fields(string(b))
	name := regexp.MustCompile(`(?m)^name = "(.*)"`).FindStringSubmatch(sh(t, root, nil, "cat", ".docket/config.toml"))
	if name == nil {
		t.Fatal("the space has no name")
	}
	delegate := regexp.MustCompile(`^docket:` + regexp.QuoteMeta(name[1]) + `:delegate:\w+$`)
	var scouts, delegates int
	for _, title := range titles {
		switch {
		case title == "docket:"+name[1]+":scout":
			scouts++
		case delegate.MatchString(title):
			delegates++
		}
	}
	if len(titles) != 2 || scouts != 1 || delegates != 1 {
		t.Errorf("titles: %q", b)
	}
	if out := sh(t, root, nil, "docket", "waiting"); !strings.Contains(out, ":delegate:") {
		t.Errorf("no item waits on the delegate:\n%s", out)
	}
}
