package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTemplatePriority(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("---\ntemplate: @preview/fm:1.0.0\n---\n# x\n"), 0o644)
	// flag wins over frontmatter
	r, err := resolveTemplate("@preview/flag:2.0.0", md)
	if err != nil {
		t.Fatal(err)
	}
	if r.Import != "@preview/flag:2.0.0" {
		t.Errorf("flag should win, got %q", r.Import)
	}
	// no flag → frontmatter
	r, _ = resolveTemplate("", md)
	if r.Import != "@preview/fm:1.0.0" {
		t.Errorf("frontmatter expected, got %q", r.Import)
	}
}

func TestResolveTemplateRelativeFileSpec(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "tpl"), 0o755)
	os.WriteFile(filepath.Join(dir, "tpl", "x.typ"), []byte("#let template(..a, body) = body"), 0o644)
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("---\ntemplate: ./tpl/x.typ\n---\n# x\n"), 0o644)
	r, err := resolveTemplate("", md)
	if err != nil {
		t.Fatal(err)
	}
	if r.Import != "tpl/x.typ" {
		t.Errorf("Import=%q want tpl/x.typ", r.Import)
	}
	if r.Root != dir {
		t.Errorf("Root=%q want %q", r.Root, dir)
	}
}

func TestCompileRejectsNonPDF(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("# x\n"), 0o644)
	c := NewRoot()
	c.SetArgs([]string{"compile", md, filepath.Join(dir, "out.html")})
	if err := c.Execute(); err == nil {
		t.Fatal("expected error rejecting .html output")
	}
}

func TestSplitAtDash(t *testing.T) {
	pos, pass := splitAtDash([]string{"doc.md", "out.pdf", "--open"}, 2)
	if len(pos) != 2 || pos[0] != "doc.md" || pos[1] != "out.pdf" {
		t.Errorf("pos = %v", pos)
	}
	if len(pass) != 1 || pass[0] != "--open" {
		t.Errorf("pass = %v", pass)
	}
	if pos, pass := splitAtDash([]string{"doc.md"}, -1); len(pos) != 1 || pass != nil {
		t.Errorf("no-dash split wrong: pos=%v pass=%v", pos, pass)
	}
}
