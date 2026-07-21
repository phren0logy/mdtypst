package templateref

import (
	"path/filepath"
	"testing"
)

func TestExpandHomeExpandsLeadingTilde(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	got := ExpandHome("~/Desktop/out.pdf")
	want := filepath.Join("/home/u", "Desktop/out.pdf")
	if got != want {
		t.Errorf("ExpandHome = %q, want %q", got, want)
	}
}

func TestExpandHomeLeavesOtherPathsUnchanged(t *testing.T) {
	if got := ExpandHome("out/report.pdf"); got != "out/report.pdf" {
		t.Errorf("ExpandHome = %q, want unchanged", got)
	}
	if got := ExpandHome("/abs/out.pdf"); got != "/abs/out.pdf" {
		t.Errorf("ExpandHome = %q, want unchanged", got)
	}
}

func TestExpandHomeDoesNotTouchTildeNotFollowedBySlash(t *testing.T) {
	// "~foo" means another user's home directory in shell parlance, which
	// this package makes no attempt to resolve; leave it untouched.
	if got := ExpandHome("~foo/bar"); got != "~foo/bar" {
		t.Errorf("ExpandHome = %q, want unchanged", got)
	}
}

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
