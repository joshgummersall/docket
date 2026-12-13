package space

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Doc is a markdown file split into its frontmatter lines and body. docket
// edits frontmatter line by line, so the rest of the file keeps the
// formatting the agent or the user gave it.
type Doc struct {
	Front []string // lines between the --- fences, without newlines
	Body  string   // everything after the closing fence
	HasFM bool
}

// SplitDoc splits text into frontmatter and body. A file without a leading
// "---" line has no frontmatter.
func SplitDoc(text string) Doc {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return Doc{Body: text}
	}
	rest := text[4:]
	var front []string
	for {
		i := strings.IndexByte(rest, '\n')
		line := rest
		if i >= 0 {
			line = rest[:i]
		}
		if line == "---" {
			body := ""
			if i >= 0 {
				body = rest[i+1:]
			}
			return Doc{Front: front, Body: body, HasFM: true}
		}
		if i < 0 {
			// No closing fence: not frontmatter.
			return Doc{Body: text}
		}
		front = append(front, line)
		rest = rest[i+1:]
	}
}

// String joins the doc back into file text.
func (d Doc) String() string {
	if !d.HasFM {
		return d.Body
	}
	return "---\n" + strings.Join(d.Front, "\n") + "\n---\n" + d.Body
}

// Fields parses the frontmatter. Every value must be a scalar or a list of
// scalars: docket frontmatter is flat.
func (d Doc) Fields() (map[string]Value, []string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(strings.Join(d.Front, "\n")), &root); err != nil {
		return nil, nil, fmt.Errorf("frontmatter is not valid YAML: %v", err)
	}
	out := map[string]Value{}
	var order []string
	if root.Kind == 0 {
		return out, nil, nil // empty frontmatter
	}
	m := root.Content[0]
	if m.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("frontmatter must be key: value lines")
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i].Value, m.Content[i+1]
		if _, dup := out[k]; dup {
			return nil, nil, fmt.Errorf("%s: set twice", k)
		}
		switch v.Kind {
		case yaml.ScalarNode:
			if v.Tag == "!!null" {
				out[k] = Value{Null: true}
			} else {
				out[k] = Value{S: v.Value}
			}
		case yaml.SequenceNode:
			val := Value{List: true}
			for _, c := range v.Content {
				if c.Kind != yaml.ScalarNode {
					return nil, nil, fmt.Errorf("%s: list items must be plain values", k)
				}
				val.Items = append(val.Items, c.Value)
			}
			out[k] = val
		default:
			return nil, nil, fmt.Errorf("%s: must be a value or a list, not a nested map", k)
		}
		order = append(order, k)
	}
	return out, order, nil
}

// Value is one frontmatter value.
type Value struct {
	S     string
	List  bool
	Items []string
	Null  bool
}

// Set writes key: value, replacing the key's line or adding one before the
// closing fence. docket sets only plain values (IDs, states, dates, counts)
// that YAML never needs quoted.
func (d *Doc) Set(key, value string) {
	line := key + ": " + value
	for i, l := range d.Front {
		if keyOf(l) == key {
			d.Front[i] = line
			return
		}
	}
	d.Front = append(d.Front, line)
	d.HasFM = true
}

// InsertAfter writes key: value just after the line for after (or first).
func (d *Doc) InsertAfter(after, key, value string) {
	line := key + ": " + value
	for i, l := range d.Front {
		if keyOf(l) == after {
			d.Front = append(d.Front[:i+1], append([]string{line}, d.Front[i+1:]...)...)
			return
		}
	}
	d.Front = append([]string{line}, d.Front...)
}

// Delete removes key's line.
func (d *Doc) Delete(key string) {
	for i, l := range d.Front {
		if keyOf(l) == key {
			d.Front = append(d.Front[:i], d.Front[i+1:]...)
			return
		}
	}
}

// keyOf returns the key of a top-level "key: value" line, or "".
func keyOf(line string) string {
	if line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '#' || line[0] == '-' {
		return ""
	}
	k, _, ok := strings.Cut(line, ":")
	if !ok {
		return ""
	}
	return strings.TrimSpace(k)
}
