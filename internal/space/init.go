package space

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

1. Empty ` + "`inbox/`" + `: file each file as an action, decision or note where it belongs, or delete it if it is junk. Ask only about what you cannot tell.
2. Run ` + "`docket today`" + ` when the user asks what to do, and ` + "`docket review`" + ` for the weekly review.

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
`

// Init creates a space in dir: a git repo with .docket/, inbox/, _archive/,
// .gitignore and CLAUDE.md, then commits them. Files that exist are kept.
func Init(dir string, actor string) (string, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(root, MarkerDir)); err == nil {
		return "", fmt.Errorf("%s is already a docket space", root)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); errors.Is(err, fs.ErrNotExist) {
		if _, err := Git(root, "", "init", "-q"); err != nil {
			return "", err
		}
	}
	files := map[string]string{
		filepath.Join(MarkerDir, "config.toml"): configTemplate,
		filepath.Join(InboxDir, ".gitkeep"):     "",
		filepath.Join(ArchiveDir, ".gitkeep"):   "",
		".gitignore":                            gitignore,
		"CLAUDE.md":                             claudeMD,
	}
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return "", err
		}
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
