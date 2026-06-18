package pkgcache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

func TestEnsureInstallsPackage(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	if err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "typst", "packages", "local", "mdtypst", templateref.Version)
	for _, f := range []string{"typst.toml", "mdtypst.typ", "template.typ", "lib.typ"} {
		if _, err := os.Stat(filepath.Join(base, f)); err != nil {
			t.Errorf("missing installed file %s: %v", f, err)
		}
	}
}

func TestEnsureIsIdempotent(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := Ensure(); err != nil { t.Fatal(err) }
	if err := Ensure(); err != nil { t.Fatalf("second Ensure: %v", err) }
}

func TestVersionDrift(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "typst.toml"))
	if err != nil { t.Fatal(err) }
	if want := `version = "` + templateref.Version + `"`; !strings.Contains(string(b), want) {
		t.Errorf("typst.toml version != templateref.Version (%s)", templateref.Version)
	}
	// The driver's import string must carry the same version (spec drift req).
	imp := "@local/mdtypst:" + templateref.Version
	if !strings.Contains(driver.Render(imp), imp) {
		t.Errorf("driver import string does not match version %s", templateref.Version)
	}
}
