package cli

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joshgummersall/docket/internal/space"
	"github.com/spf13/cobra"
)

// triagePage is the page docket triage serves: one file, no dependencies.
// The text /*BOOT*/{}/*END*/ marks where the cards go.
//
//go:embed triage_page.html
var triagePage string

const triageBoot = "/*BOOT*/{}/*END*/"

// triageMoves are the answers a card takes; a suggestion is never discuss.
var triageMoves = map[string]bool{"keep": true, "done": true, "later": true, "someday": true, "cancel": true, "discuss": true}

// triageCard is one decision on the page.
type triageCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Project   string `json:"project"`
	Age       string `json:"age"`
	Deferrals int    `json:"deferrals"`
	Waiting   string `json:"waiting"`
	Rec       struct {
		Move   string `json:"move"`
		Reason string `json:"reason"`
	} `json:"rec"`
	Context string `json:"context"`
	Links   []struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	} `json:"links"`
}

// triageFile is what Chief writes for docket triage to serve.
type triageFile struct {
	Scope string       `json:"scope"`
	Cards []triageCard `json:"cards"`
}

func (a *App) newTriageCommand() *cobra.Command {
	var noOpen bool
	var idle time.Duration
	c := &cobra.Command{
		Use:   "triage <cards.json>",
		Short: "Serve a page of decision cards on this machine and print each answer as a line",
		Long: `triage serves the cards in a JSON file as a page for the user to click through
with the keyboard, opens it in the browser, and prints one line per answer on
stdout as it comes, so a Chief that watches the output can act while the user
works. It changes nothing in the space: Chief applies the answers (see the
triage skill).

The file is {"scope": "...", "cards": [{"id", "title", "project", "age",
"deferrals", "waiting", "rec": {"move", "reason"}, "context", "links":
[{"label", "url"}]}]}. Each id must name an item in the space; rec.move is
keep, later, someday or cancel.

Output, one line each:
  triage: <n> cards at <url>
  <id> <move> [<date>] [(suggested <move>)] | <title> [| note: <text>]
  <id> undo
  done <n>
  stopped <n> of <m> answered     (idle or interrupted)
A later answer carries its date: the triage_later_days setting from today.
The page listens on 127.0.0.1 only, with a token in its address.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sp, cwd, err := a.load()
			if err != nil {
				return err
			}
			path := args[0]
			if !filepath.IsAbs(path) {
				path = filepath.Join(cwd, path)
			}
			f, err := readTriageFile(path)
			if err != nil {
				return err
			}
			for _, c := range f.Cards {
				if _, err := sp.Lookup(c.ID, cwd); err != nil {
					return fmt.Errorf("card %q: %w", c.ID, err)
				}
			}
			later, err := space.ParseDate(fmt.Sprintf("+%dd", sp.Cfg.TriageLaterDays), a.now().Local())
			if err != nil {
				return err
			}
			t := newTriage(a.stdout, f, a.now().Local().Format(space.DateLayout), later, sp.Cfg.TriageLaterDays)
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return t.serve(ctx, idle, func(u string) {
				if !noOpen {
					if err := openURL(u); err != nil {
						fmt.Fprintf(os.Stderr, "could not open the browser: %v\n", err)
					}
				}
			})
		},
	}
	c.Flags().BoolVar(&noOpen, "no-open", false, "print the address; do not open the browser")
	c.Flags().DurationVar(&idle, "idle", 2*time.Hour, "stop after this long with no request")
	return c
}

func readTriageFile(path string) (triageFile, error) {
	var f triageFile
	b, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return f, fmt.Errorf("%s: %w", path, err)
	}
	if len(f.Cards) == 0 {
		return f, fmt.Errorf("%s: no cards", path)
	}
	seen := map[string]bool{}
	for i := range f.Cards {
		c := &f.Cards[i]
		if c.ID == "" || strings.TrimSpace(c.Title) == "" {
			return f, fmt.Errorf("%s: card %d needs an id and a title", path, i+1)
		}
		if seen[c.ID] {
			return f, fmt.Errorf("%s: id %q appears twice", path, c.ID)
		}
		seen[c.ID] = true
		if m := c.Rec.Move; m != "" && (m == "discuss" || !triageMoves[m]) {
			return f, fmt.Errorf("%s: card %q: rec.move %q is not keep, later, someday or cancel", path, c.ID, m)
		}
		for _, l := range c.Links {
			if u, err := url.Parse(l.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
				return f, fmt.Errorf("%s: card %q: link %q is not an http or https address", path, c.ID, l.URL)
			}
		}
	}
	return f, nil
}

func openURL(u string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	return exec.Command(name, u).Start()
}

// triage is one run: the cards, the answers so far and the server.
type triage struct {
	out       io.Writer
	file      triageFile
	date      string // today
	later     string // the date a later answer defers to
	laterDays int
	token     string

	mu      sync.Mutex
	host    string
	answers map[string]string // card id -> its answer line
	active  time.Time
	done    chan struct{}
	once    sync.Once
}

func newTriage(out io.Writer, f triageFile, date, later string, laterDays int) *triage {
	b := make([]byte, 16)
	rand.Read(b)
	return &triage{out: out, file: f, date: date, later: later, laterDays: laterDays, token: hex.EncodeToString(b),
		answers: map[string]string{}, done: make(chan struct{})}
}

func (t *triage) card(id string) *triageCard {
	for i := range t.file.Cards {
		if t.file.Cards[i].ID == id {
			return &t.file.Cards[i]
		}
	}
	return nil
}

// oneLine keeps a value on one stdout line.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// line is the answer for a card, as printed and as the page copies it.
func (t *triage) line(c *triageCard, move, note string) string {
	s := c.ID + " " + move
	if move == "later" {
		s += " " + t.later
	}
	if sug := c.Rec.Move; sug != "" && sug != move {
		s += " (suggested " + sug + ")"
	}
	s += " | " + oneLine(c.Title)
	if note = oneLine(note); note != "" {
		s += " | note: " + note
	}
	return s
}

func (t *triage) say(format string, args ...any) { fmt.Fprintf(t.out, format+"\n", args...) }

func (t *triage) serve(ctx context.Context, idle time.Duration, started func(url string)) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	t.host = ln.Addr().String()
	t.active = time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", t.page)
	mux.HandleFunc("POST /answer", t.post(t.answer))
	mux.HandleFunc("POST /undo", t.post(t.undo))
	mux.HandleFunc("POST /finish", t.post(t.finish))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)

	u := "http://" + t.host + "/?t=" + t.token
	t.say("triage: %d cards at %s", len(t.file.Cards), u)
	started(u)

	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-t.done:
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return srv.Shutdown(sctx)
		case <-ctx.Done():
			t.stopped()
			srv.Close()
			return nil
		case <-tick.C:
			t.mu.Lock()
			quiet := time.Since(t.active)
			t.mu.Unlock()
			if quiet > idle {
				t.stopped()
				srv.Close()
				return nil
			}
		}
	}
}

func (t *triage) stopped() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.say("stopped %d of %d answered", len(t.answers), len(t.file.Cards))
}

// check refuses a request that is not from the page this run opened: the
// address, the token and, for a post, a JSON body that a form cannot send.
func (t *triage) check(w http.ResponseWriter, r *http.Request) bool {
	if r.Host != t.host || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(t.token)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	t.mu.Lock()
	t.active = time.Now()
	t.mu.Unlock()
	return true
}

func (t *triage) page(w http.ResponseWriter, r *http.Request) {
	if !t.check(w, r) {
		return
	}
	t.mu.Lock()
	boot, err := json.Marshal(map[string]any{
		"scope": t.file.Scope, "date": t.date, "token": t.token, "laterDays": t.laterDays,
		"cards": t.file.Cards, "answers": t.answers,
	})
	t.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	io.WriteString(w, strings.Replace(triagePage, triageBoot, "/*BOOT*/"+string(boot)+"/*END*/", 1))
}

func (t *triage) post(h func(body []byte) (any, int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !t.check(w, r) {
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil {
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		res, code, err := h(body)
		if err != nil {
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	}
}

func (t *triage) answer(body []byte) (any, int, error) {
	var in struct{ ID, Move, Note string }
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, http.StatusBadRequest, err
	}
	c := t.card(in.ID)
	if c == nil || !triageMoves[in.Move] {
		return nil, http.StatusBadRequest, errors.New("unknown card or move")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	line := t.line(c, in.Move, in.Note)
	t.answers[c.ID] = line
	t.say("%s", line)
	return map[string]string{"line": line}, 0, nil
}

func (t *triage) undo(body []byte) (any, int, error) {
	var in struct{ ID string }
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, http.StatusBadRequest, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.answers[in.ID]; !ok {
		return nil, http.StatusConflict, errors.New("not answered")
	}
	delete(t.answers, in.ID)
	t.say("%s undo", in.ID)
	return map[string]bool{"ok": true}, 0, nil
}

func (t *triage) finish([]byte) (any, int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.answers) != len(t.file.Cards) {
		return nil, http.StatusConflict, fmt.Errorf("%d of %d answered", len(t.answers), len(t.file.Cards))
	}
	t.once.Do(func() {
		t.say("done %d", len(t.file.Cards))
		close(t.done)
	})
	return map[string]bool{"ok": true}, 0, nil
}
