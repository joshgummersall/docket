# A docket space is a git folder of markdown

Claude drives docket for the user almost entirely; the CLI exists for Claude to use on the user's behalf. So docket keeps only what adds value over Claude working on plain files: the structure of areas, projects and actions, date logic Claude gets wrong by reading, rules Claude might forget, and checks. Everything else is files Claude reads and writes with its own tools.

The space exists so Claude can act as the user's chief of staff. Its structure serves Claude, not human browsing: when a choice trades Claude's effectiveness against how the folder looks to a person, favor Claude.

Supersedes every earlier ADR (0001 to 0009), since deleted from the repo; `git log --diff-filter=D -- docs/adr` finds them. ADR 0012 revises it: two more commands, `start` and `handoff`, and `init --force` to update an existing space's scaffold. ADR 0013 moves the skills from a Claude Code plugin into each space.

## A space is a folder

`docket init <dir>` creates a space: a folder holding a git repo, a `.docket/` marker, `inbox/`, `_archive/` and a `.gitignore`. A user may have many spaces, and a space may live in iCloud Drive. Commands find the space by walking up from the working directory to `.docket/`, as git finds `.git`, or from `-C <path>`. There is no default space and no XDG location.

One device writes a given space (not one instance per machine). That makes a `.git` folder inside iCloud safe: iCloud is backup and read access, never a second writer. A phone may only add new files to `inbox/`.

## Files are the truth

Areas, projects, actions and decisions are markdown files with YAML frontmatter; frontmatter holds every structured field. One file per action. A project is a folder with `project.md`; an area is a folder with `area.md`. A project folder holds its action files and any reference files (notes, PDFs, screenshots).

docket tracks only files whose frontmatter has `kind:` (`area`, `project`, `action`, `decision`). A decision's `revisit:` date surfaces it like a start date. Every other file is plain content docket ignores, except that `commit` checks its links. Resources are plain folders; notes are plain markdown. The field names are recorded under "Fields" below.

Each tracked file has a short `id:` that `commit` assigns. Links are written `[k3f9]` and resolve by ID wherever the file moves.

Finished or canceled actions move to `_archive/` inside their project; a closed project's folder moves to the top-level `_archive/`.

Any SQLite or other index is a disposable cache, ignored by git and rebuilt from the files.

### Fields

Frontmatter is flat: every value is a plain value or a list of plain values.

| Field | Kinds | Values |
|---|---|---|
| `kind` | all | `area`, `project`, `action`, `decision` |
| `id` | all | assigned by `commit`: 4 Crockford base32 characters (longer only if 4 gets crowded), at least one digit and one letter, so `[2024]` and `[test]` in prose never read as links |
| `tags` | all | a list; context tags start with `@` and must be quoted (`["@calls"]`) to stay valid YAML |
| `state` | project, action, decision | `active` (the default when absent), `someday`, `done`, `canceled`. `done` and `canceled` are valid only under `_archive/`, so a direct edit cannot skip what `done` does |
| `start` | action | `YYYY-MM-DD`; hidden until then; not after `deadline` |
| `deadline` | project, action | `YYYY-MM-DD` |
| `revisit` | decision | `YYYY-MM-DD` |
| `waiting_on` | action | the person |
| `waiting_since` | action | `commit` fills it with the day `waiting_on` first appears and removes it when `waiting_on` goes |
| `repeat` | action | `every [N] day\|week\|month\|year [from schedule\|completion]` |
| `completed` | project, action, decision | set by `done` and `cancel` |
| `deferred` | action, decision | the defer count, kept by `defer` |

