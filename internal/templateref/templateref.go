package templateref

import (
	"os"
	"path/filepath"
	"strings"
)

const Version = "0.1.0"

type Ref struct {
	Import string // Typst import path for the driver's #import
	Root   string // typst --root directory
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
	if strings.HasPrefix(p, "~/") {
		if home, err := homeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	if !filepath.IsAbs(p) {
		return p // made absolute by caller via filepath.Abs against CWD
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
