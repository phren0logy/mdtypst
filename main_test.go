package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/templates"
)

// TestBinaryRefreshesStaleTemplatePackage exercises the SHIPPED path. Every
// other test in this repo calls pkgcache.Ensure itself, so deleting the call
// from main() left the whole suite green — the promise that upgrading mdtypst
// leaves a template the binary can compile against rested on one untested call
// site. This builds the binary and runs it against a stale package.
func TestBinaryRefreshesStaleTemplatePackage(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not in PATH")
	}
	bin := filepath.Join(t.TempDir(), "mdtypst")
	if out, err := exec.Command(goBin, "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	pkgRoot := t.TempDir()
	dir := filepath.Join(pkgRoot, "local", "mdtypst", templateref.Version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A complete package by the old test's standard — typst.toml present — but
	// with content that is not this build's.
	for _, name := range []string{"typst.toml", "mdtypst.typ", "template.typ", "lib.typ"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("// stale\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// `check` is used because it needs no document and no typst to reach the
	// startup install; its exit status depends on fonts and is not asserted.
	cmd := exec.Command(bin, "check")
	cmd.Env = append(os.Environ(), "TYPST_PACKAGE_PATH="+pkgRoot)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	_ = cmd.Run()

	if !strings.Contains(stderr.String(), "refreshed stale template package") {
		t.Errorf("the binary did not report a refresh on stderr; got:\n%s", stderr.String())
	}
	want, err := templates.FS.ReadFile("lib.typ")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "lib.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the binary did not refresh lib.typ (still %d bytes of %q)", len(got), firstLine(string(got)))
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
