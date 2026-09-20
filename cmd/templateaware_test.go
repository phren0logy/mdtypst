package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// houseTemplate writes a self-contained template declaring its own font chains
// and returns its path. The families are ones no machine has, so a report about
// THIS template is unmistakably different from a report about the bundled one.
func houseTemplate(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "house.typ")
	source := `#let body-font = ("Bodoni Egyptian Pro", "Georgia")
#let heading-font = ("Bodoni Egyptian Pro")
#let template(..rest, body) = { set text(font: body-font); body }
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCheckArgs(t *testing.T, args ...string) (stdout string, err error) {
	t.Helper()
	c := NewRoot()
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetArgs(append([]string{"check"}, args...))
	err = c.Execute()
	return out.String() + errOut.String(), err
}

// D. `mdtypst check` used to print a table of four hardcoded families whatever
// template was in play, which made it a report about a template the user was
// not using — and one that could only ever come back clean, since a family the
// template never names is a family typst never looks for and so never reports
// missing. The table must now come from the RESOLVED template.
//
// The mutation this pins: make `check -t` read the bundled chains instead of
// the named template's, and this goes red on both halves — the house families
// vanish and the bundled ones appear.
func TestCheckReportsTheNamedTemplatesChainsNotTheBundledOnes(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	tpl := houseTemplate(t, dir)

	out, _ := runCheckArgs(t, "-t", tpl)
	if !strings.Contains(out, "Bodoni Egyptian Pro") {
		t.Errorf("check -t must report the named template's own chain; got:\n%s", out)
	}
	if !strings.Contains(out, "body-font") || !strings.Contains(out, "heading-font") {
		t.Errorf("check -t must name the roles the template declares; got:\n%s", out)
	}
	// The bundled template's own preferred faces must NOT appear: reporting
	// them here is exactly the old lie.
	for _, bundled := range []string{"Libertinus Serif", "Source Sans 3", "DejaVu Sans Mono"} {
		if strings.Contains(out, bundled) {
			t.Errorf("check -t reported the BUNDLED chain entry %q for a house template; got:\n%s", bundled, out)
		}
	}
	// And the report says which template it is about, so the reader is never
	// guessing which of the two they are looking at.
	if !strings.Contains(out, "house.typ") {
		t.Errorf("check -t must name the template it reported on; got:\n%s", out)
	}
}

// Without -t the answer is the bundled template's, read from the embedded
// package rather than from a table.
func TestCheckWithoutTemplateReportsTheBundledChains(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	out, _ := runCheckArgs(t)
	for _, want := range []string{"body-font", "heading-font", "title-font", "mono-font", "Source Sans 3"} {
		if !strings.Contains(out, want) {
			t.Errorf("check must report the bundled chain entry %q; got:\n%s", want, out)
		}
	}
}

// A template whose chains cannot be read is reported as not checked, never as
// clean. An empty table plus exit 0 reads as "every font is present", which is
// the one thing such a run cannot say.
func TestCheckSaysNotCheckedRatherThanCleanForAnUnreadableTemplate(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	tpl := filepath.Join(dir, "plain.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCheckArgs(t, "-t", tpl)
	if err == nil {
		t.Fatal("check must not exit 0 on a template whose fonts it could not check: that reads as a clean bill")
	}
	if !strings.Contains(err.Error(), "no typographic role was checked") {
		t.Errorf("the error should say nothing was checked; got %v", err)
	}
	if !strings.Contains(out, "not checked") {
		t.Errorf("the report should say the typefaces were not checked; got:\n%s", out)
	}
}

// D, at the compile gate. --strict-fonts against a house template used to
// print a note saying it did not answer. It answers now, against that
// template's own chain.
//
// The mutation this pins: make strictFontProblems read the bundled chains, and
// the gate passes — the bundled chain's families are all installed in this
// fake, so a document whose real chain resolved to nothing is accepted.
func TestStrictFontsChecksAHouseTemplatesOwnRoles(t *testing.T) {
	fakeTypst{
		stderr: "doc.typ:1:16: warning: unknown font family: bodoni egyptian pro\n" +
			"doc.typ:1:16: warning: unknown font family: georgia\n",
		fontList: allBundledPrimaries,
	}.install(t)
	md, out := fixture(t)
	tpl := houseTemplate(t, filepath.Dir(md))

	_, err := runCompile(t, md, out, "-t", tpl, "--strict-fonts")
	if err == nil {
		t.Fatal("--strict-fonts must refuse a house template whose own chain resolved to nothing")
	}
	if !strings.Contains(err.Error(), "body-font") || !strings.Contains(err.Error(), "heading-font") {
		t.Errorf("the error should name the house template's roles; got %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// ...and passes when the house template's own chain does resolve, even though
// nothing the BUNDLED template prefers is installed. The old hardcoded table
// got this backwards in both directions.
func TestStrictFontsPassesAHouseTemplateWhoseOwnChainResolved(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: unknown font family: georgia\n",
		fontList: []string{"Bodoni Egyptian Pro"},
	}.install(t)
	md, out := fixture(t)
	tpl := houseTemplate(t, filepath.Dir(md))

	if _, err := runCompile(t, md, out, "-t", tpl, "--strict-fonts"); err != nil {
		t.Fatalf("the house template's preferred face is installed, so the gate must pass: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("an accepted document is missing from the output path: %v", err)
	}
}
