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

// SubstitutionWarning is the only thing a caller sees when typst falls back, so
// it has to name every family and stay empty when nothing was substituted.
func TestSubstitutionWarning(t *testing.T) {
	if got := SubstitutionWarning(nil); got != "" {
		t.Errorf("SubstitutionWarning(nil) = %q, want empty", got)
	}
	got := SubstitutionWarning([]string{"equity ot a", "georgia"})
	for _, want := range []string{"equity ot a", "georgia", "font substitution"} {
		if !strings.Contains(got, want) {
			t.Errorf("SubstitutionWarning missing %q; got %q", want, got)
		}
	}
}
