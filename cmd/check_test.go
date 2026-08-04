package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

func TestCheckCommandExists(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"check", "--help"})
	if err := c.Execute(); err != nil {
		t.Fatalf("check --help: %v", err)
	}
}

// TestCheckReportsTemplatePackage covers the report on a healthy package: the
// version, the directory, and a current verdict.
func TestCheckReportsTemplatePackage(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	out := runCheck(t)
	for _, want := range []string{
		"@local/mdtypst:" + templateref.Version,
		"current",
		filepath.Join(data, "local", "mdtypst", templateref.Version),
		"bundled content",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("check output missing %q\n---\n%s", want, out)
		}
	}
}

// TestCheckReportsMissingTemplatePackage pins the failing verdict, including
// that it is reported whether or not typst is installed — the package's state
// is knowable without it, and stopping at the first problem would hide it on a
// machine that has neither.
func TestCheckReportsMissingTemplatePackage(t *testing.T) {
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	c := NewRoot()
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetArgs([]string{"check"})
	err := c.Execute()
	if err == nil {
		t.Fatal("check must fail when the template package is not installed")
	}
	if !strings.Contains(err.Error(), "is not installed") {
		t.Errorf("error must name the package problem, got: %v", err)
	}
	if !strings.Contains(out.String(), "missing") {
		t.Errorf("check output must mark the package missing\n---\n%s", out.String())
	}
}

func runCheck(t *testing.T) string {
	t.Helper()
	c := NewRoot()
	var out, errOut bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&errOut)
	c.SetArgs([]string{"check"})
	// The exit status depends on installed fonts and on typst's presence,
	// neither of which this test is about; only the report is asserted.
	if err := c.Execute(); err != nil {
		t.Logf("check returned %v (fonts/typst, not asserted here)", err)
	}
	return out.String()
}
