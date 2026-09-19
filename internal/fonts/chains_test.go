package fonts

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/templates"
)

// chainRe captures the tuple body of `#let <name>-font = ("A", "B", …)`.
var chainRe = regexp.MustCompile(`(?m)^#let\s+([a-z-]+)\s*=\s*\(([^)]*)\)`)

// entryRe captures each quoted family inside a tuple.
var entryRe = regexp.MustCompile(`"([^"]*)"`)

// readChains parses the font tuples out of the EMBEDDED lib.typ — the same
// bytes the binary installs — so the assertion cannot be defeated by a stale
// working copy or a path that only resolves when the test runs from one
// directory.
func readChains(t *testing.T) map[string][]string {
	t.Helper()
	b, err := templates.FS.ReadFile("lib.typ")
	if err != nil {
		t.Fatal(err)
	}
	chains := map[string][]string{}
	for _, m := range chainRe.FindAllStringSubmatch(string(b), -1) {
		name := m[1]
		if !strings.HasSuffix(name, "-font") {
			continue
		}
		var entries []string
		for _, e := range entryRe.FindAllStringSubmatch(m[2], -1) {
			entries = append(entries, e[1])
		}
		chains[name] = entries
	}
	return chains
}

// isOrderedSubsequence reports whether want appears inside have in order,
// allowing other entries (the generic fallbacks) in between.
func isOrderedSubsequence(want, have []string) bool {
	i := 0
	for _, h := range have {
		if i < len(want) && strings.EqualFold(strings.TrimSpace(want[i]), strings.TrimSpace(h)) {
			i++
		}
	}
	return i == len(want)
}

// TestRolesMatchTemplateChains ties the role table to the template it claims to
// describe. Nothing else does, and drift is silent in both directions:
//
//   - A Roles entry ABSENT from the chain is the dangerous one. typst never
//     looks for a family the template does not name, so it never reports it
//     unresolved, so UnsatisfiedRoles finds an entry "not in the unresolved
//     list" and calls the role satisfied — forever, whatever is installed. The
//     gate is off for that role and nothing says so.
//   - A chain entry missing from Roles only makes the preflight stricter than
//     it needs to be, which is visible as a false warning.
//
// Order matters too: Roles documents preference, and a table listing a
// lower-preference face first would report a role "found" on the wrong one.
func TestRolesMatchTemplateChains(t *testing.T) {
	chains := readChains(t)
	if len(chains) == 0 {
		t.Fatal("parsed no font chains from the embedded lib.typ: the `#let x-font = (…)` shape this test keys on has changed")
	}

	for _, r := range Roles {
		chain, ok := chains[r.Chain]
		if !ok {
			t.Errorf("role %q names chain %q, which lib.typ does not define (chains found: %v)",
				r.Label, r.Chain, keys(chains))
			continue
		}
		if !isOrderedSubsequence(r.Fonts, chain) {
			t.Errorf("role %q lists %v, which is not an ordered subsequence of %s = %v.\n"+
				"A role font the template never names is never looked for by typst, so UnsatisfiedRoles would report %q satisfied no matter what is installed.",
				r.Label, r.Fonts, r.Chain, chain, r.Label)
		}
	}
}

// Every chain in the template should be covered by some role, or a whole
// typographic role is unguarded.
func TestEveryTemplateChainHasARole(t *testing.T) {
	covered := map[string]bool{}
	for _, r := range Roles {
		covered[r.Chain] = true
	}
	for name := range readChains(t) {
		if !covered[name] {
			t.Errorf("lib.typ defines %s but no Role covers it: that role is unguarded by check and by --strict-fonts", name)
		}
	}
}

// The subsequence helper is the whole assertion, so it gets its own teeth.
func TestIsOrderedSubsequence(t *testing.T) {
	cases := []struct {
		want, have []string
		ok         bool
	}{
		{[]string{"A", "B"}, []string{"A", "B", "Georgia"}, true},
		{[]string{"A", "B"}, []string{"A", "X", "B", "Georgia"}, true},
		{[]string{"a", "b"}, []string{"A", "B"}, true},           // case-insensitive
		{[]string{"B", "A"}, []string{"A", "B"}, false},          // wrong order
		{[]string{"A", "C"}, []string{"A", "B"}, false},          // absent entry
		{[]string{"Equity A"}, []string{"Equity A Caps"}, false}, // not a substring match
	}
	for _, c := range cases {
		if got := isOrderedSubsequence(c.want, c.have); got != c.ok {
			t.Errorf("isOrderedSubsequence(%v, %v) = %v, want %v", c.want, c.have, got, c.ok)
		}
	}
}

func keys(m map[string][]string) string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return fmt.Sprint(ks)
}
