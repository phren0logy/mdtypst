package driver

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// probeTemplate is a stand-in for the real template that reports, via a panic
// message on stderr, exactly what cmarker handed the driver. Panicking is the
// cheapest way to get a structured value out of a Typst compile without having
// to parse a PDF.
const probeTemplate = `#let template(..args, body) = panic(
  "NAMED=" + repr(args.named()) + " ### BODY=" + repr(body)
)
`

// TestSplitFillAgreesWithCmarker is the behavioral counterpart to the
// strings.Contains assertions in driver_test.go. Those pin the driver's SOURCE;
// this one pins its BEHAVIOR, by actually shelling out to typst with
// --input var:... and observing what cmarker produced.
//
// This distinction is not academic. Two frontmatter-detection bugs — an opening
// fence with trailing whitespace, and a whitespace-only line after the fence —
// were both structurally invisible to the source-pinning tests: the regex
// looked plausible and every assertion stayed green while the driver silently
// applied Markdown escaping to YAML. A substituted value containing "_" then
// came out of the escaping mismatch as "A B", with the underscore deleted and
// no error or warning anywhere.
//
// The invariant under test: for every fence shape, the driver's split-fill
// regex and cmarker must agree on whether the document has frontmatter. When
// they agree, a substituted value survives verbatim; when they disagree, it is
// silently corrupted.
func TestSplitFillAgreesWithCmarker(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst not installed")
	}
	// Isolate the typst local package dir so Ensure + the driver's
	// @local/mdtypst helper import both resolve here.
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}

	// The substituted value is chosen so that the two escapings are
	// distinguishable in the output rather than merely different in the source:
	//   * YAML-escaped, it passes through a double-quoted scalar unchanged, so a
	//     correct frontmatter split yields the title verbatim. Markdown-escaped
	//     into that same scalar it would become "A\\*B\\*C\\_D", where \\* is not a
	//     valid YAML escape at all and \\_ is the non-breaking-space escape.
	//   * Markdown-escaped, the asterisks are literal. YAML-escaped into
	//     Markdown they instead open and close emphasis, so the rendered body
	//     grows an emph() node and the asterisks silently disappear.
	const value = `A*B*C_D`
	const titled = `NAMED=(title: "Case ` + value + `")`
	const untitled = `NAMED=(:)`

	cases := []struct {
		name, md string
		// frontmatter is what CMARKER does with this fence shape, measured
		// empirically. The driver's regex has to reach the same verdict.
		frontmatter bool
	}{
		{"baseline", "---\ntitle: \"Case {{v}}\"\n---\n\nBody\n", true},
		// Trailing whitespace on the opening fence is invisible in an editor,
		// and cmarker ignores it. A regex anchored on ^---\r?\n did not, and
		// Markdown-escaped the entire file including the YAML.
		{"open fence trailing spaces", "---   \ntitle: \"Case {{v}}\"\n---\n\nBody\n", true},
		{"open fence trailing tab", "---\t\ntitle: \"Case {{v}}\"\n---\n\nBody\n", true},
		{"open fence leading spaces", "  ---\ntitle: \"Case {{v}}\"\n---\n\nBody\n", false},
		// A bare [^\r\n] guard after the fence matches a space or tab, so a
		// whitespace-only line used to look like frontmatter to the driver
		// while cmarker dumped the same text into the body as prose.
		{"ws-only line after fence", "---\n\t\ntitle: \"Case {{v}}\"\n---\n\nBody\n", false},
		{"blank line after fence", "---\n\ntitle: \"Case {{v}}\"\n---\n\nBody\n", false},
		// ...but an INDENTED first key is real frontmatter to cmarker, so
		// simply demanding a non-whitespace first character over-rejects.
		{"indented first key", "---\n  title: \"Case {{v}}\"\n---\n\nBody\n", true},
		// frontmatter.Block used to accept these three shapes; cmarker never
		// has, so vars.Declared would prompt for variables that the driver
		// then never substituted.
		{"close fence leading spaces", "---\ntitle: \"Case {{v}}\"\n   ---\n\nBody\n", false},
		{"close fence at EOF, no newline", "---\ntitle: \"Case {{v}}\"\n---", false},
		{"close fence trailing spaces", "---\ntitle: \"Case {{v}}\"\n---   \n\nBody\n", true},
		{"close fence trailing text", "---\ntitle: \"Case {{v}}\"\n--- foo\n\nBody\n", false},
		{"crlf", "---\r\ntitle: \"Case {{v}}\"\r\n---\r\n\r\nBody\r\n", true},
		{"bom", "\ufeff---\ntitle: \"Case {{v}}\"\n---\n\nBody\n", false},
		{"thematic break", "---\n\nPara {{v}}\n\n---\n\nMore\n", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			tpl := filepath.Join(dir, "probe.typ")
			if err := os.WriteFile(tpl, []byte(probeTemplate), 0o644); err != nil {
				t.Fatal(err)
			}
			md := filepath.Join(dir, "doc.md")
			if err := os.WriteFile(md, []byte(c.md), 0o644); err != nil {
				t.Fatal(err)
			}
			drv, err := Write(md, "probe.typ")
			if err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("typst", "compile",
				"--root", dir,
				"--input", "mdfile=doc.md",
				"--input", "var:v="+value,
				drv, filepath.Join(dir, "out.pdf"))
			out, _ := cmd.CombinedOutput() // always non-zero: the probe panics
			got := string(out)

			want := untitled
			if c.frontmatter {
				want = titled
			}
			if !strings.Contains(got, want) {
				t.Errorf("driver and cmarker disagree on whether this is frontmatter\n"+
					"markdown: %q\nwant compile output to contain: %s\ngot:\n%s",
					c.md, want, got)
			}

			// When cmarker sees no frontmatter, EVERY "{{v}}" in the file is in
			// Markdown, so the driver must have Markdown-escaped all of them. An
			// emph() node in the body means an unescaped pair of asterisks
			// reached the renderer — i.e. the driver applied YAML escaping to a
			// region cmarker treated as prose, and the asterisks were eaten.
			if !c.frontmatter && strings.Contains(got, "emph(") {
				t.Errorf("substituted value was YAML-escaped into a Markdown region;"+
					" its asterisks became emphasis and were silently dropped\n"+
					"markdown: %q\ngot:\n%s", c.md, got)
			}
		})
	}
}
