package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

// requireTypst skips when typst is absent — except under MDTYPST_REQUIRE_TYPST,
// where it fails instead.
//
// Every font test in this file needs the real binary, so a CI job whose typst
// setup step silently failed would report a green run with zero coverage of
// the thing this suite exists to protect. CI sets the variable; a developer
// without typst still gets a skip.
func requireTypst(t *testing.T) {
	t.Helper()
	if typstcli.Available() {
		return
	}
	if os.Getenv("MDTYPST_REQUIRE_TYPST") != "" {
		t.Fatal("typst is not on PATH and MDTYPST_REQUIRE_TYPST is set: the toolchain setup did not run, so these tests would have been skipped silently")
	}
	t.Skip("typst not installed")
}

func TestCompileExampleProducesPDF(t *testing.T) {
	requireTypst(t)
	// Isolate the typst local package dir so Ensure + @local import resolve here.
	// TYPST_PACKAGE_PATH (not XDG_DATA_HOME) is used because the typst CLI
	// honors it on every platform, including macOS where XDG paths are ignored.
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	md := filepath.Join(wd, "..", "examples", "report.md")
	out := filepath.Join(t.TempDir(), "report.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected non-empty PDF: %v", err)
	}
}

// TestCompileCustomTemplateProducesPDF verifies that when a custom template is
// used (one that exports only `template`, not `signature-block` or `appendix`),
// compilation still succeeds because helpers are always pulled from the bundled
// @local/mdtypst package rather than from the custom template.
func TestCompileCustomTemplateProducesPDF(t *testing.T) {
	requireTypst(t)
	// Isolate the typst local package dir so Ensure + @local import resolve here.
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	// Write a minimal custom template that exports ONLY `template` (no helpers).
	tmp := t.TempDir()
	tplPath := filepath.Join(tmp, "mytpl.typ")
	tplContent := `#let template(..args, body) = { body }`
	if err := os.WriteFile(tplPath, []byte(tplContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// Write a tiny markdown file beside the template (with minimal frontmatter
	// so cmarker.render-with-metadata returns a dict, not none).
	mdPath := filepath.Join(tmp, "doc.md")
	mdContent := "---\ntitle: \"Test\"\n---\n\n# Hello\n\nThis is a test.\n"
	if err := os.WriteFile(mdPath, []byte(mdContent), 0o644); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "doc.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", mdPath, out, "-t", tplPath})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile with custom template failed: %v", err)
	}
	fi, err := os.Stat(out)
	if err != nil || fi.Size() == 0 {
		t.Fatalf("expected non-empty PDF from custom template: %v", err)
	}
}

// TestCompileRefreshesStaleTemplatePackage is the end-to-end regression test
// for a template that changed its API under an unchanged package version. The
// installed copy carries the pre-rename appendix() — appendix(subtitle: ...) —
// while the driver this binary generates passes title:, which is the exact
// shape that produced "unexpected argument: title" against a version directory
// that was present and correctly named.
//
// It used to assert that the compile FAILED, and that a separate Ensure() was
// needed before a second attempt succeeded. That is no longer the behaviour and
// the change is the point of LCA-1793: `compile` now calls pkgcache.Require, so
// the first compile repairs the package and produces the PDF. The assertion
// that carries the regression is the last one — the installed lib.typ is the
// bundled one afterwards — because a build that had quietly stopped refreshing
// would still produce a PDF here, just the wrong one.
func TestCompileRefreshesStaleTemplatePackage(t *testing.T) {
	requireTypst(t)
	pkgRoot := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", pkgRoot)
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	lib := filepath.Join(pkgRoot, "local", "mdtypst", templateref.Version, "lib.typ")
	fresh, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(fresh),
		`#let appendix(file-content, title: "Appendix", source: none, font: mono-font)`,
		`#let appendix(file-content, subtitle: "Sources of Information", source: none, font: mono-font)`, 1)
	if stale == string(fresh) {
		t.Fatal("could not build a stale lib.typ: the appendix signature this test edits has moved; update the replacement above")
	}
	if err := os.WriteFile(lib, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}

	// A document that reaches appendix(title: ...) — the driver only passes
	// title: when appendix-title is set, which is why the defect is invisible
	// to documents that take the default heading.
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "sources.txt"), []byte("record-one.pdf\nrecord-two.pdf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(tmp, "doc.md")
	body := "---\ntitle: \"Stale template\"\nappendix: \"sources.txt\"\nappendix-title: \"Appendix A: Records Reviewed\"\n---\n\n# Heading\n\nBody text.\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "doc.pdf")

	// Sanity: the fixture really is the shape that used to fail. If this stops
	// being true the test below would pass on a package that needed no repair.
	if !strings.Contains(stale, "subtitle: \"Sources of Information\"") {
		t.Fatal("the stale fixture no longer carries the pre-rename appendix signature")
	}

	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile did not repair the stale template package: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected a non-empty PDF from the repairing compile: %v", err)
	}

	// The repair, not merely the PDF: a compile that had somehow resolved the
	// document against the stale appendix() would also have written a file.
	after, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(fresh) {
		t.Error("the installed lib.typ was not restored to the bundled one by the compile")
	}
	res, err := pkgcache.Inspect()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != pkgcache.StateCurrent {
		t.Errorf("after the compile the package is %q, want %q", res.State, pkgcache.StateCurrent)
	}
}

