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
	t.Setenv("XDG_DATA_HOME", t.TempDir())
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
