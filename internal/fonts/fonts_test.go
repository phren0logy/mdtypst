package fonts

import "testing"

func TestMissing(t *testing.T) {
	installed := []string{"Arial", "Equity OT A", "Georgia"}
	got := Missing(installed)
	// Concourse OT 3 and Triplicate OT B are absent.
	if len(got) != 2 {
		t.Fatalf("Missing = %v, want 2 entries", got)
	}
}

func TestMissingNoneWhenAllPresent(t *testing.T) {
	installed := []string{"equity ot a", "CONCOURSE OT 3", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want empty (case-insensitive)", got)
	}
}
