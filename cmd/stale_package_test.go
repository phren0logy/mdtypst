package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

// TestCompileRefusesAStaleTemplatePackage is LCA-1793's repro, preserved.
//
// The package directory the generated driver will import from holds an OLDER
// template — bundled file names, content this build does not carry, a manifest
// declaring an earlier version — and cannot be rewritten. That is what a
// machine looks like after one upgrade it could not apply.
//
// MEASURED 2026-09-20 (Linux, typst 0.15.1 (9dfd3a08), this repo at a9a1ed8
// plus the read-only staging below): before `pkgcache.Require`,
// `mdtypst compile probe.md probe.pdf` printed `✗ template package: open …:
// permission denied` on stderr, WROTE THE PDF, and exited 0. The document's
// signature block and appendix came from the stale template, and nothing that
// anyone reads said so.
//
// Gated on typst, because the fixture is staged to COMPILE: without the guard
// this run produces a PDF and exits 0, and the `os.Stat(out)` assertion below
// is the one that catches it. On a machine without typst there would be no PDF
// either way, so the spec would be green against a build with no guard at all —
// the shape of passing test this repo has been burned by. `Require` itself is
// covered unconditionally by internal/pkgcache's own specs.
func TestCompileRefusesAStaleTemplatePackage(t *testing.T) {
	requireTypst(t)
	dir := stageUnwritableStalePackage(t)

	tmp := t.TempDir()
	md := filepath.Join(tmp, "probe.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"probe\"\n---\n\nprobe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "probe.pdf")

	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	err := c.Execute()

	if err == nil {
		t.Fatal("compile: want a refusal under a stale, unwritable template package, got nil")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Errorf("the refusal does not name the package directory %s: %v", dir, err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Errorf("a PDF was written at %s despite the refusal", out)
	}
	// The driver is not written either: it names the stale package on its
	// helper import line, and leaving one behind beside the expert's markdown
	// would be a file that says this run got further than it did.
	if _, statErr := os.Stat(filepath.Join(tmp, ".probe.mdtypst.typ")); statErr == nil {
		t.Errorf("a driver was written despite the refusal")
	}
}

// TestCompileStillWorksWithACurrentPackage is the other half: a guard that
// refused unconditionally would satisfy the spec above and stop every compile.
// It needs typst, because the only way to show the guard does not block a real
// run is to complete one.
func TestCompileStillWorksWithACurrentPackage(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())

	tmp := t.TempDir()
	md := filepath.Join(tmp, "probe.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"probe\"\n---\n\nprobe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(tmp, "probe.pdf")

	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	// Note what this proves beyond "it compiles": the package root is empty at
	// the start, so Require installed it on the way through.
	if err := c.Execute(); err != nil {
		t.Fatalf("compile under a package Require had to install: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected a non-empty PDF: %v", err)
	}
}

// stageUnwritableStalePackage installs this build's own package, edits it into
// a different template, and takes away the write bit.
//
// Install-then-tamper rather than hand-written junk, and deliberately so: the
// planted copy has to be one typst can COMPILE, or the defect under test does
// not reproduce. A stale package that fails to compile is loud all by itself —
// typst says so and no PDF appears. The failure LCA-1793 is about is a stale
// package that compiles perfectly into a document set by a template nobody
// chose, at exit 0. The body-font edit below is that: the same API, a different
// document. The manifest version is left alone for the same reason, since typst
// refuses a local package whose declared version disagrees with the import
// (MEASURED 2026-09-20: "package manifest contains mismatched version").
//
// Skips rather than passes when the mode bits do not take — as root, or on a
// filesystem that ignores them — because there the install simply succeeds and
// the spec would be green without having tested anything.
func stageUnwritableStalePackage(t *testing.T) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(data, "local", "mdtypst", templateref.Version)

	lib := filepath.Join(dir, "lib.typ")
	fresh, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	stale := bodyFontRe.ReplaceAllString(string(fresh), `#let body-font = ("Libertinus Serif")`)
	if stale == string(fresh) {
		t.Fatal("could not build a compilable stale lib.typ: the body-font binding this test edits has moved")
	}
	if err := os.WriteFile(lib, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := os.WriteFile(filepath.Join(dir, ".probe"), []byte("x"), 0o644); err == nil {
		_ = os.Remove(filepath.Join(dir, ".probe"))
		t.Skip("the read-only chmod did not take (running as root, or a filesystem that ignores mode bits), so the package would simply be repaired")
	}
	return dir
}

var bodyFontRe = regexp.MustCompile(`(?m)^#let body-font = .*$`)
