package pkgcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"

	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/templates"
)

// manifest is the package file whose presence marks a version directory as
// installed, and the last file an install writes — see installOrder.
const manifest = "typst.toml"

// State is the state of the installed package as found on disk, before Ensure
// acts on it.
type State string

const (
	// StateCurrent — every bundled file is present with identical bytes.
	StateCurrent State = "current"
	// StateMissing — no package is installed for this version.
	StateMissing State = "missing"
	// StateStale — a package is installed, but at least one bundled file is
	// absent or differs from what this binary carries.
	StateStale State = "stale"
)

// Result reports what Ensure (or Inspect) found, and whether it wrote.
type Result struct {
	State   State  // the state found on disk before acting
	Wrote   bool   // whether the package was written (always false for Inspect)
	Dir     string // the version directory the package lives in
	Version string // the package version, i.e. templateref.Version
	Digest  string // content hash of the BUNDLED package this binary carries
}

// Summary is a one-line, human-readable account of the result. It distinguishes
// "installed" from "found current" on purpose: an install step that runs and
// does nothing is otherwise indistinguishable from one that installed, and this
// one used to report success either way.
func (r Result) Summary() string {
	ref := "@local/mdtypst:" + r.Version
	switch {
	case r.State == StateCurrent:
		return fmt.Sprintf("template package %s is current (%s)", ref, r.Dir)
	case r.State == StateMissing && r.Wrote:
		return fmt.Sprintf("installed template package %s (%s)", ref, r.Dir)
	case r.State == StateStale && r.Wrote:
		return fmt.Sprintf("refreshed stale template package %s — the installed copy did not match this mdtypst build (%s)", ref, r.Dir)
	case r.State == StateMissing:
		return fmt.Sprintf("template package %s is not installed (%s)", ref, r.Dir)
	default:
		return fmt.Sprintf("template package %s is stale — the installed copy does not match this mdtypst build (%s)", ref, r.Dir)
	}
}

// Dir returns the version directory the bundled package installs into.
func Dir() string {
	// TYPST_PACKAGE_PATH, when set, replaces Typst's default local-package
	// root on every platform ({path}/{namespace}/{name}/{version}); honoring
	// it keeps mdtypst and typst pointed at the same directory, and gives
	// tests an override that the typst subprocess also respects.
	if pp := os.Getenv("TYPST_PACKAGE_PATH"); pp != "" {
		return filepath.Join(pp, "local", "mdtypst", templateref.Version)
	}
	return filepath.Join(DataDir(), "typst", "packages", "local", "mdtypst", templateref.Version)
}

// DataDir returns the platform data directory in which the Typst CLI looks
// for local packages (it uses Rust's dirs::data_dir): on macOS that is
// ~/Library/Application Support — not the XDG path, which Typst ignores on
// macOS — and on Linux it is $XDG_DATA_HOME (default ~/.local/share).
//
// Exported because internal/fontcache writes the bundled fonts into the same
// per-user tree, and two copies of this platform rule would be two chances to
// get the macOS case wrong.
func DataDir() string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support")
	}
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return base
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

// bundle reads the embedded package into a name → content map. Keys are base
// names, because the installer flattens the embedded tree into the version
// directory. A collision is an error rather than a last-writer-wins overwrite:
// adding templates/sub/lib.typ would otherwise silently displace
// templates/lib.typ in both the digest and the install.
func bundle() (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(templates.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templates.FS.ReadFile(p)
		if err != nil {
			return err
		}
		name := filepath.Base(p)
		if _, dup := files[name]; dup {
			return fmt.Errorf("bundled template package has two files named %s (%s); the install flattens paths, so base names must be unique", name, p)
		}
		files[name] = b
		return nil
	})
	return files, err
}

// Digest is a content hash over the whole bundled package — every file name,
// its length, and its bytes, in a fixed order. It is what makes staleness
// detectable without anyone having to remember a version bump.
func Digest() (string, error) {
	files, err := bundle()
	if err != nil {
		return "", err
	}
	return digest(files), nil
}

