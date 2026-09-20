// Package fontcache writes the bundled fonts somewhere typst can find them.
//
// **The defect this closes.** mdtypst's default template leads its two sans
// roles with Source Sans 3 because typst embeds no proportional sans at all,
// and it bundles that family so the one face a user may have to install travels
// with the tool. But typst discovers fonts from the system and from
// `--font-path`, never from a Go binary — so before this package existed,
// `mdtypst compile examples/report.md` on a stock machine printed
// `no installed font for: heading-font, title-font` while the font files sat
// inside the very binary that printed it. A bundled font the tool never finds
// is not a bundled font; it is a claim in a README.
//
// The shape is deliberately the same as internal/pkgcache: content-compare,
// write through a temp file and a rename, leave unknown files alone. The two
// solve the same problem for different payloads, and a reader who has
// understood one has understood both.
package fontcache

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	bundledfonts "github.com/phren0logy/mdtypst/fonts"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// DirEnv overrides where the bundled fonts are written and read from.
//
// A real seam rather than test scaffolding: an operator packaging mdtypst into
// an image with a read-only home needs somewhere else to put them, and a test
// needs a directory it can throw away. Both get the same knob.
const DirEnv = "MDTYPST_FONT_DIR"

// Dir is where the bundled fonts live once installed.
//
// Beside the typst package directory rather than inside it: the package
// directory is versioned, so fonts written there would be copied again on every
// template version bump, and typst treats that tree as packages rather than as
// a font path in any case.
func Dir() string {
	if d := os.Getenv(DirEnv); d != "" {
		return d
	}
	return filepath.Join(pkgcache.DataDir(), "mdtypst", "fonts")
}

// Result reports what Ensure found and whether it wrote.
type Result struct {
	Dir   string
	Wrote bool
	// Files is the number of bundled files, licence included.
	Files int
}

// bundle flattens the embedded tree into name → bytes.
//
// The licence is in here with the faces on purpose. The OFL requires it to
// accompany the fonts, and an installer that wrote two .otf files and left the
// licence behind in the binary would be distributing them without their terms.
func bundle() (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(bundledfonts.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, readErr := bundledfonts.FS.ReadFile(p)
		if readErr != nil {
			return readErr
		}
		files[filepath.Base(p)] = b
		return nil
	})
	return files, err
}

func sortedNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Ensure writes the bundled fonts into Dir(), refreshing any file whose bytes
// differ from what this binary carries.
//
// It never returns an error that should stop a compile. A user without a
// writable data directory still gets a document — the fonts simply fall through
// to whatever the system has, which is the same outcome as not bundling them,
// and the caller reports the failure rather than refusing the run.
func Ensure() (Result, error) {
	files, err := bundle()
	if err != nil {
		return Result{}, err
	}
	dir := Dir()
	res := Result{Dir: dir, Files: len(files)}

	if !stale(dir, files) {
		return res, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}
	for _, n := range sortedNames(files) {
		if err := writeFile(filepath.Join(dir, n), files[n]); err != nil {
			return res, err
		}
	}
	res.Wrote = true
	return res, nil
}

// Installed reports whether every bundled file is present with identical bytes.
// It is what tells a caller whether `--font-path` is worth passing.
func Installed() bool {
	files, err := bundle()
	if err != nil {
		return false
	}
	return !stale(Dir(), files)
}

func stale(dir string, files map[string][]byte) bool {
	for _, n := range sortedNames(files) {
		got, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil || !bytes.Equal(got, files[n]) {
			return true
		}
	}
	return false
}

// writeFile writes through a sibling temp file and a rename, so a refresh never
// truncates a file a running `typst watch` has mapped, and never writes through
// a symlink someone left in that directory.
func writeFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".mdtypst-font-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	return os.Rename(name, path)
}
