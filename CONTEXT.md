# docket

A personal commitment tracker that combines GTD's workflow with PARA's structure, with Claude doing the clarifying and reviewing and the CLI keeping a full history.

## Structure (PARA)

**Container**:
An item that holds other items: an Area, Project or Resource.

**Area**:
An ongoing responsibility with a standard to keep and no end date (Home, Health, Work).
_Avoid_: Category, folder

**Project**:
An outcome that takes more than one action and has an end. May have a deadline. May sit under an Area.

**Resource**:
A topic of interest that holds Notes (Cooking, Tax).
_Avoid_: Reference folder

**Archived**:
The state of a Container that is finished or dormant. It stays where it is; nothing moves.
_Avoid_: Archive folder

## Items

**Item**:
Any record in docket: a Container or a Leaf. Has a stable ID.

**Leaf**:
An Action, Note or Decision. Has at most one parent Container.

**Action**:
A single physical, visible next step.
_Avoid_: Task, todo

**Note**:
Free-form markdown filed under a Container. A Note that replaces an earlier one supersedes it.
_Avoid_: Fact, reference

**Decision**:
A recorded choice with Context, Options, Why and Revisit when.

**Short ID**:
A random 4-character code (longer only if 4 gets crowded) assigned at creation and stored, so it never changes. Shown in every view.

**Body**:
An Item's markdown text. Stored in SQLite; mirrored to a read-only file.

**File reference**:
An absolute path in a Body, in backticks, to a file docket does not store (a scan, PDF or screenshot).
_Avoid_: Attachment

**Description**:
The part of a Body that says what a referenced file is: its date, who it involves and the facts someone would search for. Never the file's identifiers.
_Avoid_: Summary, transcript

**Unfiled file**:
A file in `file_search_dirs` that matches a `docket search` but that no Item's Body names.

## Workflow (GTD)

**Inbox**:
The bucket for captured Items not yet clarified.

**Capture**:
Putting anything into the Inbox without deciding what it is.

**Source**:
Where a capture came from: cwd, repo, branch, Claude session, URL or drop file (for a non-text drop file, its path under `drop_dir/.ingested/`).

**Clarify**:
Deciding what an Inbox Item is: trash, do now, Action, Waiting for, Project, Someday, Note or Decision.
_Avoid_: Process, triage

**Bucket**:
Where an Action sits in the workflow: inbox, active or someday.

**State**:
Whether an Item is open, done or canceled (or archived, for Containers).

**Start date**:
The date an Action becomes available. Before it, the Action is in Upcoming.
_Avoid_: When date, defer date, scheduled

**Deadline**:
The date an Action or Project must be finished.
_Avoid_: Due date

**Waiting for**:
An Action blocked on a named person (`waiting_on`).
_Avoid_: Delegated, blocked

**Someday**:
The Bucket for Items parked without commitment.
_Avoid_: Maybe, backlog

**Today**:
The derived view of open Actions whose Start date has arrived or whose Deadline is near.

**Anytime**:
The derived view of open, active Actions whose Start date has arrived.
_Avoid_: Next actions list

**Context tag**:
A tag starting with `@` (`@calls`, `@errands`) that says where an Action can be done.

**Repeat rule**:
`every N day|week|month|year`, anchored on schedule or on completion. Completing the Action creates the next instance.

**Review**:
The weekly pass over the ten review checks.
_Avoid_: Retro

## History

**Event**:
An append-only record of one change: `item.create`, `item.update`, `link.add` or `link.remove`, with actor, reason and batch.
_Avoid_: Audit entry, revision

**Actor**:
Who wrote an Event: `user`, `claude` or `system`.

**Batch**:
A group of Events applied together, such as one approved Claude proposal. The unit of undo.

**Proposal**:
A set of changes Claude shows for approval before applying them as a Batch.

**Supersedes**:
A Link from a newer Note or Decision to the one it replaces. The newest in a chain is current.

**Link**:
A typed edge between two Items: `supersedes`, `blocked_by` or `relates_to`.

**Context bundle**:
The output of `docket context <id>`: everything docket knows that bears on a decision about one Item.
_Avoid_: Summary
