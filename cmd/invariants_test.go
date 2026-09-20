package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// The two invariants that make a user-supplied template and a user-supplied
// set of fonts first-class. Both were true when this file was written and
// neither had a test, which is the condition under which a property stops
// being true without anyone deciding to change it.

// INVARIANT 1: a missing font warns. It never fails a compile.
//
// The reasoning is not a preference about severity. mdtypst's font chains name
// faces that cannot all be installed at once — a Windows face and a macOS face
// in the same list — so SOMETHING is unavailable on every machine that ever
// runs it. A tool that refused a document on that basis would refuse every
// document, and a user who brings their own template and their own fonts would
// find that the tool would not render them. The refusal is opt-in, through
// --strict-fonts and --require-font, and belongs to a pipeline that has decided
// it wants one.
//
// Exercised across compile, watch and preview by their shared preflight, and
// asserted here on compile, which is the one that produces a PDF to check.
//
// The mutation this pins: make runFontPreflight return an error when a role
// resolved to nothing, and have the callers propagate it.
func TestAMissingFontWarnsAndNeverFailsACompile(t *testing.T) {
	// A machine with nothing the bundled template names, not even a fallback:
	// typst will substitute an embedded face for every role.
	fakeTypst{
		stderr: "doc.typ:1:16: warning: unknown font family: libertinus serif\n" +
			"doc.typ:1:16: warning: unknown font family: georgia\n" +
			"doc.typ:1:16: warning: unknown font family: times new roman\n" +
			"doc.typ:1:16: warning: unknown font family: source sans 3\n" +
			"doc.typ:1:16: warning: unknown font family: arial\n",
		fontList: []string{"Some Unrelated Face"},
	}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out)
	if err != nil {
		t.Fatalf("a missing font must never fail a compile; got: %v", err)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Fatalf("the PDF must still be delivered: %v", statErr)
	}
	// ...and it must be loud about it, or "warns" is indistinguishable from
	// "says nothing".
	if !strings.Contains(stderr, "no installed font for") {
		t.Errorf("a missing font must be reported on stderr; got %q", stderr)
	}
}

// The same invariant for a USER's template, which is where it matters most: a
// house template naming a family nobody has still compiles and still delivers.
func TestAMissingFontInAUserTemplateWarnsAndNeverFailsACompile(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: unknown font family: bodoni egyptian pro\n",
		fontList: []string{"Some Unrelated Face"},
	}.install(t)
	md, out := fixture(t)
	tpl := houseTemplate(t, filepath.Dir(md))

	stderr, err := runCompile(t, md, out, "-t", tpl)
	if err != nil {
		t.Fatalf("a missing font in a user template must never fail a compile; got: %v", err)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Fatalf("the PDF must still be delivered: %v", statErr)
	}
	if !strings.Contains(stderr, "no installed font for") {
		t.Errorf("a missing font must be reported on stderr; got %q", stderr)
	}
}

// A template mdtypst cannot read the fonts of is likewise a warning, not a
// failure. It is the most likely shape of a template someone else wrote.
func TestAnUnreadableTemplateChainWarnsAndNeverFailsACompile(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries}.install(t)
	md, out := fixture(t)
	tpl := filepath.Join(filepath.Dir(md), "plain.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stderr, err := runCompile(t, md, out, "-t", tpl)
	if err != nil {
		t.Fatalf("a template whose fonts could not be checked must still compile; got: %v", err)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Fatalf("the PDF must still be delivered: %v", statErr)
	}
	if !strings.Contains(stderr, "not checked") {
		t.Errorf("the run must say the typefaces were not checked; got %q", stderr)
	}
}

// INVARIANT 2: the template ABI. A user template need only export `template`.
//
// `signature-block` and `appendix` are supplied by the bundled @local/mdtypst
// package, which the generated driver imports SEPARATELY from the document's
// own template — so a house template gets the helpers for free and a document
// using one can still declare `signature:` and `appendix:` in its frontmatter.
// TEMPLATE_GUIDE.md states this as a promise to anyone writing a template, and
// the SiftSage forensic template depends on it.
//
// The mutation this pins: change driver.tmpl to import the helpers from
// `{{.Import}}` instead of from `@local/mdtypst:{{.HelperVersion}}`, and the
// compile fails with "unknown variable: signature-block" on a template that
// exports only `template`.
func TestAUserTemplateNeedOnlyExportTemplate(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	// Exports `template` and NOTHING else — no signature-block, no appendix,
	// no lib.typ beside it. This is the minimum the guide promises is enough.
	tpl := filepath.Join(dir, "minimal.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A document that reaches BOTH helpers, because a template exporting
	// neither is exactly where a driver importing them from the template
	// would break.
	if err := os.WriteFile(filepath.Join(dir, "sources.txt"),
		[]byte("record-one.pdf\nrecord-two.pdf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(dir, "doc.md")
	body := "---\n" +
		"title: \"ABI\"\n" +
		"appendix: \"sources.txt\"\n" +
		"appendix-title: \"Appendix A: Records\"\n" +
		"signature:\n" +
		"  name: \"A. Placeholder\"\n" +
		"  credentials:\n" +
		"    - \"Analyst\"\n" +
		"---\n\n# Heading\n\nBody text.\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "doc.pdf")

	if _, err := runCompile(t, md, out, "-t", tpl); err != nil {
		t.Fatalf("a template exporting only `template` must compile: the helpers come from the bundled package, not from the user's template. Got: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("no PDF was produced: %v", err)
	}
}

// The other half of the same ABI: the three spellings of a template spec that
// `-t`, frontmatter and the config file all feed into must keep resolving to
// the same three shapes. A house template pointed at by frontmatter is the
// path the SiftSage side uses, and it is not the one a `-t` test exercises.
func TestTemplateSpecResolvesFromFrontmatterAsWellAsTheFlag(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	tpl := filepath.Join(dir, "minimal.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md,
		[]byte("---\ntitle: \"ABI\"\ntemplate: ./minimal.typ\n---\n\n# Heading\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Driver-only: the assertion is about which template the driver names,
	// which is the contract, and it needs no compile.
	if _, err := runCompile(t, md); err != nil {
		t.Fatalf("compile (driver only) failed: %v", err)
	}
	drv, err := os.ReadFile(filepath.Join(dir, ".doc.mdtypst.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(drv), `#import "minimal.typ": template as doc`) {
		t.Errorf("the driver must import the frontmatter template as `template as doc`; got:\n%s", drv)
	}
	if !strings.Contains(string(drv), `: signature-block, appendix`) {
		t.Errorf("the driver must still import the helpers from the bundled package; got:\n%s", drv)
	}
	if !strings.Contains(string(drv), `#import "@local/mdtypst:`) {
		t.Errorf("the helper import must name @local/mdtypst; got:\n%s", drv)
	}
}
