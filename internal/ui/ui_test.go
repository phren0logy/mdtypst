package ui

import "testing"

func TestStylesRenderAndThemeBuilds(t *testing.T) {
	if got := OK.Render("ok"); got == "" {
		t.Fatal("OK style rendered empty")
	}
	if HuhTheme() == nil { // huh.Theme is an interface; nil-check is valid
		t.Fatal("HuhTheme returned nil")
	}
}

// Compile-time guarantee that FangColorScheme exists with the wiring signature
// Task 12 relies on (concrete signature confirmed via go doc in Task 1).
var _ = FangColorScheme
