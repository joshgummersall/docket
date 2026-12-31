# docket

A personal commitment tracker that combines GTD's workflow with PARA's structure. Claude works in a space of markdown files as the user's chief of staff; the CLI keeps the rules, the dates and the checks, and git keeps the history.

## Space

**Space**:
A git folder of markdown files marked by `.docket/`, made by `docket init`. Commands find it by walking up from the working directory, or from `-C <path>`. One device writes a given space.

**Docket skill**:
An agent skill that `docket init` writes to the Space's `.claude/skills/` and commits: `docket` (Chief's rules) and the workflows (`/interview`, `/clarify`, `/review`), each a folder named after it. `docket upgrade` refreshes them.
_Avoid_: Plugin

**Upgrade**:
Bringing a Space up to the installed docket with `docket upgrade`, which prints the changelog for the versions the Space skipped. `.docket/version` holds the version that last did it. Installing a new docket is a separate step.
_Avoid_: Update, refresh

**Tracked file**:
A markdown file whose frontmatter has `kind:`. Every other file is plain content docket ignores, except for link checks.

**Inbox**:
The `Inbox/` folder. Anything may drop a file there (a phone shortcut, Mail, Finder); the agent files its contents.

**Archive**:
An `_archive/` folder. Closed actions and decisions move to the one in their own folder; a closed project's folder moves to the top-level one. Nothing under `_archive/` shows in lists.
_Avoid_: Archived state

## Structure (PARA)

**Container**:
An Area or Project: a folder holding a marker file.

**Area**:
An ongoing responsibility with a standard to keep and no end date (Home, Health, Work). A folder with `area.md`.
_Avoid_: Category

**Project**:
An outcome that takes more than one action and has an end. May have a deadline. A folder with `project.md`, usually inside an Area.

**Resource**:
A topic of interest that is not a commitment (Cooking, Tax): a plain folder `Resources/<topic>/` of notes and files. Reference material for one Area or Project sits in that folder instead.
_Avoid_: Reference folder

## Items

**Item**:
A tracked file: an Area, Project, Action or Decision. Its title is its file name, or its folder name for `area.md` and `project.md`.

**ID**:
A short random code (`k3f9`) that `docket commit` writes into an Item's frontmatter. It never changes, so links survive moves and renames.
_Avoid_: Short ID

**Link**:
An ID in brackets, `[k3f9]`, anywhere in markdown. `docket commit` refuses one that matches no Item.

**Action**:
A single physical, visible next step. One file each.
_Avoid_: Task, todo

**Decision**:
A recorded choice with Context, Options, Why and Revisit when, and Who decides when someone other than the user does. A newer decision on the same question links to the one it replaces, which is canceled.

**Note**:
A plain markdown file in a Project, Area or Resource. A changing claim about the world is a Note, edited in place; git keeps its history.
_Avoid_: Fact

**Reference file**:
A PDF, scan or screenshot kept beside the Items it concerns. git ignores it; iCloud backs it up.
_Avoid_: Attachment

**Description**:
A Note's text that says what a Reference file is: its date, who it involves and the facts someone would search for. Never the file's identifiers.
_Avoid_: Summary, transcript

**Context file**:
A plain file the agent reads when it bears on a task: a Person file, or `about-me.md` about how the user works.

**Person file**:
A plain file `People/<name>.md`: who someone is to the user, how to reach them, what they decide, what they prefer, and dated notes. Its name is how every item names that person, `waiting_on` included. Not a tracked file.
_Avoid_: Contact

**Space rules**:
`.docket/space.md`: rules, tools and skills particular to that Space, which Chief adds to when the user sets one. `AGENTS.md`, which every session loads, imports it; `docket upgrade` rewrites `AGENTS.md` and never changes it.
_Avoid_: Local rules, project-local memory

**Prune**:
Checking the user's own rules (the Space rules, Scout's sources, `about-me.md`, their skills) for lines that are stale, repeated, contradictory or in the wrong file, with `/prune`. Chief asks about each finding and never rewords a rule to shorten it.
_Avoid_: Tune, optimize

**Scout**:
A persistent agent session, `docket:<name>:scout`, started by `docket scout`. It wakes when a Source is due, picks out Findings and messages Chief. It only reads, and so does a subagent it gives a big read to; in the Space it writes only `.docket/scout/`, which git ignores.
_Avoid_: Watcher, poller

**Source**:
A stream Scout reads (a Slack channel, Gmail, Jira, a local folder), described with its criteria in plain words in `.docket/scout.md`. A **recipe** in `.claude/skills/scout/sources/` guides Chief in adding a common Source; it is not a Source itself. A query or script that reads a Source is in `.docket/sources/<source>.sh`, and `.docket/scout.md` holds only the command. A Source that returns a lot however it is asked may name an agent of its own, `.claude/agents/scout-<source>.md`, which makes its reads.

**Finding**:
Something in a Source that the user must do, decide, answer or know soon, with its link and its reason. Scout messages Chief an urgent one at once and queues the rest as files in `.docket/scout/findings/`, which Chief sorts at a break in the user's work. Chief files it, raises it, or puts it in the Inbox.

## Workflow (GTD)

**Capture**:
Writing a new Item where it belongs, or a file into `Inbox/` when there is no time to decide.

**Interview**:
How a new Space gets its first Items: `/interview` asks for a Brain dump, proposes Areas and Items from it, and files them on the user's yes. Run again later, it probes for what the Space lacks, from what it holds. Chief starts it in place of the agenda when the Space has no Items.
_Avoid_: Onboarding, setup wizard

