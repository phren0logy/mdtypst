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

func TestCollectNonInteractiveErrorsOnMissingRequired(t *testing.T) {
	decls := []Var{{Name: "attorney", Prompt: "Retaining attorney", Required: true}}
	_, err := Collect(decls, nil, false, testNow)
	if err == nil {
		t.Fatal("want an error for a missing required variable, got nil")
	}
	if !strings.Contains(err.Error(), "attorney") {
		t.Errorf("err = %v, want it to name 'attorney'", err)
	}
}

func TestCollectRequiredSatisfiedByDefault(t *testing.T) {
	decls := []Var{{Name: "attorney", Required: true, Default: "Jane Doe"}}
	got, err := Collect(decls, nil, false, testNow)
	if err != nil {
		t.Fatalf("required var with a non-empty default must not error: %v", err)
	}
	if got["attorney"] != "Jane Doe" {
		t.Errorf("attorney = %q, want the declared default", got["attorney"])
	}
}

func TestCollectRequiredSatisfiedByOverride(t *testing.T) {
	decls := []Var{{Name: "attorney", Required: true}}
	got, err := Collect(decls, map[string]string{"attorney": "Jane Doe"}, false, testNow)
	if err != nil {
		t.Fatalf("required var satisfied by --var override must not error: %v", err)
	}
	if got["attorney"] != "Jane Doe" {
		t.Errorf("attorney = %q, want the override", got["attorney"])
	}
}

func TestCollectExplicitEmptyOverrideOnRequiredIsError(t *testing.T) {
	// The user asked for it to be required, so an explicit --var attorney=
	// must not silently pass an empty value through.
	decls := []Var{{Name: "attorney", Required: true, Default: "Jane Doe"}}
	_, err := Collect(decls, map[string]string{"attorney": ""}, false, testNow)
	if err == nil {
		t.Fatal("want an error for an explicit empty override on a required variable, got nil")
	}
	if !strings.Contains(err.Error(), "attorney") {
		t.Errorf("err = %v, want it to name 'attorney'", err)
	}
}

func TestCollectMissingRequiredListsAllNamesSorted(t *testing.T) {
	decls := []Var{
		{Name: "zebra", Required: true},
		{Name: "apple", Required: true},
		{Name: "optional"},
	}
	_, err := Collect(decls, nil, false, testNow)
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	wantMsg := "missing required variable(s): apple, zebra"
	if err.Error() != wantMsg {
		t.Errorf("err = %q, want %q", err.Error(), wantMsg)
	}
}

func TestCollectNonRequiredMissingIsNotAnError(t *testing.T) {
	decls := []Var{{Name: "case"}} // not required
	_, err := Collect(decls, nil, false, testNow)
	if err != nil {
		t.Errorf("err = %v, want nil (an unrequired blank variable is fine)", err)
	}
}

// TestRequiredValidator* pin the behavior of the Huh per-field Validate
// function wired up in Collect's interactive form, following the same
// pattern as the Title field in cmd/init.go. The validator itself is
// exercised directly rather than through huh.NewForm().Run(), since driving
// an actual TUI form headlessly isn't practical in this test suite.
func TestRequiredValidatorRejectsEmptyWithNoDefault(t *testing.T) {
	fn := requiredValidator(Var{Name: "attorney", Prompt: "Retaining attorney", Required: true})
	err := fn("")
	if err == nil {
		t.Fatal("want an error for an empty answer with no default, got nil")
	}
	if !strings.Contains(err.Error(), "Retaining attorney") {
		t.Errorf("err = %v, want it to name the prompt 'Retaining attorney'", err)
	}
}

func TestRequiredValidatorAllowsBlankWhenDefaultPresent(t *testing.T) {
	// Leaving the field blank keeps the declared default (see Collect's merge
	// logic), so this must not be rejected.
	fn := requiredValidator(Var{Name: "rate", Prompt: "Rate", Required: true, Default: "750"})
	if err := fn(""); err != nil {
		t.Errorf("err = %v, want nil (blank keeps the default)", err)
	}
}

func TestRequiredValidatorAllowsNonEmptyAnswer(t *testing.T) {
	fn := requiredValidator(Var{Name: "attorney", Prompt: "Attorney", Required: true})
	if err := fn("Jane Doe"); err != nil {
		t.Errorf("err = %v, want nil", err)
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
