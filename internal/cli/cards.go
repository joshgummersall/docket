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
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joshgummersall/docket/internal/space"
	"github.com/spf13/cobra"
)

// cardsPage is the page docket cards serves: one file, no dependencies.
// The text /*BOOT*/{}/*END*/ marks where the cards go.
//
//go:embed cards_page.html
var cardsPage string

const cardsBoot = "/*BOOT*/{}/*END*/"

// defaultMoves are the answers a card without options takes (ADR 0045).
var defaultMoves = []cardOption{
	{Move: "keep", Label: "Keep"}, {Move: "done", Label: "Done"}, {Move: "later", Label: "Later"},
	{Move: "someday", Label: "Someday"}, {Move: "cancel", Label: "Cancel"},
}

var moveRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// cardOption is one answer a card offers. Input is "", "date" or "text": the
// answer then carries a value (a date, or the text the user wrote or edited).
// Later has no input; docket gives it a date (triage_later_days).
type cardOption struct {
	Move  string `json:"move"`
	Label string `json:"label"`
	Input string `json:"input,omitempty"`
	// Key is the letter that picks it. Left out, the page takes the first
	// free letter of the label; keep, done, later, someday and cancel keep
	// K, D, L, S and X.
	Key string `json:"key,omitempty"`
}

// cardItem is one decision on the page. Kind "item" (the default) names an
// item or area in the space; "note" names nothing, and Chief applies its
// answer to the file its context names (ADR 0046).
type cardItem struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Project   string `json:"project"`
	Age       string `json:"age"`
	Deferrals int    `json:"deferrals"`
	Waiting   string `json:"waiting"`
	Rec       struct {
		Move   string `json:"move"`
		Reason string `json:"reason"`
	} `json:"rec"`
	Context string       `json:"context"`
	Options []cardOption `json:"options"`
	// Draft fills the text field of an option with Input "text": a follow-up
	// message, or a proposed next action.
	Draft string `json:"draft"`
	Links []struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	} `json:"links"`
	// Related names other items that bear on the decision (a possible
	// duplicate, a sibling), so the user can see them on the page.
	Related []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"related"`
}

// moves is what the card offers, without discuss, which is always there.
func (c *cardItem) moves() []cardOption {
	if len(c.Options) > 0 {
		return c.Options
	}
	return defaultMoves
}

func (c *cardItem) option(move string) (cardOption, bool) {
	for _, o := range c.moves() {
		if o.Move == move {
			return o, true
		}
	}
	if move == "discuss" {
		return cardOption{Move: "discuss", Label: "Discuss"}, true
	}
	return cardOption{}, false
}

// cardsFile is what Chief writes for docket cards to serve.
type cardsFile struct {
	Scope string     `json:"scope"`
	Cards []cardItem `json:"cards"`
}

func (a *App) newCardsCommand() *cobra.Command {
	var noOpen bool
	var port int
	var idle time.Duration
	c := &cobra.Command{
		Use:   "cards <cards.json>",
		Short: "Serve a page of decision cards on this machine and print each answer as a line",
		Long: `cards serves the cards in a JSON file as a page for the user to click through
with the keyboard, opens it in the browser, and prints one line per answer on
stdout as it comes, so a Chief that watches the output can act while the user
works. It changes nothing in the space: Chief applies the answers (see the
triage and review skills).