Any other field is an error, so a typo (`deadine:`) cannot silently drop a date. The title is the file name, or the folder name for `area.md` and `project.md`. A project may not sit inside another project, nor an area inside an area or project. An action or decision closed by `done` or `cancel` moves to `_archive/` in its own folder (for one in a project, that is the project's `_archive/`); a name already taken there gets the ID appended.

Links are `[k3f9]` outside code. `commit` refuses a link that matches no ID; write a bracketed word that is not a link in backticks.

Settings for the review (deadline window, stale project days, waiting days, chronic defer count) live in `.docket/config.toml`, which `init` writes with the defaults; since ADR 0012 it also holds the space's `name`, for Claude session names.

## History is git

Every change is a git commit whose message carries the actor (user or claude) and the reason. Undo is `git revert`; history is `git log`. git ignores PDFs and images (`.gitignore`): iCloud backs them up, and git keeps only text.

The message is the reason, a blank line, then an `Actor: user` or `Actor: claude` trailer (`git log --format='%(trailers:key=Actor)'`). The `.gitignore` that `init` writes lists `.DS_Store`, iCloud placeholders (`*.icloud`), PDFs, images (png, jpg, jpeg, heic, heif, gif, webp, tif, tiff, bmp, svg), audio and video (mov, mp4, m4a, mp3, wav), zip archives and office files (doc, docx, xls, xlsx, ppt, pptx, pages, numbers, key), with upper-case variants of the common camera and scan extensions. The secret check reads only the lines a commit adds, so text committed once with `--force` is not refused again.

## Claude edits files; the CLI keeps rules and dates

Claude creates, edits, renames and moves files directly, then runs `docket commit "<reason>"`, which assigns missing IDs, validates frontmatter, dates and links, refuses text that looks like a secret, and commits. State changes that carry rules go through commands: `done` and `cancel` (archive the file; a repeating action spawns its next occurrence) and `defer` (counts deferrals for review).

Commands: `init`, `commit`, `today`, `upcoming`, `waiting`, `review`, `done`, `cancel`, `defer`, and since ADR 0012 `start` and `handoff`. There are no generated views: queries run on demand.

`today` ends with an Anytime section (active actions with no start date, not waiting), since no other command lists them. `done`, `cancel` and `defer` refuse to run on an invalid space, then commit everything pending, as `commit` does. `cancel` and `done` refuse a project that still holds open items unless `--force`, and refuse areas: an area has no end, so retiring one is moving its folder into `_archive/` by hand.

## The space's CLAUDE.md

`init` writes a `CLAUDE.md` at the space root: Claude's operating manual, read at the start of every session in the space. It is short and covers the role (chief of staff), the authority rule below, how to file items and use the commands, committing with a reason, emptying `inbox/` at session start, and the plain-file context folders Claude reads when relevant: `people/<name>.md` for the people the user deals with and `about-me.md` for how the user works. After `init` it is the user's to edit; `init` never overwrites an existing one (ADR 0012: except `init --force` on an existing space, which rewrites it and keeps the old one in git history).

## Inbox and capture

`inbox/` is a plain folder with no docket code: a phone shortcut, Mail or Finder may drop any file there, and Claude files its contents when asked or at the start of a session. Within a session, capture files directly: Claude decides the title, project and dates on the spot and asks only when it cannot tell.

## Authority

Claude makes routine changes directly: filing, titles, tags, dates the user stated, marking done what the user said is done. It asks first on judgment calls: dropping or canceling a commitment, setting a deadline the user did not state, creating an area, deleting files. git makes every change reversible, and each commit says why.

Claude asks one question per message, and shows with it the facts that bear on the answer (the item's file, its folder, linked items, `git log`) and its recommendation. Being asked many questions at once is the friction the user most wants to avoid.

A note that describes a reference file (a scan, a PDF) says what it is, its date, who it involves and the facts someone would search for, but never copies its identifiers (SSNs, account, policy or tax ID numbers); it says where they are instead ("SSN on page 1"). `commit` refuses SSN-shaped numbers as a backstop; it cannot recognize the others, so the skills carry this rule.

## Migration

No importer. Once the new CLI exists, Claude moves the user's items from the old database by hand, keeping their IDs, and copies referenced files into the space.

## Considered options

- **SQLite as the source of truth in the space.** Rejected: a live database is several files that iCloud syncs out of order.
- **A log file instead of git.** Rejected: git already gives diffs, revert and history, and one writer per space makes it safe in iCloud.
- **One file per project with an inline task list.** Rejected: actions need their own frontmatter, bodies and paths.
- **Path or wiki-link identity.** Rejected: direct edits make moves and renames common; IDs survive them.
- **Keeping every CLI write command.** Rejected: Claude edits text well; commands remain only where a rule or date logic lives.
- **A default space for commands run outside one.** Rejected: most sessions start in the space; `-C` covers the rest without config.
