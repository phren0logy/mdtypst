package cmd

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

// writeSyntheticLogo writes a small wide PNG, the proportions of a letterhead
// banner. Synthetic: no real logo is ever used in a test.
func writeSyntheticLogo(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 10))
	for x := 0; x < 40; x++ {
		for y := 0; y < 10; y++ {
			img.Set(x, y, color.RGBA{R: 30, G: 60, B: uint8(4 * x), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// logoWidths compiles doc.md (with letterheadYAML spliced into its
// frontmatter) through the generated driver against importPath, and returns
// the width of every image typst laid out, as repr strings. err is typst's
// failure, with its output, when the compile did not succeed.
func logoWidths(t *testing.T, importPath, houseTemplate, letterheadYAML, want string) (string, error) {
	t.Helper()
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeSyntheticLogo(t, filepath.Join(dir, "logo.png"))
	if houseTemplate != "" {
		if err := os.WriteFile(filepath.Join(dir, importPath), []byte(houseTemplate), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	doc := "---\ntitle: \"Synthetic Report\"\nshow-cover: true\nletterhead:\n  name: \"Synthetic Practice\"\n  logo: logo.png\n" +
		letterheadYAML + "---\n\n# Body\n\nSynthetic text.\n"
	if err := os.WriteFile(filepath.Join(dir, "doc.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	drv, err := driver.Write(filepath.Join(dir, "doc.md"), importPath)
	if err != nil {
		t.Fatal(err)
	}
	return evalImageWidths(drv, dir, want, "--input", "mdfile=doc.md")
}

// evalImageWidths compares, inside typst, the widths of every laid-out image
// with the single Typst value want (e.g. `80%`, `2.5in`), so units convert the
// way typst converts them. It returns "ok" on a match, the repr of the widths
// otherwise, and typst's stderr with the error when the compile fails. Font
// warnings go to stderr, so they never reach the compared value.
func evalImageWidths(in, root, want string, extra ...string) (string, error) {
	expr := `{ let w = query(image).map(it => it.width); if w == (` + want + `,) { "ok" } else { repr(w) } }`
	args := append([]string{"eval", expr, "--in", in, "--root", root}, extra...)
	c := exec.Command("typst", args...)
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	if err := c.Run(); err != nil {
		return stderr.String(), err
	}
	return strings.Trim(strings.TrimSpace(stdout.String()), `"`), nil
}

// LCA-1856. A document that does not set logo-width gets 100% of the
// letterhead column, the width it had before the key existed, so nothing
// changes for a document that does not opt in.
func TestLogoWidthDefaultsTo100Percent(t *testing.T) {
	got, err := logoWidths(t, "@local/mdtypst:"+templateref.Version, "", "", "100%")
	if err != nil {
		t.Fatalf("compile failed:\n%s", got)
	}
	if got != "ok" {
		t.Errorf("logo width with no logo-width key: want 100%%, got %s", got)
	}
}

// An explicit length or percentage is honoured exactly. The mutation this
// pins: restore a fixed `width: 100%` in the driver, and every non-100% case
// reads back 100%.
func TestLogoWidthExplicitValueIsHonoured(t *testing.T) {
	for in, want := range map[string]string{
		`"80%"`:   `80%`,
		`"55%"`:   `55%`,
		`"100%"`:  `100%`,
		`"2.5in"`: `2.5in`,
		`"60mm"`:  `60mm`,
		`" 3cm "`: `3cm`,
		`"144pt"`: `144pt`,
		`"10em"`:  `10em`,
	} {
		got, err := logoWidths(t, "@local/mdtypst:"+templateref.Version, "", "  logo-width: "+in+"\n", want)
		if err != nil {
			t.Fatalf("logo-width %s: compile failed:\n%s", in, got)
		}
		if got != "ok" {
			t.Errorf("logo-width %s: want %s, got %s", in, want, got)
		}
	}
}

// The width is applied by the driver, so a house template that only places the
// pre-built image gets it too, and the 100% default.
func TestLogoWidthReachesAHouseTemplate(t *testing.T) {
	const house = `#let template(letterhead: none, ..rest, body) = {
  if letterhead != none { letterhead.logo }
  body
}
`
	got, err := logoWidths(t, "house.typ", house, "", "100%")
	if err != nil {
		t.Fatalf("compile failed:\n%s", got)
	}
	if got != "ok" {
		t.Errorf("house template default: want 100%%, got %s", got)
	}
	got, err = logoWidths(t, "house.typ", house, "  logo-width: \"1.75in\"\n", "1.75in")
	if err != nil {
		t.Fatalf("compile failed:\n%s", got)
	}
	if got != "ok" {
		t.Errorf("house template explicit: want 1.75in, got %s", got)
	}
}

// A value that is not a length or percentage fails the compile and names the
// key, rather than drawing the logo at some other size.
func TestLogoWidthRejectsANonLength(t *testing.T) {
	for _, in := range []string{`"big"`, `80`, `"80"`, `"80% + 1cm"`} {
		got, err := logoWidths(t, "@local/mdtypst:"+templateref.Version, "", "  logo-width: "+in+"\n", "100%")
		if err == nil {
			t.Errorf("logo-width %s: want a compile error, got widths %s", in, got)
			continue
		}
		if !strings.Contains(got, "letterhead.logo-width") {
			t.Errorf("logo-width %s: error must name letterhead.logo-width; got:\n%s", in, got)
		}
	}
}

// Direct template use (no driver) passes a string path, and the template's own
// branch applies the same width. A string path resolves relative to
// template.typ, so this uses a local copy of the package with the logo beside
// it — the copy-and-customize route TEMPLATE_GUIDE.md describes.
func TestLogoWidthDirectTemplateUse(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, f := range []string{"template.typ", "lib.typ"} {
		b, err := os.ReadFile(filepath.Join(pkgcache.Dir(), f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeSyntheticLogo(t, filepath.Join(dir, "logo.png"))
	for lh, want := range map[string]string{
		``:                      `100%`,
		`, logo-width: "1.5in"`: `1.5in`,
		`, logo-width: 40%`:     `40%`,
	} {
		src := `#import "template.typ": template
#show: template.with(title: "Synthetic", show-cover: true, letterhead: (name: "Synthetic Practice", logo: "logo.png"` + lh + `))
Synthetic text.
`
		if err := os.WriteFile(filepath.Join(dir, "direct.typ"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := evalImageWidths(filepath.Join(dir, "direct.typ"), dir, want)
		if err != nil {
			t.Fatalf("letterhead%s: compile failed: %v\n%s", lh, err, got)
		}
		if got != "ok" {
			t.Errorf("letterhead%s: want %s, got %s", lh, want, got)
		}
	}
}
