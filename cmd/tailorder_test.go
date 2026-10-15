package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// tailOrderTemplate prints the bibliography under a "References" heading, as a
// house template that shows its references would. The bundled template hides
// the bibliography, so this is what makes the driver's order visible.
const tailOrderTemplate = `#let template(..meta, body) = {
  show bibliography: it => { heading(level: 1)[References]; it }
  body
}
`

// TestDriverEmitsBibliographyBeforeAppendix compiles a document with a
// signature, a bibliography and an appendix, and reads the order of the tail
// headings back from typst: the references end the report's own text, and the
// appendix of materials follows them.
func TestDriverEmitsBibliographyBeforeAppendix(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := map[string]string{
		"refs.bib":    parityBib,
		"house.typ":   tailOrderTemplate,
		"sources.txt": "Synthetic source one\n",
		"doc.md": "---\ntitle: \"Tail order\"\nbibliography: refs.bib\nappendix: sources.txt\n" +
			"appendix-title: \"Appendix: Materials Reviewed\"\nsignature:\n  name: \"Synthetic Author\"\n---\n\n" +
			"# Body\n\nA citation follows [@rec1].\n",
	}
	for f, c := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	drv, err := driver.Write(filepath.Join(dir, "doc.md"), "house.typ")
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("typst", "eval", "query(heading).map(it => it.body)",
		"--in", drv, "--root", dir, "--input", "mdfile=doc.md").Output()
	if err != nil {
		t.Fatalf("typst eval failed: %v\n%s\ndriver:\n%s", err, out, mustRead(t, drv))
	}
	got := string(out)
	body := strings.Index(got, "Body")
	refs := strings.Index(got, "References")
	appendix := strings.Index(got, "Materials Reviewed")
	if body == -1 || refs == -1 || appendix == -1 {
		t.Fatalf("expected the Body, References and appendix headings, got:\n%s", got)
	}
	if !(body < refs && refs < appendix) {
		t.Errorf("tail order: want Body, References, appendix; got headings:\n%s", got)
	}
}
