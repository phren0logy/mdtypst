package driver

import (
	"strings"
	"testing"
)

func TestRenderContainsImportsAndInputRead(t *testing.T) {
	got := Render("@local/mdtypst:0.1.0")
	for _, want := range []string{
		`#import "@preview/cmarker:0.1.8"`,
		`#import "@local/mdtypst:0.1.0": template as doc`,
		`read(sys.inputs.at("mdfile"))`,
		`#show: doc.with(..meta)`,
		`bibliography(meta.at("bibliography")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderHasNoUserStringInterpolation(t *testing.T) {
	// The basename must not appear literally; it comes via sys.inputs.
	if strings.Contains(Render("@local/mdtypst:0.1.0"), "doc.md") {
		t.Fatal("driver text should not embed a markdown filename")
	}
}

func TestPath(t *testing.T) {
	if got := Path("/docs/report.md"); got != "/docs/.report.mdtypst.typ" {
		t.Errorf("Path = %q", got)
	}
}
