// Package bundledfonts carries the font files mdtypst ships with the binary.
//
// It exists because a bundled font that only sits in the repository is not
// bundled in any useful sense: typst discovers fonts from the system and from
// directories given on `--font-path`, never from a Go module, so a user who
// installed mdtypst with `go install` or from a release archive has no copy of
// these files at all. `internal/fontcache` writes them out beside the template
// package and `internal/typstcli` points every typst invocation at them.
//
// LICENCE. These files are NOT under the MIT licence that covers the rest of
// mdtypst. Source Sans 3 is Copyright 2010-2022 Adobe, under the SIL Open Font
// License 1.1, whose text is embedded alongside the faces and travels with
// them wherever they are written. See NOTICE at the repository root for the
// attribution, the upstream release, and the digest of every file here.
package bundledfonts

import "embed"

// FS holds the bundled faces and the licence that must travel with them.
//
// LICENSE.md is embedded deliberately, not as documentation: the OFL requires
// the licence to accompany the fonts, and fontcache writes the whole of this
// FS out together so the installed copy is as compliant as the repository one.
//
//go:embed source-sans-3/SourceSans3-Regular.otf source-sans-3/SourceSans3-Semibold.otf source-sans-3/LICENSE.md
var FS embed.FS
