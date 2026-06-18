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
		`#import "@local/mdtypst:0.1.0": signature-block, appendix`,
		`read(sys.inputs.at("mdfile"))`,
		`#show: doc.with(..meta)`,
		`bibliography(meta.at("bibliography")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderCustomTemplateImportsHelpersFromBundled(t *testing.T) {
	// When a custom (non-bundled) template is used, template comes from the custom
	// path but helpers (signature-block, appendix) must come from the bundled package.
	got := Render("my-template.typ")
	if !strings.Contains(got, `#import "my-template.typ": template as doc`) {
		t.Errorf("driver should import custom template as doc, got:\n%s", got)
	}
	// Helpers must still come from the bundled package, NOT from my-template.typ.
	if strings.Contains(got, `#import "my-template.typ": template as doc, signature-block`) {
		t.Errorf("driver must not import helpers from custom template, got:\n%s", got)
	}
	if !strings.Contains(got, `#import "@local/mdtypst:`) {
		t.Errorf("driver must import helpers from @local/mdtypst, got:\n%s", got)
	}
}

func TestRenderNormalizesNoneMeta(t *testing.T) {
	// A doc with no frontmatter makes cmarker return meta == none; the driver
	// must coerce it to an empty dict so `in`/spread don't error.
	if !strings.Contains(Render("@local/mdtypst:0.1.0"), "if meta == none") {
		t.Fatal("driver must normalize a none meta to an empty dict")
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
