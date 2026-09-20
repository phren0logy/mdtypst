package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/fontcache"
)

func TestPreviewErrorsWhenTinymistMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // no tinymist (and no typst) on PATH
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{"preview", md})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected error when tinymist is not installed")
	}
	if !strings.Contains(err.Error(), "tinymist") {
		t.Errorf("error should mention tinymist, got: %v", err)
	}
}

func TestPreviewRejectsTooManyPositionalArgs(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{"preview", md, filepath.Join(dir, "extra.md")})
	if err := c.Execute(); err == nil {
		t.Fatal("expected error for 2 positional args to preview")
	}
}

func TestPreviewErrorsOnMissingInput(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"preview", filepath.Join(t.TempDir(), "absent.md")})
	if err := c.Execute(); err == nil {
		t.Fatal("expected error for missing input file")
	}
}

func TestPreviewWritesDriverAndRunsTinymist(t *testing.T) {
	// Fake tinymist on PATH records its argv; preview must generate the driver
	// and invoke `tinymist preview --root <dir> --input mdfile=doc.md <driver>`.
	bin := t.TempDir()
	argsFile := filepath.Join(bin, "args.txt")
	script := "#!/bin/sh\necho \"$@\" > " + argsFile + "\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "tinymist"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	// The bundled fonts go somewhere this test owns, and are installed there,
	// so the expected argv is a property of the code rather than of whatever
	// this machine happens to have cached. Without the override the assertion
	// passes or fails depending on whether the developer has ever run mdtypst,
	// which is not a test.
	fontDir := filepath.Join(t.TempDir(), "fonts")
	t.Setenv(fontcache.DirEnv, fontDir)
	if _, err := fontcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{"preview", md, "--", "--open"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	drv := driver.Path(md)
	if _, err := os.Stat(drv); err != nil {
		t.Errorf("driver not generated: %v", err)
	}
	b, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("tinymist was not invoked: %v", err)
	}
	got := strings.TrimSpace(string(b))
	// doc.md has no frontmatter, so it declares no variables: per the vars
	// package's rule, the generated {{today}} value is withheld entirely and
	// the argv is fully deterministic — no date, no flakiness, exact compare.
	//
	// --font-path is part of the contract, not incidental: tinymist takes it
	// with the same meaning typst does, so a preview that omitted it would be
	// set in different faces from the compile of the same document — which is
	// the whole point of previewing.
	want := "preview --root " + dir + " --input mdfile=doc.md --font-path " + fontDir +
		" " + drv + " --open"
	if got != want {
		t.Errorf("tinymist argv = %q\nwant %q", got, want)
	}
}
