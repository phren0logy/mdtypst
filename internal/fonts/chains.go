package fonts

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"charm.land/lipgloss/v2/table"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/ui"
	"github.com/phren0logy/mdtypst/templates"
)

// Chain is one typographic role and the families a template offers for it, in
// preference order: a `#let <role>-font = ("A", "B", …)` binding.
//
// The chain is never declared in this package. It is read at runtime out of
// whichever template the compile resolved to, so there is no second copy to
// drift and a user's own template is checked against ITS chain rather than
// against ours.
//
// The predecessor of this type was a hardcoded table of four commercial
// families. It described the bundled template and nothing else, which meant
// `mdtypst check` and `--strict-fonts` reported that table's verdict for a
// document compiled with `-t ./house.typ` — a report about a template the user
// was not using, and one that could only ever be reassuring, since a family the
// template never names is a family typst never looks for and therefore never
// reports missing.
type Chain struct {
	// Role is the binding's stem: `body`, `heading`, `title`, `mono`, or
	// whatever a user's template happens to call its own.
	Role string
	// Families is the chain, in the order the template wrote it.
	Families []string
}

// Label is how a role is named in a table or a warning.
func (c Chain) Label() string { return c.Role + "-font" }

// chainRe matches a `#let <role>-font = (…)` binding, or the one-element form
// where a bare string stands in for a tuple.
//
// Deliberately permissive, and it never fails: a template is a file a user may
// write, and leading indentation, a trailing `// comment`, a bare string, and a
// tuple broken across lines are all ordinary Typst that a first draft reaches
// for. A binding this does not recognise simply does not appear in the result,
// and the caller says so rather than refusing.
var chainRe = regexp.MustCompile(`(?m)^[ \t]*#let[ \t]+([A-Za-z][\w-]*)-font[ \t]*=[ \t]*(\([^)]*\)|"[^"\n]*")`)

// entryRe captures each quoted family inside a binding's value.
var entryRe = regexp.MustCompile(`"([^"\n]*)"`)

// ParseChains reads the per-role font chains out of Typst source.
//
// Order is the order of the bindings in the file, so a table built from the
// result reads the way the template does.
func ParseChains(source string) []Chain {
	var chains []Chain
	for _, m := range chainRe.FindAllStringSubmatch(source, -1) {
		var families []string
		for _, e := range entryRe.FindAllStringSubmatch(m[2], -1) {
			if f := strings.TrimSpace(e[1]); f != "" {
				families = append(families, f)
			}
		}
		if len(families) == 0 {
			continue
		}
		chains = append(chains, Chain{Role: m[1], Families: families})
	}
	return chains
}

// Resolved is one role's outcome: what the template offered, and what this
// machine actually has.
type Resolved struct {
	Chain
	// Family is the first family of the chain that is installed, or "" when
	// none of them is — in which case typst substitutes one of its own
	// embedded faces and the document is not the one the template describes.
	Family string
	// Position is Family's 1-based place in the chain, or 0 when nothing
	// resolved. It is the fact that needs no judgement about the chain: "2nd
	// of 4" is verifiable against any template at all.
	Position int
}

// Resolve reports, for each chain, the first family of it that is installed.
//
// Matching is on the WHOLE family name, case-insensitively, which is what typst
// does. It used to be a substring search, which meant an installed
// "Equity A Caps" satisfied a chain naming "Equity A" — and MEASURED on typst
// 0.15.1, a machine carrying the Caps variant without the text variant produces
// a PDF whose body is LibertinusSerif-Regular while every role reports found.
// `typst fonts` prints one exact family per line, so a substring match buys
// nothing: it only ever let a longer, different family stand in for the one
// asked for.
func Resolve(chains []Chain, installed []string) []Resolved {
	have := make(map[string]bool, len(installed))
	for _, i := range installed {
		have[strings.ToLower(strings.TrimSpace(i))] = true
	}
	out := make([]Resolved, 0, len(chains))
	for _, c := range chains {
		r := Resolved{Chain: c}
		for i, f := range c.Families {
			if have[strings.ToLower(strings.TrimSpace(f))] {
				r.Family, r.Position = f, i+1
				break
			}
		}
		out = append(out, r)
	}
	return out
}

// Missing returns the labels of roles that resolved to nothing the template
// names — the one verdict that is provable rather than a matter of taste.
//
// It reads `typst fonts` rather than typst's diagnostics, so it is independent
// of the wording this repo has to parse elsewhere. That is why the gate keeps
// it alongside the exact-but-wording-dependent UnsatisfiedRoles: a typst
// rewording degrades the gate to a sound check instead of to a hole.
func Missing(resolved []Resolved) []string {
	var miss []string
	for _, r := range resolved {
		if r.Family == "" {
			miss = append(miss, r.Label())
		}
	}
	return miss
}

