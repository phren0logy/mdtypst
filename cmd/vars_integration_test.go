package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

// assertTemplate asserts on the frontmatter values it is handed. The driver
// substitutes before cmarker parses, so these are the substituted values; a
// failed assert exits typst non-zero and fails the compile.
const assertTemplate = `#let template(..rest, body) = {
  let m = rest.named()
  assert.eq(m.at("title"), "Letter — In re: Smith *v.* Jones \"Bud\"",
    message: "title wrong: " + repr(m.at("title")))
  assert.eq(m.at("blanked"), "",
    message: "a blank value must be an empty string in frontmatter: " + repr(m.at("blanked")))
  assert.eq(m.at("recursive"), "{{rate}}",
    message: "a substituted value must not be re-expanded: " + repr(m.at("recursive")))
  assert.eq(m.at("undeclared"), "{{nosuchvar}}",
    message: "an undeclared placeholder must be left literal: " + repr(m.at("undeclared")))
  body
}
`

// varsTestDir skips without typst, isolates the typst package dir (the driver
// imports helpers from @local/mdtypst), and returns a scratch directory. Same
// pattern as the existing integration tests in this package.
func varsTestDir(t *testing.T) string {
	t.Helper()
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	return t.TempDir()
}

// varsFixture writes the assert template and a document exercising every case
// that broke an earlier design: a colon in a value spliced into quoted YAML,
// Markdown metacharacters, an embedded quote, a value that looks like a
// placeholder, a blank, and an undeclared placeholder.
func varsFixture(t *testing.T, dir string) (md, tpl string) {
	t.Helper()
	tpl = filepath.Join(dir, "assert.typ")
	if err := os.WriteFile(tpl, []byte(assertTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	md = filepath.Join(dir, "letter.md")
	body := `---
title: "Letter — {{case}}"
blanked: "{{blankvar}}"
recursive: "{{recursive}}"
undeclared: "{{nosuchvar}}"
vars:
  - name: case
    prompt: "Case"
  - name: rate
    default: "750"
  - name: recursive
  - name: blankvar
---

Re: {{case}}

My rate is ${{rate}} per hour. Blank: {{blankvar}} end.
`
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md, tpl
}

func TestVarsFrontmatterSubstitution(t *testing.T) {
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	c := NewRoot()
	c.SetArgs([]string{
		"compile", md, filepath.Join(dir, "letter.pdf"), "-t", tpl, "--no-input",
		"--var", `case=In re: Smith *v.* Jones "Bud"`,
		"--var", "recursive={{rate}}",
	})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed — a template assertion did not hold: %v", err)
	}
}

func TestVarsAssertTemplateCatchesWrongValue(t *testing.T) {
	// Negative control: if this passes, the assertions above prove nothing.
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	c := NewRoot()
	c.SetArgs([]string{
		"compile", md, filepath.Join(dir, "letter.pdf"), "-t", tpl, "--no-input",
		"--var", "case=WRONG",
		"--var", "recursive={{rate}}",
	})
	if err := c.Execute(); err == nil {
		t.Fatal("compile succeeded with a deliberately wrong value; the assert template is vacuous")
	}
}

func TestVarsOrderIndependence(t *testing.T) {
	// Under the rejected fold design, recursive="{{rate}}" would re-expand into
	// rate's value depending on flag order. The template asserts it stays
	// literal, so both orders must compile.
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	run := func(name string, varArgs ...string) {
		t.Helper()
		c := NewRoot()
		args := []string{"compile", md, filepath.Join(dir, name), "-t", tpl, "--no-input"}
		c.SetArgs(append(args, varArgs...))
		if err := c.Execute(); err != nil {
			t.Fatalf("%s: compile failed — assertion did not hold: %v", name, err)
		}
	}
	run("a.pdf", "--var", `case=In re: Smith *v.* Jones "Bud"`, "--var", "recursive={{rate}}")
	run("b.pdf", "--var", "recursive={{rate}}", "--var", `case=In re: Smith *v.* Jones "Bud"`)
}

func TestPlainDocumentStillCompiles(t *testing.T) {
	// A document with no vars: block must be unaffected by the feature.
	dir := varsTestDir(t)
	md := filepath.Join(dir, "plain.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"Plain\"\n---\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "plain.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatalf("plain document must still compile: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("no PDF produced: %v", err)
	}
}

func TestUndeclaredPlaceholderInBodyStillCompiles(t *testing.T) {
	// Smoke test only: that the placeholder renders literally is verified by
	// the frontmatter assertions and by the manual check in Step 3.
	dir := varsTestDir(t)
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"T\"\n---\n\nKeep {{notavar}} intact.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "doc.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("no PDF produced: %v", err)
	}
}
