package templateref

import (
	"path/filepath"
	"testing"
)

func TestResolveDefault(t *testing.T) {
	r, err := Resolve("", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Import != "@local/mdtypst:"+Version { t.Errorf("Import=%q", r.Import) }
	if r.Root != "/docs" { t.Errorf("Root=%q", r.Root) }
}

func TestResolvePackage(t *testing.T) {
	r, err := Resolve("@preview/foo:1.2.0", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Import != "@preview/foo:1.2.0" { t.Errorf("Import=%q", r.Import) }
	if r.Root != "/docs" { t.Errorf("Root=%q", r.Root) }
}

func TestResolveLocalFileInsideDocDir(t *testing.T) {
	// template beside the doc → root stays the doc dir, relative import.
	r, err := Resolve("/docs/tpl/x.typ", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Root != "/docs" { t.Errorf("Root=%q want /docs", r.Root) }
	if r.Import != "tpl/x.typ" { t.Errorf("Import=%q want tpl/x.typ", r.Import) }
}

func TestResolveLocalFileOutsideDocDir(t *testing.T) {
	// template outside the doc tree → root = common ancestor, relative import.
	r, err := Resolve("/home/u/templates/x.typ", "/home/u/docs")
	if err != nil { t.Fatal(err) }
	if r.Root != "/home/u" { t.Errorf("Root=%q want /home/u", r.Root) }
	want := filepath.Join("..", "templates", "x.typ")
	if r.Import != want { t.Errorf("Import=%q want %q", r.Import, want) }
}
