# Files are found by descriptions Claude writes, with Spotlight as fallback

**Status: superseded by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md).**

Scans, PDFs and screenshots matter to docket as much as typed notes, but docket does not store or parse them. A file stays where it lives; an Item refers to it by absolute path in its body, written in backticks (`` `~/Documents/Tax/2025 W-2.pdf` ``) so a path with spaces stays whole. What makes the file findable is a Description in that body: what the file is, its date, who it involves and the facts someone would search for. When Claude clarifies an Item that refers to a file, it reads the file (Claude reads PDFs and images directly) and proposes that Description. FTS indexes it like any body.

Four changes follow:

1. **The drop folder takes any file.** A text file (`.txt`, `.md` or no extension) still becomes an Item from its text. Any other file (PDF, image) becomes an inbox Item titled with its file name. The file moves to `drop_dir/.ingested/` as today, and its absolute path there is recorded as the capture Source's file and written in the body.
2. **Clarify describes files.** For an Item whose body or Source names a file, the clarify skill has Claude read it and propose the Description as a body change in the clarify proposal. Writing a body is a proposal under ADR 0003, so the user approves it with the rest of the batch. The Description keeps the path line and never copies identifiers (SSNs, account and policy numbers, tax IDs); it says where they are instead ("SSN on page 1"). docket's secret check refuses SSN-shaped numbers as a backstop, but it cannot recognize account numbers, so the skill carries this rule.
3. **Search falls back to Spotlight.** `docket search` also runs `mdfind -onlyin <dir> <words>` over the folders in `file_search_dirs` (config, empty by default) and lists matching files that no Item body mentions, by absolute or `~/` path, under "Unfiled files". With an empty setting or no `mdfind`, this section is skipped silently; if `mdfind` fails, docket warns on stderr and still prints the Item results.
4. **Review flags missing files.** `docket review` gains a tenth check: absolute paths in open Items' bodies that no longer exist. A path counts if it is in backticks or is a bare word starting with `/` or `~/`.

This revises ADR 0005 only in that docket now reads outside itself at search and review time (`mdfind`, and a stat of each path); it still stores no file content and adds no link type for paths.

## Considered options

- **docket extracts text itself (pdftotext, OCR) into FTS.** Rejected: a new dependency, poor on scans and screenshots, and it copies raw form text, including identifiers, into the database.
- **A structured file field or link type on Items.** Deferred: one Note may cite many files (the 2025 tax file list cites 22). Paths in bodies plus the review check cover moved files; add a field if that proves too loose.
- **Spotlight only, no Descriptions.** Rejected: Spotlight finds words in a file, not what the file is for or which Project it belongs to, and it is opaque to Claude's context bundles.
- **Claude writes the Description directly, without a proposal.** Rejected: it changes an existing Item's body, which ADR 0003 keeps behind approval, and a misread scan could put a wrong fact in the permanent history.

## Consequences

Spotlight's indexing of these PDFs was tested on 2026-12-13 (`mdfind` found text inside scanned tax letters and vet records); its OCR of screenshots and photos was not tested. Unfiled files match on the path string, so a body that names a file by a different path (a symlink, `/private/var` for `/var`) does not hide it. The review check can flag a bare word that only looks like a path (`/r/golang`); backticks avoid both problems.