The file is {"scope": "...", "cards": [{"id", "kind", "title", "project",
"age", "deferrals", "waiting", "rec": {"move", "reason"}, "context",
"options": [{"move", "label", "input", "key"}], "draft", "related": [{"id",
"title"}], "links": [{"label", "url"}]}]}. Related items show on the card. A card of kind "item" (the default) names an item or area in the
space by id. A card of kind "note" names nothing: its id is any short unique
string. Without options a card offers keep, done, later, someday and cancel;
with options, those moves only. Every card also offers discuss. An option's
input is "date" or "text": its answer carries a date, or the text the user
wrote (the card's draft is the starting text). rec.move must be one of the
card's moves, never discuss.

Output, one line each:
  cards: <n> cards at <url>
  <id> <move> [<value>] [(suggested <move>)] [(opened context)] | <title> [| note: <text>]
  <id> undo
  overrides: <suggested>-><move> <count> (<ids>), ...
  opened context: <n> of <m>
  done <n>
  stopped <n> of <m> answered     (idle or interrupted)
A later answer carries its date: the triage_later_days setting from today. A
date answer carries its date; a text answer carries the text as a JSON string,
so a multi-line message stays on one line.
The overrides line comes just before done or stopped, when an answer differed
from its suggestion. It leaves out discuss, which has no outcome yet.
(opened context) means the user opened the card's context before the answer.
The opened context line comes only when they did so on most of the answered
cards that have one, and on three or more.
The page listens on 127.0.0.1 only, with a token in its address. Its
port is --port, else cards_port in .docket/config.toml, else any free one, a new
one each run. A set port keeps one address, so a browser rule can name it; a
port in use is an error, never swapped for another. --port 0 takes any free one.`,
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
			f, err := readCardsFile(path)
			if err != nil {
				return err
			}
			for _, c := range f.Cards {
				if c.Kind == "note" {
					continue
				}
				if _, err := sp.Lookup(c.ID, cwd); err != nil {
					return fmt.Errorf("card %q: %w", c.ID, err)
				}
			}
			if !cmd.Flags().Changed("port") {
				port = sp.Cfg.CardsPort
			}
			later, err := space.ParseDate(fmt.Sprintf("+%dd", sp.Cfg.TriageLaterDays), a.now().Local())
			if err != nil {
				return err
			}
			t := newCardsRun(a.stdout, f, a.now().Local().Format(space.DateLayout), later, sp.Cfg.TriageLaterDays)
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return t.serve(ctx, port, idle, func(u string) {
				if !noOpen {
					if err := openURL(u); err != nil {
						fmt.Fprintf(os.Stderr, "could not open the browser: %v\n", err)
					}
				}
			})
		},
	}
	c.Flags().BoolVar(&noOpen, "no-open", false, "print the address; do not open the browser")
	c.Flags().IntVar(&port, "port", 0, "listen on this port; 0 takes any free one (default: cards_port in .docket/config.toml)")
	c.Flags().DurationVar(&idle, "idle", 2*time.Hour, "stop after this long with no request")
	return c
}

func readCardsFile(path string) (cardsFile, error) {
	var f cardsFile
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
		switch c.Kind {
		case "":
			c.Kind = "item"
		case "item", "note":
		default:
			return f, fmt.Errorf("%s: card %q: kind %q is not item or note", path, c.ID, c.Kind)
		}
		moves, keys := map[string]bool{}, map[string]bool{}
		for j, o := range c.Options {
			switch {
			case !moveRe.MatchString(o.Move) || o.Move == "discuss" || o.Move == "undo":
				return f, fmt.Errorf("%s: card %q: option %d: move %q is not a lower-case word, or is discuss", path, c.ID, j+1, o.Move)
			case strings.TrimSpace(o.Label) == "":
				return f, fmt.Errorf("%s: card %q: option %q needs a label", path, c.ID, o.Move)
			case o.Input != "" && o.Input != "date" && o.Input != "text":
				return f, fmt.Errorf("%s: card %q: option %q: input %q is not date or text", path, c.ID, o.Move, o.Input)
			case o.Input != "" && o.Move == "later":
				return f, fmt.Errorf("%s: card %q: later takes no input; docket gives it a date", path, c.ID)
			case o.Key != "" && (len(o.Key) != 1 || o.Key[0] < 'a' || o.Key[0] > 'z' || strings.Contains("cuin", o.Key)):
				return f, fmt.Errorf("%s: card %q: option %q: key %q is not a lower-case letter other than c, u, i or n", path, c.ID, o.Move, o.Key)
			case o.Key != "" && keys[o.Key]:
				return f, fmt.Errorf("%s: card %q: key %q is used twice", path, c.ID, o.Key)
			case moves[o.Move]:
				return f, fmt.Errorf("%s: card %q: option %q appears twice", path, c.ID, o.Move)
			}
			moves[o.Move] = true
			keys[o.Key] = true
		}
		if m := c.Rec.Move; m != "" {
			if _, ok := c.option(m); !ok || m == "discuss" {
				return f, fmt.Errorf("%s: card %q: rec.move %q is not one of the card's moves", path, c.ID, m)
			}
		}
		for _, r := range c.Related {
			if r.ID == "" || strings.TrimSpace(r.Title) == "" {
				return f, fmt.Errorf("%s: card %q: a related item needs an id and a title", path, c.ID)
			}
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

// cardsRun is one run: the cards, the answers so far and the server.
type cardsRun struct {
	out       io.Writer
	file      cardsFile
	date      string // today
	later     string // the date a later answer defers to
	laterDays int
	token     string

	mu      sync.Mutex
	host    string
	answers map[string]string // card id -> its answer line
	moves   map[string]string // card id -> the move it took
	opened  map[string]bool   // card id -> its context was open before the answer
	active  time.Time
	done    chan struct{}
	once    sync.Once
}

func newCardsRun(out io.Writer, f cardsFile, date, later string, laterDays int) *cardsRun {
	b := make([]byte, 16)
	rand.Read(b)
	return &cardsRun{out: out, file: f, date: date, later: later, laterDays: laterDays, token: hex.EncodeToString(b),
		answers: map[string]string{}, moves: map[string]string{}, opened: map[string]bool{}, done: make(chan struct{})}
}

func (t *cardsRun) card(id string) *cardItem {
	for i := range t.file.Cards {
		if t.file.Cards[i].ID == id {
			return &t.file.Cards[i]
		}
	}
	return nil
}

// oneLine keeps a value on one stdout line.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// line is the answer for a card, as printed. A text value is a JSON string,
// so it stays on one line whatever it holds.
func (t *cardsRun) line(c *cardItem, move, value, note string, opened bool) string {
	s := c.ID + " " + move
	switch {
	case move == "later":
		s += " " + t.later
	case value != "":
		if o, _ := c.option(move); o.Input == "text" {
			b, _ := json.Marshal(value)
			s += " " + string(b)
		} else {
			s += " " + value
		}
	}
	if sug := c.Rec.Move; sug != "" && sug != move {
		s += " (suggested " + sug + ")"
	}
	if opened {
		s += " (opened context)"
	}
	s += " | " + oneLine(c.Title)
	if note = oneLine(note); note != "" {
		s += " | note: " + note
	}
	return s
}

func (t *cardsRun) say(format string, args ...any) { fmt.Fprintf(t.out, format+"\n", args...) }

func (t *cardsRun) serve(ctx context.Context, port int, idle time.Duration, started func(url string)) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("port %d is in use. An earlier docket cards may still be open: stop it if you started it, and run this again. Otherwise add --port 0 to take any free port, and tell the user that the address differs this time", port)
	}
	if err != nil {
		return fmt.Errorf("cannot serve the cards on port %d: %w", port, err)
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
	t.say("cards: %d cards at %s", len(t.file.Cards), u)
	started(u)

	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-t.done:
			sctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			// A connection a browser opened and never used can hold Shutdown
			// for seconds; the run is done, so close what is left.
			if err := srv.Shutdown(sctx); err != nil {
				srv.Close()
			}
			return nil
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

// sayOverrides prints how many answers differed from their suggestion, by kind
// and most first, so Chief need not count them (ADR 0053). Call it with mu held.
func (t *cardsRun) sayOverrides() {
	ids := map[string][]string{}
	var kinds []string
	for _, c := range t.file.Cards {
		move, sug := t.moves[c.ID], c.Rec.Move
		if c.Kind == "note" || move == "" || move == "discuss" || sug == "" || sug == move {
			continue
		}
		k := sug + "->" + move
		if ids[k] == nil {
			kinds = append(kinds, k)
		}
		ids[k] = append(ids[k], c.ID)
	}
	if len(kinds) == 0 {
		return
	}
	sort.SliceStable(kinds, func(i, j int) bool { return len(ids[kinds[i]]) > len(ids[kinds[j]]) })
	for i, k := range kinds {
		kinds[i] = fmt.Sprintf("%s %d (%s)", k, len(ids[k]), strings.Join(ids[k], " "))
	}
	t.say("overrides: %s", strings.Join(kinds, ", "))
}

// sayOpened says when the user opened the context on most of the answered cards
// that have one: the visible reasons were too thin (ADR 0067). Fewer than three
// say nothing. Call it with mu held.
func (t *cardsRun) sayOpened() {
	n, m := 0, 0
	for _, c := range t.file.Cards {
		if t.moves[c.ID] == "" || c.Context == "" {
			continue
		}
		m++
		if t.opened[c.ID] {
			n++
		}
	}
	if n >= 3 && 2*n > m {
		t.say("opened context: %d of %d", n, m)
	}
}

func (t *cardsRun) stopped() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sayOverrides()
	t.sayOpened()
	t.say("stopped %d of %d answered", len(t.answers), len(t.file.Cards))
}

// check refuses a request that is not from the page this run opened: the
// address, the token and, for a post, a JSON body that a form cannot send.
func (t *cardsRun) check(w http.ResponseWriter, r *http.Request) bool {
	if r.Host != t.host || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(t.token)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	t.mu.Lock()
	t.active = time.Now()
	t.mu.Unlock()
	return true
}

func (t *cardsRun) page(w http.ResponseWriter, r *http.Request) {
	if !t.check(w, r) {
		return
	}
	t.mu.Lock()
	cards := make([]cardItem, len(t.file.Cards))
	copy(cards, t.file.Cards)
	for i := range cards {
		cards[i].Options = append([]cardOption(nil), cards[i].moves()...)
	}
	boot, err := json.Marshal(map[string]any{
		"scope": t.file.Scope, "date": t.date, "token": t.token, "laterDays": t.laterDays,
		"cards": cards, "answers": t.answers,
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
	io.WriteString(w, strings.Replace(cardsPage, cardsBoot, "/*BOOT*/"+string(boot)+"/*END*/", 1))
}

func (t *cardsRun) post(h func(body []byte) (any, int, error)) http.HandlerFunc {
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

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func (t *cardsRun) answer(body []byte) (any, int, error) {
	var in struct {
		ID, Move, Value, Note string
		Opened                bool
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return nil, http.StatusBadRequest, err
	}
	c := t.card(in.ID)
	if c == nil {
		return nil, http.StatusBadRequest, errors.New("unknown card")
	}
	o, ok := c.option(in.Move)
	if !ok {
		return nil, http.StatusBadRequest, errors.New("unknown move")
	}
	value := in.Value
	switch o.Input {
	case "date":
		if _, err := time.Parse(space.DateLayout, value); err != nil || !dateRe.MatchString(value) {
			return nil, http.StatusBadRequest, errors.New("want a date, YYYY-MM-DD")
		}
	case "text":
		if value = strings.TrimSpace(value); value == "" {
			return nil, http.StatusBadRequest, errors.New("want some text")
		}
	default:
		value = ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	opened := in.Opened && c.Context != ""
	line := t.line(c, in.Move, value, in.Note, opened)
	t.answers[c.ID] = line
	t.moves[c.ID] = in.Move
	t.opened[c.ID] = opened
	t.say("%s", line)
	return map[string]string{"line": line}, 0, nil
}

func (t *cardsRun) undo(body []byte) (any, int, error) {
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
	delete(t.moves, in.ID)
	delete(t.opened, in.ID)
	t.say("%s undo", in.ID)
	return map[string]bool{"ok": true}, 0, nil
}

func (t *cardsRun) finish([]byte) (any, int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.answers) != len(t.file.Cards) {
		return nil, http.StatusConflict, fmt.Errorf("%d of %d answered", len(t.answers), len(t.file.Cards))
	}
	t.once.Do(func() {
		t.sayOverrides()
		t.sayOpened()
		t.say("done %d", len(t.file.Cards))
		close(t.done)
	})
	return map[string]bool{"ok": true}, 0, nil
}