**Brain dump**:
Everything on the user's mind, unsorted, in their words: `Inbox/Brain dump.md`, one line per thing. A line leaves the file when it is filed.

**Clarify**:
Deciding what an inbox file is: trash, do now, Action, Waiting for, Project, Someday, Note or Decision.
_Avoid_: Process, triage

**State**:
`active` (the default), `someday`, `done` or `canceled`. Areas have none.

**Someday**:
The State for Items parked without commitment.
_Avoid_: Maybe, backlog

**Start date**:
The date an Action becomes available (`start:`). Before it, the Action is in Upcoming.
_Avoid_: When date, defer date

**Deadline**:
The date an Action or Project must be finished (`deadline:`): one the user states or an outside one (a bill's payment date, an appointment), never one the agent invents.
_Avoid_: Due date

**Revisit date**:
The date a Decision comes back up (`revisit:`). It surfaces the Decision like a Start date.

**Waiting for**:
An Action blocked on a named person, a delegate, or another Item (`waiting_on: [m9eg]`). Closing that Item with `done` or `cancel` clears `waiting_on`, and the Action becomes a next action.
_Avoid_: Delegated, blocked

**Defer**:
Moving a Start or Revisit date later with `docket defer`, which counts it. The review flags Items deferred too often.

**Today**:
Deadlines near, Actions whose Start date has arrived, and Decisions due for revisit.

**Anytime**:
Active Actions with no Start date that wait on no one. The last section of `docket today`.
_Avoid_: Next actions list

**Context tag**:
A tag starting with `@` (`@calls`, `@errands`) that says where an Action can be done.

**Repeat rule**:
`every N day|week|month|year`, anchored on schedule or on completion. `docket done` writes the next occurrence.

**Review**:
A pass over the nine review checks, whenever the user wants one. The agenda and Scout suggest one when `review_days` in `.docket/config.toml` (else `review:` in `.docket/scout.md`; 14 days by default) has passed since the last, whose date is in `.docket/review/last-review`. Each finding is a Card on the keyboard page; the user's rules and overrides are in `.docket/review/judgment.md`.
_Avoid_: Weekly review, retro

**Card**:
One decision on the keyboard page that `docket cards` serves: the item, Chief's suggested move, the context to decide and the moves on offer (some take a date or text). `/review` and `/triage` both write cards; Chief applies the answers after the last one. A card of kind `note` names no item (a proposed rule, a compaction). Every card also offers Discuss.
_Avoid_: Question, prompt

**Override**:
An answer to a Card that differs from Chief's suggested move or text. Logged in the skill's `judgment.md`.

**Standing rule**:
A lesson from Cards that the user said yes to. One that sets only what a Card suggests, shows or drafts is under "Standing rules" in the skill's `judgment.md`; one about what to file or how to word an Item is a line in the Space rules, which every session loads. Chief names the rule when it uses it, and asks about it when the user goes against it.
_Avoid_: Preference, learning

**Triage**:
Going through many open Actions at once: Chief writes a card for each (its suggested move and the context to decide), `docket cards` serves them as a keyboard page and prints each answer, and Chief applies the answers after the last card. The moves are Keep, Done, Later (a deferral), Someday, Cancel and Discuss. The user's rules and overrides are in `.docket/triage/judgment.md`.
_Avoid_: Sorting, filtering

## Sessions

**Chief**:
The one agent session (today, Claude Code) at a time that works in a Space for the user, named `docket:<name>:chief` after the Space's `name` in `.docket/config.toml`, started by `docket chief`, fresh each day since the Space holds the state, and reopened by `docket chief --resume` after a crash. The only session that commits in the Space.
_Avoid_: Main thread

**Delegate**:
An agent session, `docket:<name>:delegate:<id>`, that works one Action's Brief and appends a Report. `docket delegate` makes the Action a Waiting for on it (`waiting_on: docket:home:delegate:x8w5`) and opens it, in the Space or, with `--in`, in a git worktree of the repo whose code the Brief changes. A delegate never commits in the Space; in that worktree it commits, and pushes only on the user's word in its own session.
_Avoid_: Handoff, helper

**Brief**:
A delegated Action's body: the goal, context, what is settled and what done looks like. Only the Report is added to it.

**Delegate rules**:
`.docket/delegate.md`: the rules every Delegate follows. The Delegate's first prompt names the file, the Brief and Chief. `docket upgrade` rewrites it; a Space's own rules go in the Space rules.
_Avoid_: Handoff rules

**Report**:
The `## Report` section a delegate appends to its Brief: what it did, where the work lives, what is open, the next steps it suggests, and the decisions the user must make. It is the signal that the work is back: `docket waiting` shows it, and Chief takes it up at a Break. An `Accepted by the user` line in it means the user accepts the outcome and Chief can close the Item.

**Break**:
The point between pieces of work with the user when Chief takes up Findings and Reports. A turn that ends waiting on the user is not one.
_Avoid_: Idle

## History

**Commit**:
One git commit of a change to the Space, made by `docket commit` or a state command, with a reason and an Actor.
_Avoid_: Event, batch

**Actor**:
Who made a Commit: `user` or `agent`, in the message's `Actor:` trailer. Commits before ADR 0016 say `claude`; `--actor claude` is still accepted and recorded as `agent`.

**Reason**:
Why a change was made: the Commit message. In the user's words when they gave one.
