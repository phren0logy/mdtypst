package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/templateref"
)

func TestRenderContainsImportsAndInputRead(t *testing.T) {
	// The template import is whatever the caller passes; the helper import is
	// always the bundled package's own version, so it is asserted against the
	// constant rather than against a literal that a version bump would falsify.
	tplImport := "@local/mdtypst:0.1.0"
	got := Render(tplImport, "doc.md")
	for _, want := range []string{
		`#import "@preview/cmarker:0.1.8"`,
		`#import "` + tplImport + `": template as doc`,
		`#import "@local/mdtypst:` + templateref.Version + `": signature-block, appendix`,
		`read(sys.inputs.at("mdfile", default: "doc.md"))`,
		`#show: doc.with(..meta)`,
		// Two substrings rather than one call-shaped literal: the call is wrapped
		// across lines now that the style is selectable, and an assertion that
		// pins formatting fails on a reflow while still passing on a deletion.
		`#if "bibliography" in meta {`,
		`meta.at("bibliography")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderCustomTemplateImportsHelpersFromBundled(t *testing.T) {
	// When a custom (non-bundled) template is used, template comes from the custom
	// path but helpers (signature-block, appendix) must come from the bundled package.
	got := Render("my-template.typ", "doc.md")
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
	if !strings.Contains(Render("@local/mdtypst:0.1.0", "doc.md"), "if meta == none") {
		t.Fatal("driver must normalize a none meta to an empty dict")
	}
}

func TestRenderBasenameOnlyInInputDefault(t *testing.T) {
	// The basename is embedded solely as the sys.inputs default (so the driver
	// compiles standalone, e.g. under tinymist preview). An explicit
	// --input mdfile=... from the CLI still overrides it. It must not leak
	// anywhere else in the driver text.
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	if strings.Count(got, "doc.md") != 1 {
		t.Fatalf("basename should appear exactly once (as the input default):\n%s", got)
	}
}

func TestRenderEscapesMdFileForTypstString(t *testing.T) {
	// Quotes and backslashes in the filename must be escaped so the generated
	// Typst string literal stays valid.
	got := Render("@local/mdtypst:0.1.0", `we"ird\name.md`)
	if !strings.Contains(got, `default: "we\"ird\\name.md"`) {
		t.Fatalf("mdfile not escaped for Typst string literal:\n%s", got)
	}
}

func TestWriteEmbedsBasenameDefault(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "report.md")
	if err := os.WriteFile(md, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Write(md, "@local/mdtypst:0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `sys.inputs.at("mdfile", default: "report.md")`) {
		t.Errorf("written driver missing basename default:\n%s", b)
	}
}

func TestPath(t *testing.T) {
	if got := Path("/docs/report.md"); got != "/docs/.report.mdtypst.typ" {
		t.Errorf("Path = %q", got)
	}
}

func TestRenderIncludesSubstitutionMachinery(t *testing.T) {
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	for _, want := range []string{
		`.filter(kv => kv.at(0).starts-with("var:"))`,
		`#let md-escape(s)`,
		`#let yaml-escape(s)`,
		`#let blank-rule`,
		`#let fill(text, blank, esc)`,
		`#let split-fill(src)`,
		`split-fill(read(sys.inputs.at("mdfile", default: "doc.md")))`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderYamlEscapeHandlesControlChars(t *testing.T) {
	// A newline in a substituted value must not be allowed to break a quoted
	// YAML scalar. yaml-escape must turn \n, \r, \t into their YAML
	// double-quoted escape sequences, in addition to backslash and quote.
	//
	// The ORDER of the passes is the load-bearing property, so it is asserted
	// as one contiguous chain rather than five independent substrings:
	// backslash first, then quote, then the control characters. Escaping the
	// controls first leaves a literal \n in the value (the backslash pass would
	// then double the backslash it just introduced); escaping the quote first
	// produces \\" and terminates the YAML scalar early.
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	want := "s.replace(\"\\\\\", \"\\\\\\\\\")\n" +
		"    .replace(\"\\\"\", \"\\\\\\\"\")\n" +
		"    .replace(\"\\n\", \"\\\\n\")\n" +
		"    .replace(\"\\r\", \"\\\\r\")\n" +
		"    .replace(\"\\t\", \"\\\\t\")"
	if !strings.Contains(got, want) {
		t.Errorf("yaml-escape chain wrong or out of order; want:\n%s\ngot:\n%s", want, got)
	}
}

func TestRenderSplitFillRegexMatchesCmarkerFenceRules(t *testing.T) {
	// The split-fill regex must accept exactly the fence shapes cmarker 0.1.8
	// accepts (measured empirically; see TestSplitFillAgreesWithCmarker for the
	// end-to-end check). Each piece is load-bearing:
	//   ^---[ \t]*\r?\n     opening fence may carry trailing spaces/tabs, which
	//                       are invisible in an editor — anchoring on ^---\r?\n
	//                       silently sent the whole file down the Markdown-escape
	//                       path while cmarker still parsed the YAML.
	//   [ \t]*[^ \t\r\n]    the next line must have a non-whitespace character,
	//                       but may be indented. Typst's regex engine has no
	//                       look-around, so this stands in for a lookahead.
	//   \r?\n---[ \t]*\r?\n closing fence at the start of a line, trailing
	//                       spaces/tabs only, and a newline is required.
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	if !strings.Contains(got, `regex("(?s)^---[ \t]*\r?\n[ \t]*[^ \t\r\n].*?\r?\n---[ \t]*\r?\n")`) {
		t.Errorf("split-fill regex does not match cmarker's fence rules:\n%s", got)
	}
}

func TestRenderChainIsParenthesized(t *testing.T) {
	// A #let method chain broken across lines must be wrapped in parens, or the
	// expression ends at the newline and the chain renders as literal text.
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	if !strings.Contains(got, "#let mdvars = (\n") {
		t.Errorf("mdvars chain must be parenthesized, got:\n%s", got)
	}
}

func TestRenderIsIdenticalAcrossDocuments(t *testing.T) {
	// The driver carries no case data: only the mdfile default differs.
	a := Render("@local/mdtypst:0.1.0", "doc.md")
	b := Render("@local/mdtypst:0.1.0", "doc.md")
	if a != b {
		t.Error("Render is not deterministic")
	}
	c := Render("@local/mdtypst:0.1.0", "other.md")
	if strings.Replace(c, `"other.md"`, `"doc.md"`, 1) != a {
		t.Error("drivers differ by more than the mdfile default")
	}
}

func TestRenderBibliographyStyleIsOverridableAndDefaults(t *testing.T) {
	// A house style can forbid the citation form chicago-notes produces, and a
	// hardcoded style gave no way to comply. The key is optional: a document that
	// never sets it must render exactly as it did before this was introduced.
	got := Render("@local/mdtypst:0.1.0", "doc.md")

	if !strings.Contains(got, `if "bibliography-style" in meta { meta.at("bibliography-style") }`) {
		t.Errorf("driver must select bibliography-style when present, got:\n%s", got)
	}
	if !strings.Contains(got, `else { "chicago-notes" }`) {
		t.Errorf("driver must fall back to chicago-notes when absent, got:\n%s", got)
	}
	// The old unconditional form must be gone, or the override is dead code that
	// reads as working. This is the assertion that fails if someone "tidies" the
	// conditional back into a literal.
	if strings.Contains(got, `style: "chicago-notes"`) {
		t.Errorf("driver still hardcodes the style; the override cannot take effect:\n%s", got)
	}
}

// The default driver must not change because --body-file exists: it evaluates
// the body, and carries none of the body-file machinery.
func TestRenderDefaultHasNoBodyFileMachinery(t *testing.T) {
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	if !strings.Contains(got, "\n#body\n") {
		t.Errorf("default driver must evaluate #body:\n%s", got)
	}
	for _, bad := range []string{"show-source", BodyFunc, "mdtypst-cmarker-scope"} {
		if strings.Contains(got, bad) {
			t.Errorf("default driver contains body-file machinery %q", bad)
		}
	}
}

func TestRenderWithBodyImportImportsAndCallsTheBody(t *testing.T) {
	got := RenderWith("@local/mdtypst:0.1.0", "doc.md", Options{BodyImport: `gen/my "body".typ`})
	for _, want := range []string{
		`#import "gen/my \"body\".typ": ` + BodyFunc,
		"show-source: true",
		"#" + BodyFunc + "(",
		`read(sys.inputs.at("mdfile", default: "doc.md"))`,
		"split-fill(",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("body-file driver missing %q\n---\n%s", want, got)
		}
	}
	if strings.Contains(got, "\n#body\n") {
		t.Errorf("body-file driver must not also evaluate #body:\n%s", got)
	}
}

func TestGeneratorSourceSharesSubstitutionAndEmitsTheSource(t *testing.T) {
	got := GeneratorSource()
	for _, want := range []string{
		"#let split-fill(src)",
		`split-fill(read(sys.inputs.at("mdfile")))`,
		"show-source: true",
		"<mdtypst-body-source>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generator missing %q\n---\n%s", want, got)
		}
	}
}

func TestWriteBodyWrapsTheGeneratedTypstVerbatim(t *testing.T) {
	p := filepath.Join(t.TempDir(), "body.typ")
	const gen = "\n= H\n #metadata(3)<mdline>Para\\.\n"
	if err := WriteBody(p, gen); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "= ["+gen+"]\n") {
		t.Errorf("body file does not carry the generated Typst verbatim:\n%s", b)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(p), ".*.tmp")); len(left) != 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}
