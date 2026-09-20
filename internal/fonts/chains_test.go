package fonts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/templateref"
)

// The parser is the whole mechanism: everything downstream is arithmetic on
// what it returns, and a binding it fails to read is a role that silently drops
// out of the count rather than one that reports a problem. So it is tested
// against the spellings an ordinary Typst file actually uses — a user writes
// the template, and a first draft reaches for all of these.
func TestParseChainsReadsTheSpellingsATemplateActuallyUses(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   []Chain
	}{
		{
			"a plain tuple",
			`#let body-font = ("Equity OT A", "Georgia")`,
			[]Chain{{"body", []string{"Equity OT A", "Georgia"}}},
		},
		{
			"leading indentation and a trailing comment",
			"  #let heading-font = (\"Source Sans 3\", \"Arial\") // sans roles\n",
			[]Chain{{"heading", []string{"Source Sans 3", "Arial"}}},
		},
		{
			"a bare string in place of a one-element tuple",
			`#let mono-font = "DejaVu Sans Mono"`,
			[]Chain{{"mono", []string{"DejaVu Sans Mono"}}},
		},
		{
			"a tuple broken across lines",
			"#let title-font = (\n  \"Source Sans 3\",\n  \"Arial\",\n)\n",
			[]Chain{{"title", []string{"Source Sans 3", "Arial"}}},
		},
		{
			"a hyphenated role name",
			`#let cover-title-font = ("Source Sans 3")`,
			[]Chain{{"cover-title", []string{"Source Sans 3"}}},
		},
		{
			"several bindings keep the template's own order",
			"#let body-font = (\"A\")\n#let heading-font = (\"B\")\n",
			[]Chain{{"body", []string{"A"}}, {"heading", []string{"B"}}},
		},
		{
			"a binding that is not a font chain is ignored",
			"#let margin-x = 1.5in\n#let link-color = rgb(\"#0563C1\")\n",
			nil,
		},
		{
			"an empty tuple names no family, so there is no role to check",
			`#let body-font = ()`,
			nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParseChains(c.source)
			if len(got) != len(c.want) {
				t.Fatalf("ParseChains = %+v, want %+v", got, c.want)
			}
			for i := range got {
				if got[i].Role != c.want[i].Role {
					t.Errorf("chain %d role = %q, want %q", i, got[i].Role, c.want[i].Role)
				}
				if strings.Join(got[i].Families, "|") != strings.Join(c.want[i].Families, "|") {
					t.Errorf("chain %d families = %v, want %v", i, got[i].Families, c.want[i].Families)
				}
			}
		})
	}
}

// The bundled template must be readable by the parser that checks it. Nothing
// else ties the two together, and the failure is silent in the direction that
// matters: a chain the parser cannot see is a role that reports nothing,
// forever, whatever is installed.
func TestBundledChainsAreReadable(t *testing.T) {
	chains := BundledChains()
	if len(chains) == 0 {
		t.Fatal("no font chain could be parsed out of the embedded bundled template: the `#let <role>-font = (…)` shape the parser keys on has changed")
	}
	for _, want := range []string{"body", "heading", "title", "mono"} {
		found := false
		for _, c := range chains {
			if c.Role == want {
				found = true
				if len(c.Families) == 0 {
					t.Errorf("bundled chain %s-font names no family", want)
				}
			}
		}
		if !found {
			t.Errorf("the bundled template no longer defines %s-font; `mdtypst check` would stop reporting that role", want)
		}
	}
}

// Every family the bundled template's chains name must be a family typst could
// plausibly be asked for — in particular, no entry may be empty, because an
// empty family silently satisfies nothing and is invisible in the table.
func TestBundledChainsNameNoEmptyFamily(t *testing.T) {
	for _, c := range BundledChains() {
		for i, f := range c.Families {
			if strings.TrimSpace(f) == "" {
				t.Errorf("%s names an empty family at position %d", c.Label(), i+1)
			}
		}
	}
}