// fontProbeTemplate asks for a font family that cannot exist on any machine, so
// the compile is guaranteed to fall through to whatever typst has embedded.
// That is precisely the failure this warning exists for: a downstream tool
// compiles a document it intends to sign, gets exit 0 and a valid PDF, and the
// PDF is in the wrong typeface. Before the fix, typst's warning was dropped on
// the floor and nothing anywhere said so.
//
// MEASURED (typst 0.15.1): `typst compile --diagnostic-format short` emits
// `<file>:<line>:<col>: warning: unknown font family: <family>` for each
// unresolvable entry and still exits 0.
const fontProbeFamily = "Mdtypst Nonexistent Probe Face"

const fontProbeTemplate = `#let template(..args, body) = {
  set text(font: ("` + fontProbeFamily + `",))
  body
}`

func TestCompileWarnsWhenARequestedFontIsMissing(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	tplPath := filepath.Join(tmp, "probe.typ")
	if err := os.WriteFile(tplPath, []byte(fontProbeTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(tmp, "doc.md")
	if err := os.WriteFile(mdPath, []byte("---\ntitle: \"Font probe\"\n---\n\n# Heading\n\nBody text.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "doc.pdf")

	var stderr bytes.Buffer
	c := NewRoot()
	c.SetErr(&stderr)
	c.SetArgs([]string{"compile", mdPath, out, "-t", tplPath})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile should still succeed (typst exits 0 on a font fallback): %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected a non-empty PDF: %v", err)
	}
	// typst lowercases the family name it echoes back, so compare that way.
	if got := strings.ToLower(stderr.String()); !strings.Contains(got, strings.ToLower(fontProbeFamily)) {
		t.Fatalf("stderr did not name the substituted font family.\nwant substring: %q\ngot: %q", fontProbeFamily, stderr.String())
	}
}

// --require-font is the surface for an unattended caller compiling against a
// template mdtypst does not know: a warning it may never read is no
// protection, an exit status is. The probe family cannot exist anywhere, so
// the gate must trip against the real typst.
func TestCompileRequireFontFailsOnRealTypst(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	tplPath := filepath.Join(tmp, "probe.typ")
	if err := os.WriteFile(tplPath, []byte(fontProbeTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(tmp, "doc.md")
	if err := os.WriteFile(mdPath, []byte("---\ntitle: \"Font probe\"\n---\n\n# Heading\n\nBody text.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "doc.pdf")

	var stderr bytes.Buffer
	c := NewRoot()
	c.SetErr(&stderr)
	c.SetArgs([]string{"compile", mdPath, out, "-t", tplPath, "--require-font", fontProbeFamily})
	err := c.Execute()
	if err == nil {
		t.Fatal("--require-font must fail when the named family was unavailable")
	}
	if !strings.Contains(err.Error(), fontProbeFamily) {
		t.Errorf("--require-font error should name the family; got %q", err)
	}
	// The rejected document must not be sitting at the caller's path.
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// The other half of the contract, against the real binary: a compile whose
// fonts all resolve must not invent a note, and neither gate may fail it.
func TestCompileGatesPassWhenEveryFamilyResolves(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	// No font is named at all, so the document uses typst's default family and
	// there is nothing to resolve or substitute.
	tplPath := filepath.Join(tmp, "plain.typ")
	if err := os.WriteFile(tplPath, []byte(`#let template(..args, body) = { body }`), 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(tmp, "doc.md")
	if err := os.WriteFile(mdPath, []byte("---\ntitle: \"Plain\"\n---\n\n# Heading\n\nBody text.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "doc.pdf")

	var stderr bytes.Buffer
	c := NewRoot()
	c.SetErr(&stderr)
	c.SetArgs([]string{"compile", mdPath, out, "-t", tplPath, "--require-font", "Equity OT A"})
	if err := c.Execute(); err != nil {
		t.Fatalf("no family was unresolved, so no gate may fail: %v\nstderr: %s", err, stderr.String())
	}
	if strings.Contains(stderr.String(), "fonts: typst did not find") {
		t.Errorf("unexpected substitution note: %q", stderr.String())
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected a non-empty PDF at the destination: %v", err)
	}
}