// UnsatisfiedRoles returns the labels of roles for which typst could not find a
// single family of the chain, given the families it reported as unresolvable.
//
// This is the exact answer Missing only approximates, and it needs no new data
// source: typst looked for every family the template named and said so when it
// could not find one. A role is satisfied exactly when some entry of its chain
// is absent from that list. Names are compared whole and case-insensitively —
// typst echoes the family back lowercased.
func UnsatisfiedRoles(chains []Chain, unresolved []string) []string {
	miss := make(map[string]bool, len(unresolved))
	for _, u := range unresolved {
		miss[strings.ToLower(strings.TrimSpace(u))] = true
	}
	var unsatisfied []string
	for _, c := range chains {
		found := false
		for _, f := range c.Families {
			if !miss[strings.ToLower(strings.TrimSpace(f))] {
				found = true
				break
			}
		}
		if !found {
			unsatisfied = append(unsatisfied, c.Label())
		}
	}
	return unsatisfied
}

// Table renders each role, the family it will actually be set in, where that
// family sits in the chain, and the status.
//
// The POSITION is on every line because it is the fact that holds for any
// template: "1st of 3" says the preferred face was found, "3rd of 3" says the
// chain fell all the way through to its last resort, and neither claim needs
// this package to know anything about the template's intentions.
func Table(resolved []Resolved) string {
	t := table.New().Headers("Role", "Font", "Of chain", "Status")
	for _, r := range resolved {
		if r.Family == "" {
			t.Row(r.Label(), strings.Join(r.Families, " / "), ordinal(0, len(r.Families)),
				ui.Err.Render(ui.Cross+" missing"))
			continue
		}
		t.Row(r.Label(), r.Family, ordinal(r.Position, len(r.Families)),
			ui.OK.Render(ui.Check+" found"))
	}
	return t.String()
}

