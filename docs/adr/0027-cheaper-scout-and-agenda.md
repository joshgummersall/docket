# Scout wakes only when a source is due, and upcoming looks 30 days ahead

Josh's feedback from a day at work: Scout woke every 3 minutes for a 5-minute source, ran about 15 passes, found nothing urgent and queued 6 findings that Chief reads only at breaks (2026-12-15). Every wake rereads the session's whole context, about 64k tokens before any source is read, so the number of wakes matters most. In Josh's personal space the agenda added about 30k tokens to Chief's context, and the largest part was `docket upcoming`: 17 KB, 74 dates, the last almost ten years away. Revises ADR 0011, ADR 0021 and ADR 0026; no new commands, kinds or fields.

## Decision

- **Scout wakes at the earliest `next:` among its sources**, 1 minute to 1 hour away, with a self-paced loop. This replaces a fixed wake at half the shortest interval, which often found nothing due.
- **No jitter.** Each `next:` counts from the start of the pass, so sources due together share one wake. ADR 0021 spread them apart by a tenth, which now would give each its own wake.
- **Quiet sources back off.** Three empty checks in a row double a source's interval and six double it again, never past 2 hours; a finding resets it. A source whose interval is 2 hours or longer does not back off, and `backoff: off` in `.docket/scout.md` stops it for one source or for all.
- **Scout reads less**: one command reads its state, sources are filtered in the call, and a thread is opened only when its first lines could be a finding.
- **The heartbeat gives `next wake`** instead of the wake interval. The agenda calls Scout down when that time passed more than 15 minutes ago.
- **`docket upcoming` lists the next 30 days**, then counts the later dates and names the first. `--all` lists every one.

## Consequences

- An urgent finding in a source that went quiet can wait up to four times its interval, at most 2 hours. `backoff: off` is for a source where that is too long.
- The agenda no longer names an area's next date when it is more than 30 days away.
- A space gets this with `docket init --force`. A Scout that was open keeps its old loop and heartbeat, which the agenda reports as down, until it restarts.
- An existing `.docket/scout.md` keeps its old explanation, since `init --force` never changes it.
- The saving is an estimate until Scout has run this way for some days.

## Considered options

- **A `docket scout check` that polls without a model.** Not now: we found no documented way for a script to call claude.ai connectors, so Slack, Gmail and Jira would each need a token of their own. ADR 0021's reasons against the command also stand. Local sources such as git could use it; look again if they still cost much.
- **Push instead of polling.** Rejected: it needs the same tokens and is a larger build.
- **A smaller model for Scout.** First put off, so that a change in the quality of findings had one clear cause; then adopted (see the revision).
- **Reread `scout.md` only when it changes.** Rejected: it is small, and it is read in the same command as the markers.
- **A horizon setting in `config.toml`.** Rejected: `--all` covers the exception.

## Revision: Scout's model is a setting (2026-12-15)

Josh asked that Scout's model be configurable, with Sonnet as the default. `docket start --scout` passes `--model` with `scout_model` from `.docket/config.toml`, `sonnet` when the key is missing and nothing when it is `""`, so Scout then uses the user's default model. It passes it on `--resume` too, so a changed setting applies at the next start. Chief's model stays the user's own.

A `--model` flag on `start` was not added: Chief opens Scout with a bare `docket start --scout`, so a flag would have to be remembered at each launch. If Scout misses findings it used to catch, try a larger model before changing the criteria.
