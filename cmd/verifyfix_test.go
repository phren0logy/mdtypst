package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

// A missing input file must give a clear, specific error before any typst run
// (not a cryptic "exit status 1").
func TestCompileMissingInputGivesClearError(t *testing.T) {
	dir := t.TempDir()
	c := NewRoot()
	c.SetArgs([]string{"compile", filepath.Join(dir, "nope.md"), filepath.Join(dir, "out.pdf")})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected an error for a missing input file")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should say the input file was not found, got: %v", err)
	}
}

// Regression: a relative .md path with a relative local-file template must
// resolve without "Rel: can't make X relative to ." (mdDir was relative).
func TestResolveTemplateRelativeMdAndTemplate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tpl.typ"), []byte("#let template(..a, body) = body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir) // so "doc.md"/"./tpl.typ" are relative, like a real invocation
	ref, err := resolveTemplate("./tpl.typ", "doc.md")
	if err != nil {
		t.Fatalf("resolveTemplate errored on relative paths: %v", err)
	}
	if ref.Import != "tpl.typ" {
		t.Errorf("Import = %q, want tpl.typ", ref.Import)
	}
	if !filepath.IsAbs(ref.Root) {
		t.Errorf("Root = %q, want an absolute dir", ref.Root)
	}
}

// Regression: a markdown file with NO YAML frontmatter must compile (cmarker
// returns meta == none; the driver normalizes it to an empty dict).
func TestCompileNoFrontmatterProducesPDF(t *testing.T) {
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	md := filepath.Join(dir, "plain.md")
	if err := os.WriteFile(md, []byte("# Hello\n\nA plain document with no frontmatter.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "plain.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile of a no-frontmatter doc failed: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected a non-empty PDF: %v", err)
	}
}
