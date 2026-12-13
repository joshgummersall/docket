# Skills ask one question at a time, with a context bundle

**Note (ADR 0011):** `docket context` no longer exists. Until this ADR is revisited, Claude gathers the context itself: the item's file, its project folder, linked items and `git log` on the file.

Every docket skill asks the user at most one question per message and attaches the output of `docket context <id>`: parent chain, the project's recent events, current Notes and Decisions, related Items by FTS, the Item's own history, its capture Source, and other Waiting fors on the same person. `/clarify` first asks for one approval of everything Claude is confident about, then asks about the rest one item at a time. The user's answers are recorded as event reasons, so the next bundle includes them.

Being asked many questions at once is the main friction the user wants to avoid, and decisions are only as good as the context shown with them.
