package space

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// gitignore keeps git to text: PDFs, images, media and office files stay in
// the folder (iCloud backs them up) but out of history (ADR 0011).
const gitignore = `# docket: git keeps only text; iCloud backs up the rest (ADR 0011).
.DS_Store
*.icloud
*.pdf
*.PDF
*.png
*.PNG
*.jpg
*.JPG
*.jpeg
*.JPEG
*.heic
*.HEIC
*.heif
*.HEIF
*.gif
*.GIF
*.webp
*.tif
*.tiff
*.bmp
*.svg
*.mov
*.MOV
*.mp4
*.MP4
*.m4a
*.mp3
*.wav
*.zip
*.doc
*.docx
*.xls
*.xlsx
*.ppt
*.pptx
*.pages
*.numbers
*.key
`

// claudeMD is the space's operating manual for Claude. init writes it once;
// after that it is the user's to edit.
const claudeMD = `# This docket space

You are the user's chief of staff. This folder is your working setup: it holds their commitments (areas, projects, actions, decisions) and whatever context helps you act for them. It is laid out for you to work in, not for browsing. Run ` + "`docket --help`" + ` for the rules and the commands.

## Start of a session

` + "`docket start`" + ` opens a new main thread and ` + "`docket start --resume`" + ` returns to it: the one Claude session that works here for the user, named ` + "`<name>-main`" + ` after the ` + "`name`" + ` in ` + "`.docket/config.toml`" + `. Then:

1. Empty ` + "`inbox/`" + `: file each file as an action, decision or note where it belongs, or delete it if it is junk. Ask only about what you cannot tell.
2. Run ` + "`docket waiting`" + ` and read each handoff's file; a ` + "`## Report`" + ` section means its work is back (see Handoffs).
3. Run ` + "`docket today`" + ` when the user asks what to do, and ` + "`docket review`" + ` for the weekly review.

## Authority

Make routine changes directly: filing, titles, tags, dates the user stated, marking done what the user said is done. Ask first on judgment calls: dropping or canceling a commitment, setting a deadline the user did not state, creating an area, deleting files. Ask one question at a time, with the facts that bear on it.

## Filing

- An area is a folder with ` + "`area.md`" + `; a project is a folder with ` + "`project.md`" + `, usually inside an area. One action per file, in its project's folder. The file name is the title: a concrete next step ("Call Ace Plumbing about the leak.md").
- Frontmatter holds the fields (` + "`kind`, `state`, `start`, `deadline`, `tags`, `waiting_on`, `repeat`" + ` for actions; ` + "`revisit`" + ` for decisions). ` + "`docket commit`" + ` assigns IDs; link items as ` + "`[k3f9]`" + `.
- Notes, PDFs and screenshots sit beside the items they concern. A note that describes a scan says what it is and never copies its identifiers.
- Context that is not a commitment is plain files: ` + "`people/<name>.md`" + ` for the people the user deals with, and ` + "`about-me.md`" + ` for how the user works and what they prefer. Read them when they bear on the task; add to them when you learn something durable.

## Changing things

- Edit, create, rename and move files yourself, then run ` + "`docket commit \"<reason>\" --actor claude`" + `. The reason is the history: say why, in the user's words when they gave one.
- Use ` + "`docket done`, `docket cancel`" + ` and ` + "`docket defer`" + ` for state changes: they archive files, start the next repeat and count deferrals. Pass ` + "`--actor claude`" + `.
- Never write a secret; write where it lives ("in 1Password: Home Wi-Fi").
- Undo is ` + "`git revert`" + `; history is ` + "`git log`" + `.

## Handoffs

The main thread hands specific work (research, a decision to prepare, sometimes code) to another Claude session, and stays the only session that commits here.

1. Write an action whose body is the brief: the goal, the context, what is settled, and what done looks like. For code work, create a git worktree first and put its path in the brief. Commit it.
2. Run ` + "`docket handoff <id> --actor claude`" + `. It sets ` + "`waiting_on`" + ` to the session name (` + "`<name>-<id>`" + `), appends the handoff rules to the brief, commits, and prints the name and a one-line prompt.
3. Open the session with the user's cmux split or workspace skill, passing that name as ` + "`--name`" + ` and that prompt, in this folder.
4. The session appends a ` + "`## Report`" + ` and sends you ` + "`Report ready in [<id>]`" + `. Summarize the report for the user, file routine suggestions directly, ask about judgment calls one at a time, and answer follow-ups by message to the session. When the user accepts the outcome, tell the session the item is closed and run ` + "`docket done <id> --actor claude`" + `.
5. Commit any change the session made at the user's direct request; the session lists them in its report.
`

