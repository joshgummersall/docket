package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// cardsSpace makes a space with two actions and a cards file naming them.
func cardsSpace(t *testing.T) (root, cards string) {
	t.Helper()
	isolateGit(t)
	tmp := t.TempDir()
	if _, err := run(t, tmp, "init", "sp"); err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(tmp, "sp")
	os.MkdirAll(filepath.Join(root, "Home"), 0o755)
	os.WriteFile(filepath.Join(root, "Home", "Water plants.md"), []byte("---\nkind: action\n---\n"), 0o644)
	os.WriteFile(filepath.Join(root, "Home", "Fix gate.md"), []byte("---\nkind: action\n---\n"), 0o644)
	if _, err := run(t, root, "commit", "add actions", "--actor", "agent"); err != nil {
		t.Fatal(err)
	}
	return root, filepath.Join(root, "cards.json")
}

func cardsJSON(t *testing.T, root string, extra string) string {
	t.Helper()
	ids := map[string]string{}
	for _, n := range []string{"Water plants", "Fix gate"} {
		b, _ := os.ReadFile(filepath.Join(root, "Home", n+".md"))
		m := regexp.MustCompile(`id: (\w+)`).FindStringSubmatch(string(b))
		if m == nil {
			t.Fatalf("no id in %s", n)
		}
		ids[n] = m[1]
	}
	return `{"scope":"Home","cards":[
 {"id":"` + ids["Water plants"] + `","title":"Water plants","rec":{"move":"keep","reason":"Weekly."},"context":"</script><b>x</b>"` + extra + `},
 {"id":"` + ids["Fix gate"] + `","title":"Fix gate","rec":{"move":"cancel","reason":"Moved."}}]}`
}

