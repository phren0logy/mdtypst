package vars

import (
	"strings"
	"testing"
)

func TestSlugWorkedExample(t *testing.T) {
	got := Slug("In re: Estate of O'Brien, No. 24CV-1138")
	want := "In-re-Estate-of-OBrien-No-24CV-1138"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}

func TestSlugPreservesCase(t *testing.T) {
	got := Slug("SMITH v. Jones")
	want := "SMITH-v-Jones"
	if got != want {
		t.Errorf("Slug = %q, want %q (case must be preserved)", got, want)
	}
}

func TestSlugCollapsesWhitespaceAndHyphenRuns(t *testing.T) {
	got := Slug("foo   -   bar")
	want := "foo-bar"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}

func TestSlugTrimsLeadingTrailingHyphens(t *testing.T) {
	got := Slug("  -foo bar-  ")
	want := "foo-bar"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}

func TestSlugPunctuationOnlyIsEmpty(t *testing.T) {
	got := Slug("...")
	if got != "" {
		t.Errorf("Slug(%q) = %q, want empty string", "...", got)
	}
}

func TestSlugPathTraversalAttemptCannotEscape(t *testing.T) {
	got := Slug("../../etc/passwd")
	want := "etcpasswd"
	if got != want {
		t.Errorf("Slug = %q, want %q (no '.', '/' survive)", got, want)
	}
	if got == ".." || got == "." {
		t.Errorf("Slug produced a traversal segment: %q", got)
	}
}

func TestSlugBackslashTraversalAttemptCannotEscape(t *testing.T) {
	got := Slug(`..\..\windows\system32`)
	want := "windowssystem32"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}

func TestSlugRemovesNonASCIILetters(t *testing.T) {
	// Non-ASCII letters are dropped, not transliterated. This is a
	// deliberate simplification, not an accident, hence a pinned test.
	if got := Slug("café"); got != "caf" {
		t.Errorf("Slug(café) = %q, want %q", got, "caf")
	}
	if got := Slug("日本"); got != "" {
		t.Errorf("Slug(日本) = %q, want empty string", got)
	}
}

func TestSlugKeepsUnderscoresAndDigits(t *testing.T) {
	got := Slug("case_007 v2")
	want := "case_007-v2"
	if got != want {
		t.Errorf("Slug = %q, want %q", got, want)
	}
}

func TestExpandPathNoPlaceholdersUnchanged(t *testing.T) {
	got, err := ExpandPath("out/report.pdf", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "out/report.pdf" {
		t.Errorf("got %q, want unchanged", got)
	}
}

func TestExpandPathSubstitutesAndSlugs(t *testing.T) {
	decls := []Var{{Name: "case"}, {Name: Today}}
	values := map[string]string{
		"case":  "In re: Estate of O'Brien, No. 24CV-1138",
		"today": "2026-07-21",
	}
	got, err := ExpandPath("~/Desktop/{{today}}-{{case}}.pdf", values, decls)
	if err != nil {
		t.Fatal(err)
	}
	want := "~/Desktop/2026-07-21-In-re-Estate-of-OBrien-No-24CV-1138.pdf"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExpandPathUndeclaredPlaceholderIsError(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": "Smith"}
	_, err := ExpandPath("out/{{typo}}.pdf", values, decls)
	if err == nil {
		t.Fatal("want an error for an undeclared placeholder in the output path")
	}
	if !strings.Contains(err.Error(), "typo") || !strings.Contains(err.Error(), "case") {
		t.Errorf("err = %v, want it to name %q and list valid names including %q", err, "typo", "case")
	}
}

func TestExpandPathEmptyValueIsError(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": ""}
	_, err := ExpandPath("out/{{case}}.pdf", values, decls)
	if err == nil {
		t.Fatal("want an error for an empty variable value")
	}
	want := `cannot build output path: variable "case" is empty`
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestExpandPathValueThatSlugsToEmptyIsError(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": "..."}
	_, err := ExpandPath("out/{{case}}.pdf", values, decls)
	if err == nil {
		t.Fatal("want an error for a value that slugs to empty")
	}
	want := `cannot build output path: variable "case" is empty`
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestExpandPathTraversalAttemptCannotEscapeDirectory(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": "../../etc/passwd"}
	got, err := ExpandPath("out/{{case}}.pdf", values, decls)
	if err != nil {
		t.Fatal(err)
	}
	want := "out/etcpasswd.pdf"
	if got != want {
		t.Errorf("got %q, want %q (traversal must not escape the literal path structure)", got, want)
	}
}

func TestExpandPathTodayWorksLikeAnyVariable(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": "Smith", Today: "July 21, 2026"}
	got, err := ExpandPath("{{today}}-{{case}}.pdf", values, decls)
	if err != nil {
		t.Fatal(err)
	}
	if got != "July-21-2026-Smith.pdf" {
		t.Errorf("got %q", got)
	}
}

func TestExpandPathTodayUndeclaredAndUnsetIsEmptyError(t *testing.T) {
	// No vars: block at all means Collect never injects {{today}}; using it
	// in the output path template must fail loudly, not silently.
	got, err := ExpandPath("{{today}}.pdf", nil, nil)
	if err == nil {
		t.Fatalf("want an error, got %q", got)
	}
	want := `cannot build output path: variable "today" is empty`
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestExpandPathTodayISOWorksLikeAnyVariable(t *testing.T) {
	decls := []Var{{Name: "case"}}
	values := map[string]string{"case": "Smith", TodayISO: "2026-07-21"}
	got, err := ExpandPath("{{today-iso}}-{{case}}.pdf", values, decls)
	if err != nil {
		t.Fatal(err)
	}
	if got != "2026-07-21-Smith.pdf" {
		t.Errorf("got %q", got)
	}
}

func TestExpandPathTodayISOUndeclaredAndUnsetIsEmptyError(t *testing.T) {
	// No vars: block at all means Collect never injects {{today-iso}}; using
	// it in the output path template must fail loudly, not silently.
	got, err := ExpandPath("{{today-iso}}.pdf", nil, nil)
	if err == nil {
		t.Fatalf("want an error, got %q", got)
	}
	want := `cannot build output path: variable "today-iso" is empty`
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err.Error(), want)
	}
}

func TestExpandPathDeclaredNamesListedOnceEach(t *testing.T) {
	// Regression test for the dedup fix: a document that declares its own
	// "today" must not get it listed twice in the declared-names list. Count
	// exact tokens after splitting on ", " (a plain substring count of
	// "today" would also match inside "today-iso").
	decls := []Var{{Name: "today"}, {Name: "case"}}
	values := map[string]string{"today": "July 21, 2026", "case": "Smith"}
	_, err := ExpandPath("{{typo}}.pdf", values, decls)
	if err == nil {
		t.Fatal("want an error for an undeclared placeholder")
	}
	parts := strings.Split(err.Error(), ", ")
	count := 0
	for _, p := range parts {
		if strings.TrimSuffix(p, ")") == "today" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("err = %v, want bare \"today\" listed exactly once", err)
	}
}