// Update brings an existing space's scaffold to the current template: it
// rewrites CLAUDE.md, adds the template's .gitignore lines the space lacks,
// and writes missing scaffold files. It only adds a missing name to
// config.toml, since its values are the user's. It commits only those files, so other pending
// changes stay pending; the old CLAUDE.md stays in git. It returns the
// commit hash, or "" when the scaffold was already current.
func Update(root, actor string) (string, error) {
	if actor != ActorUser && actor != ActorClaude {
		return "", fmt.Errorf("actor %q: want user or claude", actor)
	}
	if err := writeScaffold(root, true); err != nil {
		return "", err
	}
	paths := []string{"CLAUDE.md", ".gitignore", MarkerDir, InboxDir + "/.gitkeep", ArchiveDir + "/.gitkeep"}
	if _, err := Git(root, "", append([]string{"add", "--"}, paths...)...); err != nil {
		return "", err
	}
	staged, err := Git(root, "", append([]string{"diff", "--cached", "--name-only", "--"}, paths...)...)
	if err != nil || staged == "" {
		return "", err
	}
	msg := "Update space scaffold to the current template\n\nActor: " + actor + "\n"
	if _, err := Git(root, msg, append([]string{"commit", "-q", "-F", "-", "--"}, paths...)...); err != nil {
		return "", err
	}
	return Git(root, "", "rev-parse", "--short", "HEAD")
}

// writeScaffold writes the scaffold files that are missing. With update, it
// also rewrites CLAUDE.md, appends the template's .gitignore lines that the
// existing file lacks, keeping the user's own lines, and adds a name to a
// config.toml without one, changing none of its values.
func writeScaffold(root string, update bool) error {
	files := map[string]string{
		filepath.Join(MarkerDir, "config.toml"): nameLine(DerivedName(root)) + configTemplate,
		filepath.Join(InboxDir, ".gitkeep"):     "",
		filepath.Join(ArchiveDir, ".gitkeep"):   "",
		".gitignore":                            gitignore,
		"CLAUDE.md":                             claudeMD,
	}
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if old, err := os.ReadFile(p); err == nil {
			switch {
			case !update:
				continue
			case rel == "CLAUDE.md":
			case rel == ".gitignore":
				content = mergeLines(string(old), gitignore)
			case rel == filepath.Join(MarkerDir, "config.toml"):
				var c Config
				md, err := toml.Decode(string(old), &c)
				if err != nil || md.IsDefined("name") {
					continue // a broken config is the user's to fix
				}
				content = nameLine(DerivedName(root)) + string(old)
			default:
				continue
			}
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// mergeLines appends to old each non-comment line of tmpl it lacks.
func mergeLines(old, tmpl string) string {
	have := map[string]bool{}
	for _, l := range strings.Split(old, "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var add []string
	for _, l := range strings.Split(tmpl, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") && !have[l] {
			add = append(add, l)
		}
	}
	if len(add) == 0 {
		return old
	}
	if old != "" && !strings.HasSuffix(old, "\n") {
		old += "\n"
	}
	return old + "# Added by docket init --force.\n" + strings.Join(add, "\n") + "\n"
}

// Init creates a space in dir: a git repo with .docket/, inbox/, _archive/,
// .gitignore and CLAUDE.md, then commits them. Files that exist are kept.
func Init(dir string, actor string) (string, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(root, MarkerDir)); err == nil {
		return "", fmt.Errorf("%s is already a docket space; docket init --force updates its CLAUDE.md and scaffold to the current template", root)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); errors.Is(err, fs.ErrNotExist) {
		if _, err := Git(root, "", "init", "-q"); err != nil {
			return "", err
		}
	}
	if err := writeScaffold(root, false); err != nil {
		return "", err
	}
	if _, err := Git(root, "", "add", "-A"); err != nil {
		return "", err
	}
	msg := "Create docket space\n\nActor: " + actor + "\n"
	if _, err := Git(root, msg, "commit", "-q", "-F", "-"); err != nil {
		return "", err
	}
	return root, nil
}
