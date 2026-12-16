// Package docket holds the changelog, which docket upgrade prints from.
package docket

import _ "embed"

// Changelog is CHANGELOG.md: one "## <version>" section per release, newest
// first, written for the space's Chief to act on (ADR 0029).
//
//go:embed CHANGELOG.md
var Changelog string
