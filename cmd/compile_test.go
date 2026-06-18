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

func TestResolveTemplateUsesConfigTier(t *testing.T) {
	// When no flag and no frontmatter template, resolveTemplate should fall back
	// to the value in ~/.config/mdtypst/config.toml.
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgDir := filepath.Join(home, ".config", "mdtypst")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.toml")
	if err := os.WriteFile(cfgPath, []byte(`template = "@preview/cfg:1.0.0"`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Markdown file with no frontmatter template.
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := resolveTemplate("", md)
	if err != nil {
		t.Fatal(err)
	}
	if r.Import != "@preview/cfg:1.0.0" {
		t.Errorf("expected config tier @preview/cfg:1.0.0, got %q", r.Import)
	}
}

func TestWatchRejectsTooManyPositionalArgs(t *testing.T) {
	// watch only accepts 1 or 2 positional args; a third should be rejected.
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.pdf")
	extra := filepath.Join(dir, "extra.pdf")
	c := NewRoot()
	c.SetArgs([]string{"watch", md, out, extra})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected error for 3 positional args to watch")
	}
}