func digest(files map[string][]byte) string {
	h := sha256.New()
	for _, n := range sortedNames(files) {
		fmt.Fprintf(h, "%s\x00%d\x00", n, len(files[n]))
		h.Write(files[n])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func sortedNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// state compares the installed copy against the bundle, file by file. Files in
// the target directory that the bundle does not carry are ignored: they are not
// ours to delete, and an install that removed them would be destroying state it
// never created.
func state(target string, files map[string][]byte) (State, error) {
	if _, err := os.Stat(filepath.Join(target, manifest)); err != nil {
		if os.IsNotExist(err) {
			return StateMissing, nil
		}
		return "", err
	}
	for _, n := range sortedNames(files) {
		got, err := os.ReadFile(filepath.Join(target, n))
		if err != nil {
			if os.IsNotExist(err) {
				return StateStale, nil
			}
			return "", err
		}
		if !bytes.Equal(got, files[n]) {
			return StateStale, nil
		}
	}
	return StateCurrent, nil
}

func inspect() (Result, map[string][]byte, error) {
	files, err := bundle()
	if err != nil {
		return Result{}, nil, err
	}
	res := Result{Dir: Dir(), Version: templateref.Version, Digest: digest(files)}
	st, err := state(res.Dir, files)
	if err != nil {
		return res, files, err
	}
	res.State = st
	return res, files, nil
}

// Inspect reports the state of the installed package without writing anything.
func Inspect() (Result, error) {
	res, _, err := inspect()
	return res, err
}

// Ensure installs the embedded template package into the Typst local package
// directory for the current version, and refreshes it whenever the installed
// copy does not match the bundle byte for byte.
//
// The presence of the version directory is deliberately NOT the test. Keying on
// it means the package refreshes only when someone remembers to bump its
// version, and that discipline has already failed once here: appendix()'s
// keyword was renamed subtitle → title under an unchanged 0.1.0, so upgrading
// the binary kept a template it could no longer compile against — with an error
// ("unexpected argument: title") that names the generated driver, and neither
// the template nor the version.
//
// The consequence is that the installed package is a managed mirror of the
// running binary: hand edits to the installed files are reverted on the next
// run. Customize by copying the package elsewhere and pointing `template:` at
// the copy (TEMPLATE_GUIDE.md), not by editing it in place.
func Ensure() (Result, error) {
	res, files, err := inspect()
	if err != nil || res.State == StateCurrent {
		return res, err
	}
	if err := install(res.Dir, files); err != nil {
		return res, err
	}
	res.Wrote = true
	return res, nil
}

// Require is Ensure for a command that is about to COMPILE something: it
// returns an error when the installed package is not, after the attempt, the
// one this binary carries.
//
// Ensure's failure is survivable and Require's is not, and the difference is
// what the caller is about to do with the package. `mdtypst --version` and
// `mdtypst --help` do not need it installed, so main() warns and carries on. A
// compile does: the generated driver imports `signature-block`, `appendix` and `logo-width`
// from it, so the document is partly typeset by whatever is in that directory.
//
// MEASURED 2026-09-20 (Linux, this package's own version directory made
// read-only with its lib.typ edited to name a different body font): before this
// existed, `mdtypst compile probe.md probe.pdf` printed
// `✗ template package: open …: permission denied` on stderr, PRODUCED THE PDF,
// and exited 0. A warning on a stream nobody reads, attached to a document
// somebody signs, is not a refusal. The most likely cause is an unwritable
// package directory — a shared machine, a restrictive umask, or a directory
// some other tool created — and in every one of those the installed template is
// some other build's.
func Require() (Result, error) {
	res, err := Ensure()
	if err != nil {
		return res, fmt.Errorf("the @local/mdtypst template package at %s is not the one this mdtypst carries, and could not be replaced: %w\n\nThe generated driver imports signature-block, appendix and logo-width from that package, so compiling now would typeset part of the document with a template this build does not ship. Make the directory writable, or delete it so it can be reinstalled", res.Dir, err)
	}
	// Belt and braces: a write that reported success but left the directory
	// disagreeing with the bundle is a state no caller should compile under,
	// and re-reading it costs one hash of a few kilobytes.
	after, err := Inspect()
	if err != nil {
		return res, fmt.Errorf("the @local/mdtypst template package at %s could not be re-read after installing it: %w; refusing to compile against it", res.Dir, err)
	}
	if after.State != StateCurrent {
		return res, fmt.Errorf("the @local/mdtypst template package at %s is %s after installing it; refusing to compile against it", res.Dir, after.State)
	}
	return res, nil
}

func install(target string, files map[string][]byte) error {
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	for _, n := range installOrder(files) {
		if err := writeFile(filepath.Join(target, n), files[n]); err != nil {
			return err
		}
	}
	return nil
}

// installOrder writes the manifest last. On a FIRST install that is what makes
// an interruption safe: until typst.toml lands the directory reads as missing,
// so the next run installs rather than trusting a half-written package. On a
// refresh the manifest is already there and the ordering buys nothing — an
// interrupted refresh reads as stale instead, which the content comparison
// catches on the next run just the same.
func installOrder(files map[string][]byte) []string {
	var names []string
	for _, n := range sortedNames(files) {
		if n != manifest {
			names = append(names, n)
		}
	}
	if _, ok := files[manifest]; ok {
		names = append(names, manifest)
	}
	return names
}

// writeFile writes b to path through a sibling temp file and a rename, rather
// than truncating in place. Two reasons, both of which only became live once
// installs started rewriting existing files:
//
//   - os.WriteFile opens THROUGH a symlink. A symlink left in the package
//     directory would have had the bundled bytes written to whatever it points
//     at — outside the directory, and outside anything this installer created.
//     A rename replaces the directory entry instead.
//   - A truncate-then-write is observable half-done. `typst watch` and
//     `tinymist preview` hold long-lived readers on exactly these files while
//     another mdtypst invocation may refresh them. A rename is atomic, so a
//     reader sees either the old file or the new one.
func writeFile(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mdtypst-install-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name) // no-op once the rename below succeeds
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// CreateTemp makes the file 0600; package files are world-readable.
	if err := os.Chmod(name, 0o644); err != nil {
		return err
	}
	return os.Rename(name, path)
}
