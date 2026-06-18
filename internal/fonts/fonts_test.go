package fonts

import "testing"

func TestMissing(t *testing.T) {
	installed := []string{"Arial", "Equity OT A", "Georgia"}
	got := Missing(installed)
	// Concourse OT 3, Concourse OT 6, and Triplicate OT B are absent.
	if len(got) != 3 {
		t.Fatalf("Missing = %v, want 3 entries", got)
	}
}

func TestMissingNoneWhenAllPresent(t *testing.T) {
	installed := []string{"equity ot a", "CONCOURSE OT 3", "concourse ot 6", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want empty (case-insensitive)", got)
	}
}
