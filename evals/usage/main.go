// Command usage totals the tokens that a space's Claude Code sessions used, by role (Chief,
// Scout, delegates, other), from the session logs in ~/.claude/projects. It reads only the usage
// numbers and each session's first prompt, never the conversation, and prints no text from either.
//
//	go run ./evals/usage "<space folder>"        # or a projects folder name
//	go run ./evals/usage -since 2026-12-15 "<space folder>"
//
// Tokens, not dollars: prices change, and a cache read costs a fraction of an input token.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Claude Code names a project folder after the path with every character but a letter or digit
// changed to a hyphen.
var nonWord = regexp.MustCompile(`[^A-Za-z0-9]`)

type totals struct {
	Sessions, Turns, Out, CacheRead, CacheWrite, In int
}

func main() {
	since := flag.String("since", "", "only turns on or after this date (YYYY-MM-DD)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: usage [-since YYYY-MM-DD] <space folder or projects folder name>")
		os.Exit(2)
	}
	dir := flag.Arg(0)
	home, _ := os.UserHomeDir()
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		abs, _ := filepath.Abs(dir)
		dir = filepath.Join(home, ".claude", "projects", nonWord.ReplaceAllString(abs, "-"))
	} else {
		dir = filepath.Join(home, ".claude", "projects", dir)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no session logs in", dir)
		os.Exit(1)
	}
	roles := map[string]*totals{}
	for _, f := range files {
		role, t := scan(f, *since)
		if t.Turns == 0 {
			continue
		}
		r := roles[role]
		if r == nil {
			r = &totals{}
			roles[role] = r
		}
		r.Sessions++
		r.Turns += t.Turns
		r.Out += t.Out
		r.CacheRead += t.CacheRead
		r.CacheWrite += t.CacheWrite
		r.In += t.In
	}
	names := make([]string, 0, len(roles))
	for n := range roles {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return roles[names[i]].CacheRead > roles[names[j]].CacheRead })
	fmt.Printf("%-9s %8s %7s %14s %12s %11s %16s\n", "role", "sessions", "turns", "cache read", "cache write", "output", "read per turn")
	for _, n := range names {
		r := roles[n]
		fmt.Printf("%-9s %8d %7d %14d %12d %11d %16d\n", n, r.Sessions, r.Turns, r.CacheRead, r.CacheWrite, r.Out, r.CacheRead/r.Turns)
	}
}

// scan totals one session log and names its role from the first prompt docket gave it.
func scan(path, since string) (string, totals) {
	f, err := os.Open(path)
	if err != nil {
		return "", totals{}
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	role := ""
	var t totals
	for sc.Scan() {
		var d struct {
			Type, Timestamp string
			Attachment      struct{ HookName, Content string }
			Message         struct {
				Content any
				Usage   struct {
					In         int `json:"input_tokens"`
					Out        int `json:"output_tokens"`
					CacheRead  int `json:"cache_read_input_tokens"`
					CacheWrite int `json:"cache_creation_input_tokens"`
				}
			}
		}
		if json.Unmarshal(sc.Bytes(), &d) != nil {
			continue
		}
		if role == "" && d.Type == "user" {
			role = classify(d.Message.Content)
		}
		// After /clear the first prompt is the command itself; docket's hook gives the session its
		// real one again (ADR 0050).
		if role == "" || role == "other" {
			if d.Attachment.HookName == "SessionStart:clear" {
				if r := classify(d.Attachment.Content); r != "other" {
					role = r
				}
			}
		}
		if d.Type != "assistant" || (since != "" && d.Timestamp < since) {
			continue
		}
		u := d.Message.Usage
		if u.In+u.Out+u.CacheRead+u.CacheWrite == 0 {
			continue
		}
		t.Turns++
		t.In += u.In
		t.Out += u.Out
		t.CacheRead += u.CacheRead
		t.CacheWrite += u.CacheWrite
	}
	if role == "" {
		role = "other"
	}
	return role, t
}

var roleRe = regexp.MustCompile(`You are (?:docket:)?[\w.-]+[-:](chief|scout)\b`)

// classify names a session by what its first prompt says docket told it to be.
func classify(content any) string {
	s, _ := content.(string)
	if s == "" {
		b, _ := json.Marshal(content)
		s = string(b)
	}
	if len(s) > 400 {
		s = s[:400]
	}
	if m := roleRe.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	if strings.Contains(s, "Your brief is docket item") {
		return "delegate"
	}
	return "other"
}
