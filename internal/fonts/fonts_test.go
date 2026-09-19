package fonts

import (
	"strings"
	"testing"
)

func TestMissingRoles(t *testing.T) {
	// Only the body font present (the generics don't count toward a role).
	installed := []string{"Arial", "Equity OT A", "Georgia"}
	got := Missing(installed)
	// Headings, Cover title, and Monospace have no Butterick font installed.
	if len(got) != 3 {
		t.Fatalf("Missing = %v, want 3 roles", got)
	}
}

func TestNoneMissingWhenEachRoleSatisfied(t *testing.T) {
	installed := []string{"equity ot a", "CONCOURSE OT 3", "Concourse 6 Caps", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none (each role has a font, case-insensitive)", got)
	}
}

func TestTitleRoleSatisfiedByFallback(t *testing.T) {
	// The caps font "Concourse 6 Caps" is absent but the OT-weight fallback
	// "Concourse OT 4" is present → the Cover title role is satisfied.
	installed := []string{"Equity OT A", "Concourse OT 3", "Concourse OT 4", "Triplicate OT B"}
	for _, m := range Missing(installed) {
		if m == "Cover title" {
			t.Error("Cover title should be satisfied by the Concourse OT 4 fallback")
		}
	}
}

// SubstitutionNote is what a caller sees on a normal compile, so it has to
// name every family, stay empty when nothing was substituted, and — the part
// that matters — stop short of claiming what the text was rendered in. typst
// does not report that, and a chain that fell through to nothing produces the
// same lines as one whose fallback worked.
func TestSubstitutionNote(t *testing.T) {
	if got := SubstitutionNote(nil, NoteContext{Produced: true, Bundled: true}); got != "" {
		t.Errorf("SubstitutionNote(nil) = %q, want empty", got)
	}
	got := SubstitutionNote([]string{"equity ot a", "georgia"}, NoteContext{Produced: true, Bundled: true})
	for _, want := range []string{"equity ot a", "georgia", "mdtypst check"} {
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
	got := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: false, Bundled: true})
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
	got := SubstitutionNote([]string{"Frutiger 45, Light"}, NoteContext{Produced: true, Bundled: true})
	if !strings.Contains(got, `"Frutiger 45, Light"`) {
		t.Errorf("families must be quoted; got %q", got)
	}
}

// RequireUnresolved is the gate that works against a custom template, where
// the Roles table above describes nothing relevant.
func TestRequireUnresolved(t *testing.T) {
	unresolved := []string{"equity ot a", "georgia"}
	if got := RequireUnresolved(unresolved, nil); got != nil {
		t.Errorf("no requirements should yield no failures; got %v", got)
	}
	// typst lowercases the names it echoes back, so matching must ignore case.
	got := RequireUnresolved(unresolved, []string{"Equity OT A", "Concourse OT 3"})
	if len(got) != 1 || got[0] != "Equity OT A" {
		t.Errorf("RequireUnresolved = %v, want [Equity OT A]", got)
	}
	// A family that resolved is not a failure.
	if got := RequireUnresolved(unresolved, []string{"Concourse OT 3"}); len(got) != 0 {
		t.Errorf("RequireUnresolved = %v, want none", got)
	}
}

// UnsatisfiedRoles is the exact, wording-DEPENDENT half of the gate. With
// resolve now comparing whole names the two halves agree on the Caps-only
// machine that first split them, but they still answer different questions and
// both remain load-bearing:
//
//   - Missing asks what `typst fonts` lists. It misses a family that is listed
//     yet failed to load at compile time, or one the compile could not see
//     because it ran with a different font path.
//   - UnsatisfiedRoles asks what the compile actually reported. It goes
//     vacuously quiet if a typst rewording empties the parsed list, which is
//     precisely when Missing is the floor.
func TestUnsatisfiedRolesReportsARoleWhoseWholeChainWasUnresolved(t *testing.T) {
	// typst looked for both Body chain entries and found neither — whatever
	// `typst fonts` may have listed.
	unresolved := []string{"equity ot a", "equity a", "georgia", "times new roman"}
	got := UnsatisfiedRoles(unresolved)
	if len(got) != 1 || got[0] != "Body" {
		t.Fatalf("UnsatisfiedRoles = %v, want [Body]", got)
	}
}

// The half that is not the floor must still catch what the floor cannot: a
// family `typst fonts` lists but the compile could not resolve.
func TestUnsatisfiedRolesCatchesWhatTheInstalledListCannot(t *testing.T) {
	installed := []string{"Equity OT A", "Concourse OT 3", "Concourse 6 Caps", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Fatalf("fixture broken: Missing = %v, want none", got)
	}
	// ...yet the compile reported both Body entries unresolvable.
	if got := UnsatisfiedRoles([]string{"equity ot a", "equity a"}); len(got) != 1 || got[0] != "Body" {
		t.Fatalf("UnsatisfiedRoles = %v, want [Body]: the installed list cannot see this", got)
	}
}

