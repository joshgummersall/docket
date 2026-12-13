package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type testApp struct {
	*App
	out  *bytes.Buffer
	data string
	cfg  string
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	root := t.TempDir()
	out := &bytes.Buffer{}
	a := NewApp(strings.NewReader(""), out, &bytes.Buffer{})
	ta := &testApp{App: a, out: out, data: filepath.Join(root, "data"), cfg: filepath.Join(root, "cfg")}
	a.getenv = func(k string) string {
		switch k {
		case dataDirEnvVar:
			return ta.data
		case "XDG_CONFIG_HOME":
			return ta.cfg
		}
		return ""
	}
	a.home = func() (string, error) { return root, nil }
	a.now = func() time.Time { return time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC) }
	a.getwd = func() (string, error) { return "/src/proj/sub", nil }
	a.git = func(dir string, args ...string) (string, error) {
		switch args[0] {
		case "rev-parse":
			return "/src/proj", nil
		case "branch":
			return "feature", nil
		}
		return "", errors.New("unexpected git call")
	}
	return ta
}

func (ta *testApp) run(t *testing.T, args ...string) string {
	t.Helper()
	ta.out.Reset()
	if err := ta.App.run(args); err != nil {
		t.Fatalf("docket %s: %v", strings.Join(args, " "), err)
	}
	return ta.out.String()
}

func TestInitIsIdempotent(t *testing.T) {
	ta := newTestApp(t)
	if out := ta.run(t, "init"); !strings.Contains(out, "(created)") {
		t.Errorf("first init: %q", out)
	}
	cfg := filepath.Join(ta.cfg, "docket", "config.toml")
	os.WriteFile(cfg, []byte("drop_dir = \"/mine\"\n"), 0o600)
	if out := ta.run(t, "init"); !strings.Contains(out, "unchanged") {
		t.Errorf("second init: %q", out)
	}
	b, _ := os.ReadFile(cfg)
	if string(b) != "drop_dir = \"/mine\"\n" {
		t.Errorf("config overwritten: %q", b)
	}
	if _, err := os.Stat(filepath.Join(ta.data, "docket.db")); err != nil {
		t.Errorf("db not created: %v", err)
	}
}

var capturedLine = regexp.MustCompile(`^Captured \[([0-9a-z]{4})\] (.+)\n$`)

func TestCaptureThenInbox(t *testing.T) {
	ta := newTestApp(t)
	out := ta.run(t, "capture", "Call plumber", "--tag", "@calls")
	m := capturedLine.FindStringSubmatch(out)
	if m == nil || m[2] != "Call plumber" {
		t.Fatalf("capture output %q", out)
	}

	ta.stdin = strings.NewReader("Read article\n\nabout kitchens\n")
	ta.run(t, "capture", "-", "--url", "https://example.com/a")

	inbox := ta.run(t, "inbox")
	want := "- [" + m[1] + "] Call plumber · #@calls\n"
	if !strings.Contains(inbox, want) || !strings.Contains(inbox, "] Read article\n") {
		t.Errorf("inbox = %q", inbox)
	}

	s, _ := ta.openStore()
	it, err := s.Get(m[1])
	if err != nil {
		t.Fatal(err)
	}
	ta.store = s
	evs, _ := s.Events(it.ID)
	p := string(evs[0].Payload)
	for _, w := range []string{`"cwd":"/src/proj/sub"`, `"repo":"/src/proj"`, `"branch":"feature"`, `"via":"cli"`} {
		if !strings.Contains(p, w) {
			t.Errorf("payload %s missing %s", p, w)
		}
	}
}

func TestCaptureWithoutGitStillWorks(t *testing.T) {
	ta := newTestApp(t)
	ta.git = func(string, ...string) (string, error) { return "", errors.New("not a repo") }
	if out := ta.run(t, "capture", "x"); !capturedLine.MatchString(out) {
		t.Errorf("output %q", out)
	}
}

func TestInboxEmpty(t *testing.T) {
	ta := newTestApp(t)
	if out := ta.run(t, "inbox"); !strings.Contains(out, "Inbox zero.") {
		t.Errorf("inbox = %q", out)
	}
}

// cfg2reset forgets the loaded config so the next command rereads it.
func (ta *testApp) cfg2reset() { ta.App.cfg = nil }
