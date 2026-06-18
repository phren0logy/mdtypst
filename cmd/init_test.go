package cmd

import (
	"os"
	"path/filepath"
	"testing"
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
