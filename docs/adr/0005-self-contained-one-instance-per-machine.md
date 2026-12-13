# Self-contained, one instance per machine

**Status: revised by [ADR 0011](0011-a-space-is-a-git-folder-of-markdown.md)**: one writer per space, not one instance per machine; a space is found by walking up to `.docket/` or by `-C`, not by XDG directories.

docket does not link to or sync with outside knowledge bases (llmwiki or others); Resources hold their content as docket Notes. URLs and paths may appear as plain text in a body or a capture's source, but there is no link type for them. Each machine runs its own instance (personal on the personal laptop, work on the work laptop), located by XDG directories and overridable with `DOCKET_DATA_DIR`. Nothing in the core depends on iCloud: `drop_dir` and `backup_dir` are plain paths in `config.toml`.

Revised by ADR 0009: Items refer to outside files by path in their body, `docket search` also asks Spotlight (`mdfind`) about the folders in `file_search_dirs`, and `docket review` checks that referenced paths still exist. docket still stores no file content, and nothing in the core requires `mdfind`.
