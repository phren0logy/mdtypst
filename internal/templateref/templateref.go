package templateref

import (
	"os"
	"path/filepath"
	"strings"
)

// Version is the bundled Typst package's version. Bumping it here requires the
// same bump in templates/typst.toml (pkgcache.TestVersionDrift asserts it).
//
// 0.2.0 marked a breaking template API change that shipped under 0.1.0 by
// mistake: appendix()'s keyword was renamed subtitle → title. Package installs
// no longer depend on this constant moving (pkgcache compares content), but a
// user still running an older mdtypst that does key on it recovers from the
// bump alone.
//
// 0.3.0 is the generic template: the four font chains no longer lead with a
// commercial family, `subject` and `letterhead.services` are gone from the
// cover, `default-confidentiality` is no longer exported and the footer is
// silent unless a document asks for one, and signature-block/appendix carry
// generic defaults. A document or custom template can observe every one of
// those, which is what makes it a minor bump rather than a patch.
//
// 0.4.0 is the font cascade: every chain now runs system/stock-OS first and the
// open-source floor last, where 0.3.0 led with the floor. A document renders in
// a different typeface on any machine that has a stock OS sans or serif, which
// is observable and so a minor bump rather than a patch.
//
// 0.5.0 adds `font:` to appendix(), fed by the `appendix-font` frontmatter key.
// The default is unchanged, but a driver from this build passes an argument an
// older installed package would reject, so it is a minor bump.
//
// 0.6.0 adds `letterhead.logo-width` (default 100% of the letterhead column,
// the previous fixed width, so output is unchanged when it is not set) and
// exports `logo-width`, which the driver imports — an older installed package
// lacks it, so the driver would not compile against one.
//
// 0.7.0 adds the `fonts:` frontmatter key: a document puts its own families in
// front of any role's chain (body, heading, title, mono). Documents that do
// not set it render exactly as before; one that does would be silently
// ignored by an older installed package, so it is a minor bump.
const Version = "0.7.0"

type Ref struct {
	Import string // Typst import path for the driver's #import
	Root   string // typst --root directory
}

// IsBundled reports whether this ref points at the template package mdtypst
// ships. It matters to anything reasoning about the template's font chains:
// the role table in internal/fonts describes THIS template and nothing else,
// so a check built on it is only meaningful when IsBundled is true.
func (r Ref) IsBundled() bool {
	return r.Import == "@local/mdtypst:"+Version
}

// Resolve maps a template spec (flag/frontmatter/config value, possibly empty)
// plus the markdown's directory to a driver import path and a --root dir.
func Resolve(spec, mdDir string) (Ref, error) {
	mdDir = filepath.Clean(mdDir)
	switch {
	case spec == "":
		return Ref{Import: "@local/mdtypst:" + Version, Root: mdDir}, nil
	case strings.HasPrefix(spec, "@"):
		return Ref{Import: spec, Root: mdDir}, nil
	}
	// Local file path: import relative to the driver (which sits in mdDir),
	// with --root set to the common ancestor of mdDir and the template dir.
	abs, err := filepath.Abs(expandTilde(spec, mdDir))
	if err != nil {
		return Ref{}, err
	}
	tplDir := filepath.Dir(abs)
	root := commonAncestor(mdDir, tplDir)
	rel, err := filepath.Rel(mdDir, abs)
	if err != nil {
		return Ref{}, err
	}
	return Ref{Import: filepath.ToSlash(rel), Root: root}, nil
}

func expandTilde(p, _ string) string {
	return ExpandHome(p)
}

// ExpandHome expands a leading "~/" to the current user's home directory
// (via os.UserHomeDir). Any other path — absolute, relative, or a bare
// "~foo" naming another user's home, which this package makes no attempt to
// resolve — is returned unchanged. Exported so callers that need to expand
// a user-supplied path outside of template resolution (e.g. an output path
// on the command line, which the shell never gets a chance to expand
// because the caller must quote it) can reuse the same behavior rather than
// reimplementing it.
func ExpandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := homeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func homeDir() (string, error) {
	return os.UserHomeDir()
}

func commonAncestor(a, b string) string {
	as := strings.Split(filepath.Clean(a), string(filepath.Separator))
	bs := strings.Split(filepath.Clean(b), string(filepath.Separator))
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	i := 0
	for i < n && as[i] == bs[i] {
		i++
	}
	anc := strings.Join(as[:i], string(filepath.Separator))
	if anc == "" {
		return string(filepath.Separator)
	}
	return anc
}