func ordinal(position, length int) string {
	if position == 0 {
		return "none of " + itoa(length)
	}
	suffix := "th"
	switch position {
	case 1:
		suffix = "st"
	case 2:
		suffix = "nd"
	case 3:
		suffix = "rd"
	}
	return itoa(position) + suffix + " of " + itoa(length)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// Warn returns a one-line warning if any role resolved to nothing, or "".
func Warn(resolved []Resolved) string {
	miss := Missing(resolved)
	if len(miss) == 0 {
		return ""
	}
	return ui.Err.Render("no installed font for: " + strings.Join(miss, ", "))
}

// Source records where a template's chains were read from, and what could not
// be established about them. It is returned even when no chain was found, so a
// caller can say "not checked" rather than "nothing missing".
type Source struct {
	// Path is the file the chains came from, or "" when none was read. For
	// the bundled template it is the embedded name rather than a location on
	// disk, because the embedded bytes are what the binary installs.
	Path string
	// Warnings is everything the read could not establish, in the words it
	// says out loud. Never a refusal: a user may bring a template this
	// package cannot read, and a check that refused whatever it had not seen
	// before would be the reason they stopped using the check.
	Warnings []string
}

// TemplateChains reads the font chains out of the template a compile resolved
// to, rather than out of a table in this package.
//
// mdDir is the markdown's directory, which is also the generated driver's, and
// so the directory a local template's import path is relative to.
//
// Three cases, and only one of them can be read:
//
//   - The bundled template. Read from the EMBEDDED package — the same bytes the
//     binary installs — so the answer cannot be defeated by a stale installed
//     copy, by a working directory, or by a package cache pkgcache has not got
//     to yet.
//   - A Typst package (`@namespace/name:version`). Its chain is not somewhere
//     this package can read it without reimplementing typst's package
//     resolution, so the run says the typefaces were not checked.
//   - A local `.typ` file. Read from that file. If the file names no chain but
//     a `lib.typ` sits beside it, that is read too: the bundled template splits
//     its constants into `lib.typ`, so a user who customised by copying the
//     package has a `template.typ` whose chains live next door.
func TemplateChains(ref templateref.Ref, mdDir string) ([]Chain, Source) {
	if ref.IsBundled() {
		return chainsFromBundle()
	}
	if strings.HasPrefix(ref.Import, "@") {
		return nil, Source{Warnings: []string{
			"this document compiles against the Typst package " + ref.Import +
				", whose font chain is not on disk where mdtypst can read it, so the typefaces were not checked",
		}}
	}

	path := ref.Import
	if !filepath.IsAbs(path) {
		path = filepath.Join(mdDir, filepath.FromSlash(ref.Import))
	}
	source, err := readFile(path)
	if err != nil {
		return nil, Source{Warnings: []string{
			"the template " + path + " could not be read, so the typefaces were not checked: " + err.Error(),
		}}
	}
	if chains := ParseChains(source); len(chains) > 0 {
		return chains, Source{Path: path}
	}

	// The template.typ/lib.typ split the bundled package uses, in a copy.
	lib := filepath.Join(filepath.Dir(path), "lib.typ")
	if lib != path {
		if libSource, err := readFile(lib); err == nil {
			if chains := ParseChains(libSource); len(chains) > 0 {
				return chains, Source{Path: lib}
			}
		}
	}
	return nil, Source{Path: path, Warnings: []string{
		"no font chain could be read from " + path + ", so the typefaces were not checked. " +
			`mdtypst reads ` + "`" + `#let <role>-font = ("Family", …)` + "`" +
			" bindings; a template that sets its fonts another way is not a fault, only unverifiable from here",
	}}
}

// BundledChains is the bundled template's own chains, read from the embedded
// package. It is what `--require-font` completes against, and what a caller
// with no document in hand falls back to.
func BundledChains() []Chain {
	chains, _ := chainsFromBundle()
	return chains
}

func chainsFromBundle() ([]Chain, Source) {
	var chains []Chain
	var warnings []string
	// lib.typ first: that is where the bundled package keeps its chains, and
	// a role defined in both files should read the way the template does.
	for _, name := range []string{"lib.typ", "template.typ"} {
		b, err := templates.FS.ReadFile(name)
		if err != nil {
			warnings = append(warnings, "the bundled template's "+name+" could not be read from the binary: "+err.Error())
			continue
		}
		chains = append(chains, ParseChains(string(b))...)
	}
	chains = dedupeByRole(chains)
	if len(chains) == 0 {
		warnings = append(warnings, "no font chain could be read from the bundled template, so the typefaces were not checked")
	}
	return chains, Source{Path: "@local/mdtypst:" + templateref.Version, Warnings: warnings}
}

// dedupeByRole keeps the first binding for each role. Typst's own rule is the
// opposite — a later `#let` shadows an earlier one — but the two files here are
// separate modules rather than one scope, so there is no shadowing to model:
// this only guards against the same role appearing in both files, where the
// one in lib.typ is the one the template imports.
func dedupeByRole(chains []Chain) []Chain {
	seen := make(map[string]bool, len(chains))
	out := chains[:0:0]
	for _, c := range chains {
		if seen[c.Role] {
			continue
		}
		seen[c.Role] = true
		out = append(out, c)
	}
	return out
}

// readFile is a variable so a test can drive the unreadable-template branch
// without arranging an unreadable file, which is not portable.
var readFile = func(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

// helperRe matches a `#let signature-block(...)` or `#let appendix(...)`
// definition. Same permissiveness as chainRe: indentation and a trailing
// comment are ordinary Typst.
var helperRe = regexp.MustCompile(`(?m)^[ \t]*#let[ \t]+(signature-block|appendix)[ \t]*[(=]`)

// ShadowedHelpers returns the driver-supplied helpers a user template defines
// for itself and therefore does NOT get to supply.
//
// **The silent failure this names.** mdtypst's generated driver imports
// `template` from whatever the document's `template:` key resolves to, but
// imports `signature-block` and `appendix` from the bundled `@local/mdtypst`
// package, always — see internal/driver. That is deliberate and it is what lets
// a user template export only `template`. The consequence is that a template
// which redefines either helper is redefining something the driver never asks
// it for: the document renders with the BUNDLED helper's wording and defaults,
// at exit 0, with nothing said.
//
// The cost is not cosmetic. A house template whose `signature-block` carries a
// particular closing, or whose `appendix` carries a particular heading, is
// recording a convention; a document compiled through mdtypst silently gets the
// generic one instead. The remedy is a frontmatter key — `signature.closing:`
// and `appendix-title:` both reach the bundled helper — and a warning is how a
// user finds that out before signing something.
//
// Reported for local-file templates only. A `@package` template's source is not
// somewhere this can read, and the bundled template is the one supplying the
// helpers, so neither can shadow anything.
func ShadowedHelpers(ref templateref.Ref, mdDir string) []string {
	if ref.IsBundled() || strings.HasPrefix(ref.Import, "@") {
		return nil
	}
	path := ref.Import
	if !filepath.IsAbs(path) {
		path = filepath.Join(mdDir, filepath.FromSlash(ref.Import))
	}

	seen := map[string]bool{}
	var found []string
	// The template file and, as with the chains, a `lib.typ` beside it — which
	// is where a copy of the bundled package keeps exactly these two.
	for _, candidate := range []string{path, filepath.Join(filepath.Dir(path), "lib.typ")} {
		source, err := readFile(candidate)
		if err != nil {
			continue
		}
		for _, m := range helperRe.FindAllStringSubmatch(source, -1) {
			if seen[m[1]] {
				continue
			}
			seen[m[1]] = true
			found = append(found, m[1])
		}
	}
	sort.Strings(found)
	return found
}

// ShadowedHelperNote renders ShadowedHelpers as the one line a user needs, or
// "" when there is nothing to say.
func ShadowedHelperNote(helpers []string) string {
	if len(helpers) == 0 {
		return ""
	}
	remedies := map[string]string{
		"signature-block": "`signature: { closing: \"...\" }`",
		"appendix":        "`appendix-title: \"...\"`",
	}
	var keys []string
	for _, h := range helpers {
		if r, ok := remedies[h]; ok {
			keys = append(keys, r)
		}
	}
	msg := "this template defines " + strings.Join(helpers, " and ") +
		", but the generated driver imports " + pluralHelper(len(helpers)) +
		" from the bundled @local/mdtypst package, so the template's own version is never called"
	if len(keys) > 0 {
		msg += " — set " + strings.Join(keys, " and ") + " in the document's frontmatter to carry the wording across"
	}
	return ui.Info.Render("note: " + msg)
}

func pluralHelper(n int) string {
	if n == 1 {
		return "it"
	}
	return "them"
}
