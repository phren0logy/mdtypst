package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
)

func TestInitNonInteractiveWritesScaffold(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "new.md")
	c := NewRoot()
	c.SetArgs([]string{"init", md, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(md)
	if err != nil || len(b) == 0 {
		t.Fatalf("scaffold not written: %v", err)
	}
}

func TestInitWritesDriver(t *testing.T) {
	// init generates the driver beside the scaffold so editor-integrated
	// previews (tinymist) work without a prior compile/preview run.
	dir := t.TempDir()
	md := filepath.Join(dir, "new.md")
	c := NewRoot()
	c.SetArgs([]string{"init", md, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(driver.Path(md))
	if err != nil {
		t.Fatalf("driver not written: %v", err)
	}
	if !strings.Contains(string(b), `sys.inputs.at("mdfile", default: "new.md")`) {
		t.Errorf("driver missing basename default:\n%s", b)
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "new.md")
	os.WriteFile(md, []byte("existing"), 0o644)
	c := NewRoot()
	c.SetArgs([]string{"init", md, "--no-input"})
	if err := c.Execute(); err == nil {
		t.Fatal("init should refuse to overwrite")
	}
}
