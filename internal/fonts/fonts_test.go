package fonts

import (
	"strings"
	"testing"
)

// A stand-in for a template's chains, so the tests below are about the
// resolution rules and not about whatever the bundled template happens to
// name today. That coupling is what the old hardcoded role table was.
var testChains = []Chain{
	{Role: "body", Families: []string{"Libertinus Serif", "Georgia", "Times New Roman"}},
	{Role: "heading", Families: []string{"Source Sans 3", "Arial"}},
	{Role: "mono", Families: []string{"DejaVu Sans Mono", "Courier New"}},
}

func missingFor(installed []string) []string { return Missing(Resolve(testChains, installed)) }

func TestMissingRoles(t *testing.T) {
	// Only the body chain has anything installed.
	got := missingFor([]string{"Georgia"})
	if len(got) != 2 {
		t.Fatalf("Missing = %v, want 2 roles (heading-font, mono-font)", got)
	}
}

func TestNoneMissingWhenEachRoleSatisfied(t *testing.T) {
	installed := []string{"libertinus serif", "SOURCE SANS 3", "DejaVu Sans Mono"}
	if got := missingFor(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none (each role has a font, case-insensitive)", got)
	}
}

func TestRoleSatisfiedByALaterChainEntry(t *testing.T) {
	// Nothing preferred is installed, but each chain's fallback is.
	installed := []string{"Georgia", "Arial", "Courier New"}
	if got := missingFor(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none: every chain has a later entry installed", got)
	}
}

// Position is the fact that holds against any template, so it has to be right.
func TestResolveReportsWhereInTheChainTheFamilyCameFrom(t *testing.T) {
	got := Resolve(testChains, []string{"Times New Roman", "Arial"})
	if got[0].Family != "Times New Roman" || got[0].Position != 3 {
		t.Errorf("body resolved to %q at %d, want \"Times New Roman\" at 3", got[0].Family, got[0].Position)
	}
	if got[1].Family != "Arial" || got[1].Position != 2 {
		t.Errorf("heading resolved to %q at %d, want \"Arial\" at 2", got[1].Family, got[1].Position)
	}
	if got[2].Family != "" || got[2].Position != 0 {
		t.Errorf("mono resolved to %q at %d, want nothing at 0", got[2].Family, got[2].Position)
	}
}

// SubstitutionNote is what a caller sees on a normal compile, so it has to
// name every family, stay empty when nothing was substituted, and — the part
// that matters — stop short of claiming what the text was rendered in. typst
// does not report that, and a chain that fell through to nothing produces the
// same lines as one whose fallback worked.
func TestSubstitutionNote(t *testing.T) {
	if got := SubstitutionNote(nil, NoteContext{Produced: true}); got != "" {
		t.Errorf("SubstitutionNote(nil) = %q, want empty", got)
	}
	got := SubstitutionNote([]string{"libertinus serif", "georgia"}, NoteContext{Produced: true})
	for _, want := range []string{"libertinus serif", "georgia", "mdtypst check"} {
		if !strings.Contains(got, want) {
			t.Errorf("SubstitutionNote missing %q; got %q", want, got)
		}
	}
	if strings.Contains(got, "was rendered in another face") {
		t.Errorf("note still claims to know the substituted face: %q", got)
	}
}

// A PDF that was never written cannot have been rendered in anything.
func TestSubstitutionNoteAdaptsWhenNoPDFWasProduced(t *testing.T) {
	got := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: false})
	if !strings.Contains(got, "no PDF was written") {
		t.Errorf("note should say no PDF exists; got %q", got)
	}
	if strings.Contains(got, "falls through") {
		t.Errorf("note should not describe rendering when nothing was rendered; got %q", got)
	}
}

// A family name may contain a comma, so an unquoted `", "` join makes one
// family indistinguishable from two.
func TestSubstitutionNoteQuotesFamilies(t *testing.T) {
	got := SubstitutionNote([]string{"Frutiger 45, Light"}, NoteContext{Produced: true})
	if !strings.Contains(got, `"Frutiger 45, Light"`) {
		t.Errorf("families must be quoted; got %q", got)
	}
}

// RequireUnresolved needs no knowledge of the template at all, which is why it
// is the gate that still works when a template's chains could not be read.
func TestRequireUnresolved(t *testing.T) {
	unresolved := []string{"libertinus serif", "georgia"}
	if got := RequireUnresolved(unresolved, nil); got != nil {
		t.Errorf("no requirements should yield no failures; got %v", got)
	}
	// typst lowercases the names it echoes back, so matching must ignore case.
	got := RequireUnresolved(unresolved, []string{"Libertinus Serif", "Source Sans 3"})
	if len(got) != 1 || got[0] != "Libertinus Serif" {
		t.Errorf("RequireUnresolved = %v, want [Libertinus Serif]", got)
	}
	// A family that resolved is not a failure.
	if got := RequireUnresolved(unresolved, []string{"Source Sans 3"}); len(got) != 0 {
		t.Errorf("RequireUnresolved = %v, want none", got)
	}
}

// UnsatisfiedRoles is the exact, wording-DEPENDENT half of the gate. With
// Resolve comparing whole names the two halves agree on the machine that first
// split them, but they still answer different questions and both remain
// load-bearing:
//
//   - Missing asks what `typst fonts` lists. It misses a family that is listed
//     yet failed to load at compile time, or one the compile could not see
//     because it ran with a different font path.
//   - UnsatisfiedRoles asks what the compile actually reported. It goes
//     vacuously quiet if a typst rewording empties the parsed list, which is
//     precisely when Missing is the floor.
func TestUnsatisfiedRolesReportsARoleWhoseWholeChainWasUnresolved(t *testing.T) {
	// typst looked for every body-chain entry and found none — whatever
	// `typst fonts` may have listed.
	unresolved := []string{"libertinus serif", "georgia", "times new roman"}
	got := UnsatisfiedRoles(testChains, unresolved)
	if len(got) != 1 || got[0] != "body-font" {
		t.Fatalf("UnsatisfiedRoles = %v, want [body-font]", got)
	}
}

