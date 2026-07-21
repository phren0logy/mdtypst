package vars

import (
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)

func TestCollectNonInteractiveUsesDefaultsAndOverrides(t *testing.T) {
	decls := []Var{
		{Name: "case", Prompt: "Case"},
		{Name: "rate", Prompt: "Rate", Default: "750"},
	}
	got, err := Collect(decls, map[string]string{"case": "Smith v. Jones"}, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got["case"] != "Smith v. Jones" {
		t.Errorf("case = %q, want the override", got["case"])
	}
	if got["rate"] != "750" {
		t.Errorf("rate = %q, want the declared default", got["rate"])
	}
}

func TestCollectBlankWhenNoDefault(t *testing.T) {
	got, err := Collect([]Var{{Name: "case"}}, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got["case"]
	if !ok || v != "" {
		t.Errorf("case = %q (present=%v), want an empty string", v, ok)
	}
}

func TestCollectNoDeclsOmitsToday(t *testing.T) {
	// A document with no vars: block has opted out of templating entirely, so
	// {{today}} in its prose must be left untouched — no generated value.
	got, err := Collect(nil, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := got[Today]; ok {
		t.Errorf("today = %q, want absent when the document declares no variables", v)
	}
}

func TestCollectWithDeclsInjectsToday(t *testing.T) {
	// Once a document declares at least one variable, {{today}} remains
	// available without being declared, exactly as before.
	decls := []Var{{Name: "case"}}
	got, err := Collect(decls, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "July 20, 2026" {
		t.Errorf("today = %q, want \"July 20, 2026\"", got[Today])
	}
}

func TestCollectDeclaredTodayWins(t *testing.T) {
	got, err := Collect([]Var{{Name: Today, Default: "on or about Tuesday"}}, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "on or about Tuesday" {
		t.Errorf("today = %q, want the declared default", got[Today])
	}
}

func TestCollectOverriddenTodayWins(t *testing.T) {
	got, err := Collect(nil, map[string]string{Today: "1 January 1970"}, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "1 January 1970" {
		t.Errorf("today = %q, want the override", got[Today])
	}
}

func TestCollectDeclaredTodayEmptyStaysEmpty(t *testing.T) {
	got, err := Collect([]Var{{Name: Today, Default: ""}}, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got[Today]
	if !ok || v != "" {
		t.Errorf("today = %q (present=%v), want an empty string, not the generated date", v, ok)
	}
}

func TestCollectOverriddenTodayEmptyStaysEmpty(t *testing.T) {
	got, err := Collect(nil, map[string]string{Today: ""}, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got[Today]
	if !ok || v != "" {
		t.Errorf("today = %q (present=%v), want an empty string, not the generated date", v, ok)
	}
}

func TestValidateOverridesAcceptsDeclaredAndToday(t *testing.T) {
	decls := []Var{{Name: "case"}}
	err := ValidateOverrides(decls, map[string]string{"case": "x", Today: "y"})
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestValidateOverridesRejectsUnknown(t *testing.T) {
	decls := []Var{{Name: "case"}}
	err := ValidateOverrides(decls, map[string]string{"csae": "x"})
	if err == nil {
		t.Fatal("want an error for an unknown variable, got nil")
	}
	// The message must name both the bad key and the valid options.
	if !strings.Contains(err.Error(), "csae") || !strings.Contains(err.Error(), "case") {
		t.Errorf("err = %v; want it to name both the typo and the valid names", err)
	}
}
