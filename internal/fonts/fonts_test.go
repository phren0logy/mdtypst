package fonts

import "testing"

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
	installed := []string{"equity ot a", "CONCOURSE OT 3", "Concourse 6", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want none (each role has a font, case-insensitive)", got)
	}
}

func TestTitleRoleSatisfiedByOlderNamedFallback(t *testing.T) {
	// "Concourse OT 6" absent but the older-named "Concourse 6" present →
	// the Cover title role must be considered satisfied (fallback-aware).
	installed := []string{"Equity OT A", "Concourse OT 3", "Concourse 6", "Triplicate OT B"}
	for _, m := range Missing(installed) {
		if m == "Cover title" {
			t.Error("Cover title should be satisfied by the Concourse 6 fallback")
		}
	}
}
