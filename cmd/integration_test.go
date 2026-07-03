package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

func TestCompileExampleProducesPDF(t *testing.T) {
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	// Isolate the typst local package dir so Ensure + @local import resolve here.
	// TYPST_PACKAGE_PATH (not XDG_DATA_HOME) is used because the typst CLI
	// honors it on every platform, including macOS where XDG paths are ignored.
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if err := pkgcache.Ensure(); err != nil {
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
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	// Isolate the typst local package dir so Ensure + @local import resolve here.
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if err := pkgcache.Ensure(); err != nil {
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