func TestCardsServesCardsAndPrintsAnswers(t *testing.T) {
	root, cards := cardsSpace(t)
	os.WriteFile(cards, []byte(cardsJSON(t, root, "")), 0o644)
	pr, pw := io.Pipe()
	errc := make(chan error, 1)
	go func() {
		a := NewApp(pw)
		a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
		a.getwd = func() (string, error) { return root, nil }
		errc <- a.run([]string{"cards", cards, "--no-open"})
		pw.Close()
	}()
	lines := make(chan string, 100)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	next := func() string {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatal("output ended early")
			}
			return l
		case <-time.After(5 * time.Second):
			t.Fatal("no output")
		}
		return ""
	}
	first := next()
	m := regexp.MustCompile(`^cards: 2 cards at (http://127\.0\.0\.1:\d+)/\?t=(\w+)$`).FindStringSubmatch(first)
	if m == nil {
		t.Fatalf("first line: %q", first)
	}
	base, tok := m[1], m[2]
	post := func(path, body string) (int, string) {
		res, err := http.Post(base+path+"?t="+tok, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	// The page carries the cards, and the one thing that could break out of
	// its script is escaped.
	res, err := http.Get(base + "/?t=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(string(page), `"scope":"Home"`) || strings.Contains(string(page), `"context":"</script>`) {
		t.Errorf("page %d: scope missing or script not escaped", res.StatusCode)
	}
	// A request without the token, or from another host, is refused.
	if r, _ := http.Get(base + "/"); r.StatusCode != 403 {
		t.Errorf("no token: %d", r.StatusCode)
	}
	if code, _ := post("/finish", "{}"); code != 409 {
		t.Errorf("finish before the last answer: %d", code)
	}
	if r, _ := http.Post(base+"/answer?t="+tok, "text/plain", strings.NewReader("{}")); r.StatusCode != 415 {
		t.Errorf("a form post: %d", r.StatusCode)
	}

	var ids []string
	var cj cardsFile
	json.Unmarshal([]byte(cardsJSON(t, root, "")), &cj)
	for _, c := range cj.Cards {
		ids = append(ids, c.ID)
	}
	if code, _ := post("/answer", `{"id":"nope","move":"keep"}`); code != 400 {
		t.Errorf("unknown card: %d", code)
	}
	post("/answer", `{"id":"`+ids[0]+`","move":"later","note":"after\nthe trip"}`)
	if got, want := next(), ids[0]+" later 2026-12-20 (suggested keep) | Water plants | note: after the trip"; got != want {
		t.Errorf("later line:\n got %q\nwant %q", got, want)
	}
	post("/undo", `{"id":"`+ids[0]+`"}`)
	if got := next(); got != ids[0]+" undo" {
		t.Errorf("undo line: %q", got)
	}
	post("/answer", `{"id":"`+ids[0]+`","move":"keep"}`)
	if got := next(); got != ids[0]+" keep | Water plants" {
		t.Errorf("keep line: %q", got)
	}
	post("/answer", `{"id":"`+ids[1]+`","move":"done","note":"did it"}`)
	if got := next(); got != ids[1]+" done (suggested cancel) | Fix gate | note: did it" {
		t.Errorf("done line: %q", got)
	}
	post("/answer", `{"id":"`+ids[1]+`","move":"discuss"}`)
	if got := next(); got != ids[1]+" discuss (suggested cancel) | Fix gate" {
		t.Errorf("discuss line: %q", got)
	}
	if code, _ := post("/finish", "{}"); code != 200 {
		t.Errorf("finish: %d", code)
	}
	// One answer matched and the other is discuss: no overrides line.
	if got := next(); got != "done 2" {
		t.Errorf("last line: %q", got)
	}
	if err := <-errc; err != nil {
		t.Errorf("cards: %v", err)
	}
	// It changed nothing in the space.
	if out, _ := run(t, root, "today"); !strings.Contains(out, "Water plants") || !strings.Contains(out, "Fix gate") {
		t.Errorf("today after cards:\n%s", out)
	}
}

func TestCardsRefusesBadCards(t *testing.T) {
	root, cards := cardsSpace(t)
	for name, body := range map[string]string{
		"no cards":       `{"cards":[]}`,
		"unknown field":  `{"cards":[{"id":"x","title":"t","nope":1}]}`,
		"unknown item":   `{"cards":[{"id":"zzzz","title":"t"}]}`,
		"discuss as rec": `{"cards":[{"id":"x","title":"t","rec":{"move":"discuss"}}]}`,
		"bad link":       `{"cards":[{"id":"x","title":"t","links":[{"label":"l","url":"javascript:alert(1)"}]}]}`,
		"twice":          `{"cards":[{"id":"x","title":"t"},{"id":"x","title":"u"}]}`,
	} {
		os.WriteFile(cards, []byte(body), 0o644)
		var out bytes.Buffer
		a := NewApp(&out)
		a.getwd = func() (string, error) { return root, nil }
		if err := a.run([]string{"cards", cards, "--no-open"}); err == nil {
			t.Errorf("%s: want an error", name)
		}
		if out.Len() != 0 {
			t.Errorf("%s: printed %q before refusing", name, out.String())
		}
	}
}

func TestCardsStopsWhenIdle(t *testing.T) {
	root, cards := cardsSpace(t)
	os.WriteFile(cards, []byte(cardsJSON(t, root, "")), 0o644)
	var out bytes.Buffer
	a := NewApp(&out)
	a.getwd = func() (string, error) { return root, nil }
	if err := a.run([]string{"cards", cards, "--no-open", "--idle", "1ms"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "stopped 0 of 2 answered") {
		t.Errorf("output: %q", out.String())
	}
}

// runCards starts docket cards on a file and returns the address pieces and a
// reader of its output lines.
func runCards(t *testing.T, root, cards string, flags ...string) (base, tok string, next func() string, errc chan error) {
	t.Helper()
	pr, pw := io.Pipe()
	errc = make(chan error, 1)
	go func() {
		a := NewApp(pw)
		a.now = func() time.Time { return time.Date(2026, 12, 13, 9, 0, 0, 0, time.Local) }
		a.getwd = func() (string, error) { return root, nil }
		errc <- a.run(append([]string{"cards", cards, "--no-open"}, flags...))
		pw.Close()
	}()
	lines := make(chan string, 100)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	next = func() string {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatal("output ended early")
			}
			return l
		case <-time.After(5 * time.Second):
			t.Fatal("no output")
		}
		return ""
	}
	m := regexp.MustCompile(`^cards: \d+ cards at (http://127\.0\.0\.1:\d+)/\?t=(\w+)$`).FindStringSubmatch(next())
	if m == nil {
		t.Fatal("no address line")
	}
	return m[1], m[2], next, errc
}

// With --port two runs in turn have one address, so one Vimium rule covers
// both and no other local page. A port in use is refused, not swapped.
func TestCardsPort(t *testing.T) {
	root, cards := cardsSpace(t)
	os.WriteFile(cards, []byte(`{"scope":"Home","cards":[{"kind":"note","id":"a","title":"t"}]}`), 0o644)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	var out bytes.Buffer
	a := NewApp(&out)
	a.getwd = func() (string, error) { return root, nil }
	if err := a.run([]string{"cards", cards, "--no-open", "--port", port}); err == nil || !strings.Contains(err.Error(), "port "+port) {
		t.Errorf("a port in use: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("a port in use: printed %q", out.String())
	}
	ln.Close()

	// Vimium turns * into .* and leaves the rest a regular expression.
	rule := regexp.MustCompile("^" + strings.ReplaceAll("http://127.0.0.1:"+port+"/*", "*", ".*") + "$")
	for range 2 {
		base, tok, next, errc := runCards(t, root, cards, "--port", port)
		u := base + "/?t=" + tok
		if !rule.MatchString(u) {
			t.Errorf("%s does not match %s", u, rule)
		}
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		page, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(page), `"scope":"Home"`) {
			t.Errorf("%s: %d, or no cards on the page", u, res.StatusCode)
		}
		for _, p := range []struct{ path, body string }{{"/answer", `{"id":"a","move":"keep"}`}, {"/finish", "{}"}} {
			res, err := http.Post(base+p.path+"?t="+tok, "application/json", strings.NewReader(p.body))
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			next()
		}
		if err := <-errc; err != nil {
			t.Fatal(err)
		}
	}
	if rule.MatchString("http://127.0.0.1:1/") {
		t.Error("the rule matches another port")
	}
}

// cards_port in config.toml is the port with no flag; --port wins over it, and
// --port 0 takes any free one. Without either, any free port.
func TestCardsPortSetting(t *testing.T) {
	root, cards := cardsSpace(t)
	os.WriteFile(cards, []byte(`{"scope":"Home","cards":[{"kind":"note","id":"a","title":"t"}]}`), 0o644)
	freePort := func() string {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	}
	set, flag := freePort(), freePort()
	for flag == set {
		flag = freePort()
	}

	// No setting and no flag: two runs at once, on two ports.
	one, _, _, _ := runCards(t, root, cards)
	two, _, _, _ := runCards(t, root, cards)
	if one == two {
		t.Errorf("both runs at %s", one)
	}

	writeFile(t, root, ".docket/config.toml", "cards_port = "+set+"\n")
	if base, _, _, _ := runCards(t, root, cards); base != "http://127.0.0.1:"+set {
		t.Errorf("cards_port %s: served at %s", set, base)
	}
	// That run is still open, so its port is in use: the error says what to do.
	a := NewApp(io.Discard)
	a.getwd = func() (string, error) { return root, nil }
	err := a.run([]string{"cards", cards, "--no-open"})
	if err == nil || !strings.Contains(err.Error(), "port "+set+" is in use") || !strings.Contains(err.Error(), "--port 0") {
		t.Errorf("cards_port in use: %v", err)
	}
	if base, _, _, _ := runCards(t, root, cards, "--port", flag); base != "http://127.0.0.1:"+flag {
		t.Errorf("--port %s: served at %s", flag, base)
	}
	if base, _, _, _ := runCards(t, root, cards, "--port", "0"); base == "http://127.0.0.1:"+set {
		t.Errorf("--port 0: served at %s, the setting's port", base)
	}

	for _, bad := range []string{"-1", "65536"} {
		writeFile(t, root, ".docket/config.toml", "cards_port = "+bad+"\n")
		if err := a.run([]string{"cards", cards, "--no-open"}); err == nil || !strings.Contains(err.Error(), "cards_port") {
			t.Errorf("cards_port = %s: %v", bad, err)
		}
	}
}

func TestCardsOptionsValuesAndNoteCards(t *testing.T) {
	root, cards := cardsSpace(t)
	b, _ := os.ReadFile(filepath.Join(root, "Home", "Water plants.md"))
	id := regexp.MustCompile(`id: (\w+)`).FindStringSubmatch(string(b))[1]
	os.WriteFile(cards, []byte(`{"scope":"Review","cards":[
 {"id":"`+id+`","title":"Wait on Dana","rec":{"move":"follow-up"},"draft":"Hi Dana,\nany news on \"the quote\" | thanks?",
  "options":[{"move":"keep-waiting","label":"Keep waiting"},{"move":"follow-up","label":"Send follow-up","input":"text"},{"move":"later","label":"Later"},{"move":"revisit","label":"New date","input":"date"}]},
 {"kind":"note","id":"rule-1","title":"Adopt a rule?","related":[{"id":"m2e4","title":"A sibling"}],"options":[{"move":"adopt","label":"Adopt"},{"move":"never","label":"Never"}]}]}`), 0o644)
	base, tok, next, errc := runCards(t, root, cards)
	post := func(path, body string) int {
		res, err := http.Post(base+path+"?t="+tok, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	// The page offers the card's own options and not the default moves.
	res, _ := http.Get(base + "/?t=" + tok)
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(page), `"related":[{"id":"m2e4","title":"A sibling"}]`) {
		t.Errorf("page lacks the related item")
	}
	if !strings.Contains(string(page), `"move":"follow-up"`) || strings.Contains(string(page), `"move":"someday"`) {
		t.Errorf("page options: %s", page)
	}
	for name, body := range map[string]string{
		"a default move the card does not offer": `{"id":"` + id + `","move":"cancel"}`,
		"text without text":                      `{"id":"` + id + `","move":"follow-up","value":"  "}`,
		"a bad date":                             `{"id":"` + id + `","move":"revisit","value":"next week"}`,
	} {
		if code := post("/answer", body); code != 400 {
			t.Errorf("%s: %d", name, code)
		}
	}
	post("/answer", `{"id":"`+id+`","move":"follow-up","value":"Hi Dana,\nany news on \"the quote\" | thanks?","note":"polite"}`)
	want := id + ` follow-up "Hi Dana,\nany news on \"the quote\" | thanks?" | Wait on Dana | note: polite`
	if got := next(); got != want {
		t.Errorf("text line:\n got %q\nwant %q", got, want)
	}
	post("/answer", `{"id":"`+id+`","move":"revisit","value":"2027-01-10"}`)
	if got, want := next(), id+" revisit 2027-01-10 (suggested follow-up) | Wait on Dana"; got != want {
		t.Errorf("date line:\n got %q\nwant %q", got, want)
	}
	post("/answer", `{"id":"`+id+`","move":"later"}`)
	if got, want := next(), id+" later 2026-12-20 (suggested follow-up) | Wait on Dana"; got != want {
		t.Errorf("later line:\n got %q\nwant %q", got, want)
	}
	post("/answer", `{"id":"rule-1","move":"adopt"}`)
	if got := next(); got != "rule-1 adopt | Adopt a rule?" {
		t.Errorf("note card line: %q", got)
	}
	post("/answer", `{"id":"rule-1","move":"discuss"}`)
	if got := next(); got != "rule-1 discuss | Adopt a rule?" {
		t.Errorf("discuss line: %q", got)
	}
	// Undo steps back a card with a value, and a new answer replaces it.
	post("/undo", `{"id":"rule-1"}`)
	if got := next(); got != "rule-1 undo" {
		t.Errorf("undo line: %q", got)
	}
	post("/answer", `{"id":"rule-1","move":"never"}`)
	next()
	if code := post("/finish", "{}"); code != 200 {
		t.Errorf("finish: %d", code)
	}
	if got := next(); got != "overrides: follow-up->later 1 ("+id+")" {
		t.Errorf("overrides line: %q", got)
	}
	if got := next(); got != "done 2" {
		t.Errorf("last line: %q", got)
	}
	if err := <-errc; err != nil {
		t.Errorf("cards: %v", err)
	}
}

// A run ends with its overrides counted by kind, so Chief need not count them (ADR 0053).
func TestCardsCountsOverrides(t *testing.T) {
	root, cards := cardsSpace(t)
	note := func(id, rec string) string {
		return `{"id":"` + id + `","title":"` + id + `","rec":{"move":"` + rec + `"}}`
	}
	b, _ := os.ReadFile(filepath.Join(root, "Home", "Water plants.md"))
	id := regexp.MustCompile(`id: (\w+)`).FindStringSubmatch(string(b))[1]
	var items []string
	for _, n := range []string{"One", "Two", "Three", "Four"} {
		writeFile(t, root, "Home/"+n+".md", "---\nkind: action\n---\n")
	}
	if _, err := run(t, root, "commit", "more"); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, n := range []string{"One", "Two", "Three", "Four"} {
		i := regexp.MustCompile(`id: (\w+)`).FindStringSubmatch(readFile(t, root, "Home/"+n+".md"))[1]
		ids = append(ids, i)
		items = append(items, note(i, "keep"))
	}
	items = append(items, note(id, "cancel"), `{"kind":"note","id":"rule-1","title":"r","rec":{"move":"keep"}}`)
	os.WriteFile(cards, []byte(`{"cards":[`+strings.Join(items, ",")+`]}`), 0o644)
	base, tok, next, errc := runCards(t, root, cards)
	post := func(path, body string) {
		res, err := http.Post(base+path+"?t="+tok, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
	answer := func(id, move string) {
		post("/answer", `{"id":"`+id+`","move":"`+move+`"}`)
		next()
	}
	answer(id, "done")
	answer(ids[0], "cancel")
	answer(ids[1], "someday")
	post("/undo", `{"id":"`+ids[1]+`"}`)
	next()
	answer(ids[1], "cancel")
	answer(ids[2], "discuss")
	answer(ids[3], "keep")
	answer("rule-1", "cancel")
	post("/finish", "{}")
	if got, want := next(), "overrides: keep->cancel 2 ("+ids[0]+" "+ids[1]+"), cancel->done 1 ("+id+")"; got != want {
		t.Errorf("overrides line:\n got %q\nwant %q", got, want)
	}
	if got := next(); got != "done 6" {
		t.Errorf("last line: %q", got)
	}
	if err := <-errc; err != nil {
		t.Error(err)
	}
}

// An answer says when the user opened the context first, and a run says when they
// did on most cards (ADR 0067).
func TestCardsSaysContextWasOpened(t *testing.T) {
	const flag = " (opened context)"
	for _, tc := range []struct {
		name   string
		opened int // of five cards, the first with no context
		want   string
	}{
		{"most", 4, "opened context: 3 of 4"},
		{"half", 3, "done 5"},
		{"none", 0, "done 5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, cards := cardsSpace(t)
			var items []string
			for i := 1; i <= 5; i++ {
				ctx := "Why."
				if i == 1 {
					ctx = ""
				}
				items = append(items, fmt.Sprintf(`{"kind":"note","id":"n-%d","title":"N","rec":{"move":"keep"},"context":%q}`, i, ctx))
			}
			os.WriteFile(cards, []byte(`{"cards":[`+strings.Join(items, ",")+`]}`), 0o644)
			base, tok, next, errc := runCards(t, root, cards)
			post := func(path, body string) {
				res, err := http.Post(base+path+"?t="+tok, "application/json", strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				res.Body.Close()
			}
			answer := func(i int, opened bool, want string) {
				t.Helper()
				post("/answer", fmt.Sprintf(`{"id":"n-%d","move":"cancel","note":"no","opened":%t}`, i, opened))
				if got := next(); got != want {
					t.Errorf("answer line:\n got %q\nwant %q", got, want)
				}
			}
			// An undo clears the flag with the answer.
			answer(5, true, "n-5 cancel (suggested keep)"+flag+" | N | note: no")
			post("/undo", `{"id":"n-5"}`)
			next()
			for i := 1; i <= 5; i++ {
				f := ""
				if i <= tc.opened && i > 1 {
					f = flag
				}
				answer(i, i <= tc.opened, fmt.Sprintf("n-%d cancel (suggested keep)%s | N | note: no", i, f))
			}
			post("/finish", "{}")
			if got := next(); got != tc.want {
				t.Errorf("after the answers: %q, want %q", got, tc.want)
			}
			if tc.want != "done 5" {
				next()
			}
			if err := <-errc; err != nil {
				t.Error(err)
			}
		})
	}
}

func TestCardsRefusesBadOptions(t *testing.T) {
	root, cards := cardsSpace(t)
	for name, body := range map[string]string{
		"discuss as an option":    `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"discuss","label":"d"}]}]}`,
		"bad move word":           `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"Send It","label":"d"}]}]}`,
		"no label":                `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a"}]}]}`,
		"bad input":               `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a","label":"a","input":"file"}]}]}`,
		"later with input":        `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"later","label":"a","input":"date"}]}]}`,
		"same move twice":         `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a","label":"a"},{"move":"a","label":"b"}]}]}`,
		"rec outside options":     `{"cards":[{"kind":"note","id":"x","title":"t","rec":{"move":"keep"},"options":[{"move":"a","label":"a"}]}]}`,
		"a reserved key":          `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a","label":"a","key":"c"}]}]}`,
		"a key twice":             `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a","label":"a","key":"f"},{"move":"b","label":"b","key":"f"}]}]}`,
		"a key of two letters":    `{"cards":[{"kind":"note","id":"x","title":"t","options":[{"move":"a","label":"a","key":"fo"}]}]}`,
		"a related item no title": `{"cards":[{"kind":"note","id":"x","title":"t","related":[{"id":"m2e4"}]}]}`,
		"bad kind":                `{"cards":[{"kind":"thing","id":"x","title":"t"}]}`,
		"an item that is gone":    `{"cards":[{"id":"zzzz","title":"t"}]}`,
	} {
		os.WriteFile(cards, []byte(body), 0o644)
		var out bytes.Buffer
		a := NewApp(&out)
		a.getwd = func() (string, error) { return root, nil }
		if err := a.run([]string{"cards", cards, "--no-open"}); err == nil {
			t.Errorf("%s: want an error", name)
		}
		if out.Len() != 0 {
			t.Errorf("%s: printed %q before refusing", name, out.String())
		}
	}
	// A note card needs no item in the space.
	os.WriteFile(cards, []byte(`{"cards":[{"kind":"note","id":"rule-1","title":"t"}]}`), 0o644)
	var out bytes.Buffer
	a := NewApp(&out)
	a.getwd = func() (string, error) { return root, nil }
	if err := a.run([]string{"cards", cards, "--no-open", "--idle", "1ms"}); err != nil {
		t.Errorf("note card: %v", err)
	}
}