// TemplateChains is the whole point of the redesign: the chains come from the
// template the compile resolved to, not from a table in this package. A user
// template gets its OWN chain read.
func TestTemplateChainsReadsAUserTemplate(t *testing.T) {
	dir := t.TempDir()
	tpl := filepath.Join(dir, "house.typ")
	source := "#let body-font = (\"Palatino\", \"Georgia\")\n#let heading-font = (\"Futura\")\n" +
		"#let template(..rest, body) = { body }\n"
	if err := os.WriteFile(tpl, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	ref, err := templateref.Resolve(tpl, dir)
	if err != nil {
		t.Fatal(err)
	}

	chains, src := TemplateChains(ref, dir)
	if len(chains) != 2 {
		t.Fatalf("TemplateChains = %+v, want the two chains house.typ declares", chains)
	}
	if chains[0].Families[0] != "Palatino" {
		t.Errorf("read %q as the preferred body face, want Palatino — the BUNDLED template's chain was reported instead", chains[0].Families[0])
	}
	if len(src.Warnings) != 0 {
		t.Errorf("a readable template should produce no warning; got %v", src.Warnings)
	}
}

// A user who customised by copying the bundled package has a template.typ
// whose chains live in the lib.typ beside it. Following that is the difference
// between checking their template and reporting that it could not be read.
func TestTemplateChainsFollowsASiblingLib(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lib.typ"),
		[]byte("#let body-font = (\"Palatino\")\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tpl := filepath.Join(dir, "template.typ")
	if err := os.WriteFile(tpl,
		[]byte("#import \"lib.typ\": *\n#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ref, err := templateref.Resolve(tpl, dir)
	if err != nil {
		t.Fatal(err)
	}

	chains, _ := TemplateChains(ref, dir)
	if len(chains) != 1 || chains[0].Families[0] != "Palatino" {
		t.Fatalf("TemplateChains = %+v, want the sibling lib.typ's body chain", chains)
	}
}

// The bundled ref reads the EMBEDDED package — the same bytes the binary
// installs — so the answer cannot be defeated by a stale installed copy or by
// the working directory the command happened to run from.
func TestTemplateChainsReadsTheBundledTemplateFromTheBinary(t *testing.T) {
	ref, err := templateref.Resolve("", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !ref.IsBundled() {
		t.Fatalf("fixture broken: %+v is not the bundled ref", ref)
	}
	chains, src := TemplateChains(ref, t.TempDir())
	if len(chains) == 0 {
		t.Fatal("the bundled template's chains could not be read")
	}
	if src.Path != "@local/mdtypst:"+templateref.Version {
		t.Errorf("source path = %q, want the package spec", src.Path)
	}
}

// A Typst package other than the bundled one cannot be read from here without
// reimplementing typst's package resolution. It must SAY that rather than
// return an empty chain list a caller could read as "nothing missing".
func TestTemplateChainsWarnsOnAPackageItCannotRead(t *testing.T) {
	ref, err := templateref.Resolve("@preview/some-template:1.0.0", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chains, src := TemplateChains(ref, t.TempDir())
	if len(chains) != 0 {
		t.Errorf("a foreign package's chains cannot be read; got %+v", chains)
	}
	if len(src.Warnings) == 0 {
		t.Fatal("an unreadable template must produce a warning: an empty chain list read as a clean bill is the failure this whole module exists to prevent")
	}
	if !strings.Contains(src.Warnings[0], "@preview/some-template:1.0.0") {
		t.Errorf("the warning should name the template; got %q", src.Warnings[0])
	}
}

// A local template that declares no chain at all — one that sets its fonts some
// way this parser does not model. Not a fault, and not a refusal: a warning.
func TestTemplateChainsWarnsOnATemplateWithNoChains(t *testing.T) {
	dir := t.TempDir()
	tpl := filepath.Join(dir, "plain.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = { body }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ref, err := templateref.Resolve(tpl, dir)
	if err != nil {
		t.Fatal(err)
	}
	chains, src := TemplateChains(ref, dir)
	if len(chains) != 0 {
		t.Errorf("got %+v, want no chain", chains)
	}
	if len(src.Warnings) == 0 {
		t.Fatal("a template with no readable chain must say so")
	}
}

// And a template that is not there at all.
func TestTemplateChainsWarnsOnAnUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	ref, err := templateref.Resolve(filepath.Join(dir, "absent.typ"), dir)
	if err != nil {
		t.Fatal(err)
	}
	chains, src := TemplateChains(ref, dir)
	if len(chains) != 0 || len(src.Warnings) == 0 {
		t.Fatalf("an unreadable template must warn and report no chain; got %+v / %v", chains, src.Warnings)
	}
}