func TestUnsatisfiedRolesAcceptsAResolvedChainEntry(t *testing.T) {
	// The first entry of each chain is unresolved but the second is not, so
	// every role fell back within its own chain and is satisfied.
	if got := UnsatisfiedRoles([]string{"equity ot a", "concourse ot 3", "concourse 6 caps", "triplicate ot b"}); len(got) != 0 {
		t.Fatalf("UnsatisfiedRoles = %v, want none: each chain has a later entry that resolved", got)
	}
	// Both entries of the Body chain unresolved → Body alone is unsatisfied.
	if got := UnsatisfiedRoles([]string{"equity ot a", "equity a"}); len(got) != 1 || got[0] != "Body" {
		t.Fatalf("UnsatisfiedRoles = %v, want [Body]", got)
	}
	// Nothing unresolved at all: every role is satisfied.
	if got := UnsatisfiedRoles(nil); len(got) != 0 {
		t.Errorf("UnsatisfiedRoles(nil) = %v, want none", got)
	}
}

// Whole-name, case-insensitive matching is the point: a longer installed name
// must not stand in for the role font it contains.
func TestUnsatisfiedRolesMatchesWholeNames(t *testing.T) {
	// "Equity A Caps" appearing as an unresolved family does not resolve
	// "Equity A", and vice versa.
	if got := UnsatisfiedRoles([]string{"EQUITY OT A", "Equity A"}); len(got) == 0 || got[0] != "Body" {
		t.Errorf("case-insensitive whole-name match failed: %v", got)
	}
}

// The note must not send a custom-template user to a report about a template
// they are not using.
func TestSubstitutionNotePointerFollowsTheTemplate(t *testing.T) {
	bundled := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: true, Bundled: true})
	if !strings.Contains(bundled, "mdtypst check") {
		t.Errorf("bundled note should point at check; got %q", bundled)
	}
	custom := SubstitutionNote([]string{"georgia"}, NoteContext{Produced: true, Bundled: false})
	if strings.Contains(custom, "mdtypst check") {
		t.Errorf("custom-template note must not point at the bundled role report; got %q", custom)
	}
	if !strings.Contains(custom, "--require-font") {
		t.Errorf("custom-template note should point at the gate that applies; got %q", custom)
	}
}

// N1. resolve used to substring-match the joined `typst fonts` output, so an
// installed "Equity A Caps" satisfied the role font "Equity A". That made
// Missing — the half of --strict-fonts that survives a typst rewording —
// reinstate the very defect it is a floor against: reword one noun so the
// diagnostic parser goes quiet, and the gate collapses onto Missing and passes
// a PDF whose body is typst's embedded face. MEASURED on typst 0.15.1.
//
// This machine really does carry both names (`typst fonts` lists "Equity A"
// and "Equity A Caps"), so the hazard is not hypothetical.
func TestMissingRejectsALongerFamilyThatMerelyContainsTheRoleFont(t *testing.T) {
	installed := []string{"Concourse 6 Caps", "Concourse OT 3", "Equity A Caps", "Triplicate OT B"}
	got := Missing(installed)
	found := false
	for _, m := range got {
		if m == "Body" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Missing = %v, want Body among them: \"Equity A Caps\" is a different family from \"Equity A\"", got)
	}
}

// The converse: the exact name, in any case, still satisfies the role. Whole
// names must not mean case-sensitive.
func TestMissingAcceptsTheExactFamilyInAnyCase(t *testing.T) {
	installed := []string{"EQUITY OT A", "concourse ot 3", "Concourse 6 Caps", "  Triplicate OT B  "}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none", got)
	}
}

// Table and Warn share resolve, so the change reaches `mdtypst check` too.
// Both must now report the Caps-only machine honestly.
func TestTableAndWarnFollowWholeNameMatching(t *testing.T) {
	installed := []string{"Concourse 6 Caps", "Concourse OT 3", "Equity A Caps", "Triplicate OT B"}

	w := Warn(installed)
	if !strings.Contains(w, "Body") {
		t.Errorf("Warn should flag Body on a Caps-only machine; got %q", w)
	}

	tbl := Table(installed)
	// The Body row must offer the role's fonts rather than claim one was found.
	if !strings.Contains(tbl, "Equity OT A") || !strings.Contains(tbl, "Equity A") {
		t.Errorf("Table should show the Body role's chain as missing; got:\n%s", tbl)
	}
	// A role that genuinely resolved still reports its font.
	if !strings.Contains(tbl, "Concourse OT 3") {
		t.Errorf("Table should report the resolved Headings font; got:\n%s", tbl)
	}
}