// The half that is not the floor must still catch what the floor cannot: a
// family `typst fonts` lists but the compile could not resolve.
func TestUnsatisfiedRolesCatchesWhatTheInstalledListCannot(t *testing.T) {
	installed := []string{"Libertinus Serif", "Source Sans 3", "DejaVu Sans Mono"}
	if got := missingFor(installed); len(got) != 0 {
		t.Fatalf("fixture broken: Missing = %v, want none", got)
	}
	// ...yet the compile reported every body entry unresolvable.
	got := UnsatisfiedRoles(testChains, []string{"libertinus serif", "georgia", "times new roman"})
	if len(got) != 1 || got[0] != "body-font" {
		t.Fatalf("UnsatisfiedRoles = %v, want [body-font]: the installed list cannot see this", got)
	}
}

func TestUnsatisfiedRolesAcceptsAResolvedChainEntry(t *testing.T) {
	// The first entry of each chain is unresolved but a later one is not, so
	// every role fell back within its own chain and is satisfied.
	if got := UnsatisfiedRoles(testChains, []string{"libertinus serif", "source sans 3", "dejavu sans mono"}); len(got) != 0 {
		t.Fatalf("UnsatisfiedRoles = %v, want none: each chain has a later entry that resolved", got)
	}
	// Nothing unresolved at all: every role is satisfied.
	if got := UnsatisfiedRoles(testChains, nil); len(got) != 0 {
		t.Errorf("UnsatisfiedRoles(nil) = %v, want none", got)
	}
}

// Whole-name, case-insensitive matching is the point: a longer installed name
// must not stand in for the chain entry it contains.
func TestUnsatisfiedRolesMatchesWholeNames(t *testing.T) {
	// "Libertinus Serif Display" appearing as an unresolved family says
	// nothing about "Libertinus Serif", and the reverse is equally true.
	got := UnsatisfiedRoles(testChains, []string{"LIBERTINUS SERIF", "Georgia", "times new roman"})
	if len(got) == 0 || got[0] != "body-font" {
		t.Errorf("case-insensitive whole-name match failed: %v", got)
	}
}

// The note must not send a user of a custom template to a report about the
// bundled one. `mdtypst check -t` reports on whichever template it is given,
// so the pointer names it.
func TestSubstitutionNotePointerFollowsTheTemplate(t *testing.T) {
	bundled := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: true})
	if !strings.Contains(bundled, "mdtypst check") || strings.Contains(bundled, "-t ") {
		t.Errorf("bundled note should point at plain check; got %q", bundled)
	}
	custom := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: true, Template: "./house.typ"})
	if !strings.Contains(custom, "mdtypst check -t ./house.typ") {
		t.Errorf("custom-template note should point at check FOR THAT TEMPLATE; got %q", custom)
	}
}

// N1. Resolve used to substring-match the joined `typst fonts` output, so a
// longer installed family satisfied the shorter chain entry it contains. That
// made Missing — the half of --strict-fonts that survives a typst rewording —
// reinstate the very defect it is a floor against: reword one noun so the
// diagnostic parser goes quiet, and the gate collapses onto Missing and passes
// a PDF set in a face the template never named. MEASURED on typst 0.15.1 with
// the Equity A / Equity A Caps pair, both of which `typst fonts` really lists
// on a machine carrying that family.
func TestMissingRejectsALongerFamilyThatMerelyContainsTheChainEntry(t *testing.T) {
	installed := []string{"Libertinus Serif Display", "Source Sans 3", "DejaVu Sans Mono"}
	got := missingFor(installed)
	found := false
	for _, m := range got {
		if m == "body-font" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Missing = %v, want body-font among them: %q is a different family from %q",
			got, "Libertinus Serif Display", "Libertinus Serif")
	}
}

// The converse: the exact name, in any case and with stray whitespace, still
// satisfies the role. Whole names must not mean case-sensitive.
func TestMissingAcceptsTheExactFamilyInAnyCase(t *testing.T) {
	installed := []string{"LIBERTINUS SERIF", "source sans 3", "  DejaVu Sans Mono  "}
	if got := missingFor(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none", got)
	}
}

// Table and Warn share Resolve, so the change reaches `mdtypst check` too.
func TestTableAndWarnFollowWholeNameMatching(t *testing.T) {
	installed := []string{"Libertinus Serif Display", "Source Sans 3", "DejaVu Sans Mono"}
	resolved := Resolve(testChains, installed)

	w := Warn(resolved)
	if !strings.Contains(w, "body-font") {
		t.Errorf("Warn should flag body-font when only a longer family is installed; got %q", w)
	}

	tbl := Table(resolved)
	// The body row must offer the chain rather than claim a family was found.
	if !strings.Contains(tbl, "Libertinus Serif / Georgia") {
		t.Errorf("Table should show the body chain as missing; got:\n%s", tbl)
	}
	// A role that genuinely resolved still reports its font and its position.
	if !strings.Contains(tbl, "Source Sans 3") || !strings.Contains(tbl, "1st of 2") {
		t.Errorf("Table should report the resolved heading font and where it sits; got:\n%s", tbl)
	}
}
