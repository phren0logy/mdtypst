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
	if got := SubstitutionNote(nil, true); got != "" {
		t.Errorf("SubstitutionNote(nil) = %q, want empty", got)
	}
	got := SubstitutionNote([]string{"equity ot a", "georgia"}, true)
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
	got := SubstitutionNote([]string{"georgia"}, false)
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
	got := SubstitutionNote([]string{"Frutiger 45, Light"}, true)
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
