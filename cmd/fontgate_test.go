package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
)

// A fake typst on PATH is the only way to test what mdtypst does when typst
// says something it does not say today. The whole font-gate design turns on
// one property — the family list is built by matching typst's wording, so a
// rewording empties it — and that property cannot be exercised with the real
// binary, which is precisely why the failure it causes is invisible.
type fakeTypst struct {
	// stderr is written verbatim by `typst compile`.
	stderr string
	// fontList is the output of `typst fonts`.
	fontList []string
	// version is echoed by `typst --version`.
	version string
	// failCompile makes `typst compile` exit 1 without writing the output.
	failCompile bool
}

// allMBTypePrimaries satisfies every role in internal/fonts, i.e. the machine
// this fake stands in for has the fonts the bundled template actually wants.
var allMBTypePrimaries = []string{"Equity OT A", "Concourse OT 3", "Concourse 6 Caps", "Triplicate OT B"}

// realWording is what typst 0.15.1 emits, MEASURED.
const realWording = "doc.typ:1:16: warning: unknown font family: georgia\ndoc.typ:1:16: warning: unknown font family: arial\n"

// install writes the fake to a fresh directory and puts it first on PATH.
func (f fakeTypst) install(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("PATH shim is a POSIX shell script")
	}
	if f.version == "" {
		f.version = "0.15.1 (deadbeef)"
	}
	dir := t.TempDir()
	script := fmt.Sprintf(`#!/bin/sh
case "$1" in
  --version) echo "typst %s"; exit 0 ;;
  fonts)     printf '%%s' '%s'; exit 0 ;;
  compile)
    printf '%%s' '%s' >&2
    %s
    # The output path is the last argument (see typstcli.CompileArgs).
    for last; do :; done
    printf '%%%%PDF-1.7 fake' > "$last"
    exit 0 ;;
esac
exit 0
`,
		f.version,
		strings.Join(f.fontList, "\n")+"\n",
		f.stderr,
		map[bool]string{true: "exit 1", false: ":"}[f.failCompile],
	)
	path := filepath.Join(dir, "typst")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// fixture writes a document and returns its path plus an output path.
func fixture(t *testing.T) (md, out string) {
	t.Helper()
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	md = filepath.Join(tmp, "doc.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"Gate\"\n---\n\n# Heading\n\nBody text.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return md, filepath.Join(tmp, "doc.pdf")
}

func runCompile(t *testing.T, args ...string) (stderr string, err error) {
	t.Helper()
	var buf bytes.Buffer
	c := NewRoot()
	c.SetErr(&buf)
	c.SetArgs(append([]string{"compile"}, args...))
	err = c.Execute()
	return buf.String(), err
}

// B1. The recogniser is a positive match on typst's current wording. If a
// release rephrases the diagnostic, the family list comes back empty and a gate
// reading it as "nothing wrong" passes a document whose fonts it never checked.
// --strict-fonts must refuse instead.
func TestStrictFontsFailsClosedOnUnreadableDiagnostic(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: could not find font family `georgia`\n",
		fontList: allMBTypePrimaries,
	}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err == nil {
		t.Fatal("--strict-fonts passed on a font diagnostic it could not read: the gate fails open")
	}
	if !strings.Contains(err.Error(), "not conclusive") {
		t.Errorf("error should say the check was inconclusive; got %q", err)
	}
	if !strings.Contains(err.Error(), "could not find font family") {
		t.Errorf("error should quote the unreadable line so it can be fixed; got %q", err)
	}
	// The line itself must also have reached the user verbatim.
	if !strings.Contains(stderr, "could not find font family") {
		t.Errorf("unreadable diagnostic did not reach stderr; got %q", stderr)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// The control for the test above: the same fake, the same roles, the wording
// typst actually uses today. This must pass, or the test above is only
// detecting that a fake typst was used.
func TestStrictFontsPassesOnReadableDiagnosticWithRolesSatisfied(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allMBTypePrimaries}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err != nil {
		t.Fatalf("--strict-fonts must pass when every role resolved: %v\nstderr: %s", err, stderr)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Errorf("an accepted document is missing from the output path: %v", statErr)
	}
}

// B2. The old gate fired whenever ANY family was unavailable, which on the
// bundled template is every machine — including one where every role resolved
// and the PDF was exactly right. A gate that fails on the best possible outcome
// can never be switched on.
func TestStrictFontsDoesNotFireWhenOnlyFallbackEntriesAreUnavailable(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allMBTypePrimaries}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err != nil {
		t.Fatalf("georgia/arial being absent is the normal case, not a failure: %v", err)
	}
	// It should still SAY so — the observation is not suppressed, only the verdict.
	if !strings.Contains(stderr, "georgia") {
		t.Errorf("the unavailable families should still be reported; got %q", stderr)
	}
}

// The question --strict-fonts now asks: did a typographic ROLE resolve to
// nothing? That is answered from `typst fonts`, not from the warning text.
func TestStrictFontsFailsWhenARoleResolvedToNothing(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: []string{"DejaVu Sans"}}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--strict-fonts")
	if err == nil {
		t.Fatal("--strict-fonts must fail when no installed font satisfies a role")
	}
	if !strings.Contains(err.Error(), "no installed font for") {
		t.Errorf("error should name the roles; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// B4. The gate must take the document away, not merely disapprove of it: a
// pipeline reads the path, not the exit status.
func TestFailedCompileLeavesNoPartialOutput(t *testing.T) {
	fakeTypst{fontList: allMBTypePrimaries, failCompile: true}.install(t)
	md, out := fixture(t)

	if _, err := runCompile(t, md, out); err == nil {
		t.Fatal("a failing typst must fail the command")
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a failed compile left a file at the output path")
	}
	// And no scratch file was left lying around beside it. The scratch name
	// keeps the .pdf extension (typst needs it to infer the format), so the
	// assertion is that no PDF of any name survives.
	entries, err := os.ReadDir(filepath.Dir(out))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".pdf") {
			t.Errorf("scratch file %s was not cleaned up", e.Name())
		}
	}
}

// The role table describes the bundled template's chains and nothing else.
// Against a custom template it would report every role satisfied for a document
// rendering entirely in a face nobody has, so --strict-fonts must say it cannot
// answer rather than answer wrongly.
func TestStrictFontsSaysSoWhenItCannotCheckACustomTemplate(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: []string{"DejaVu Sans"}}.install(t)
	md, out := fixture(t)
	tpl := filepath.Join(filepath.Dir(md), "custom.typ")
	if err := os.WriteFile(tpl, []byte(`#let template(..args, body) = { body }`), 0o644); err != nil {
		t.Fatal(err)
	}

	stderr, err := runCompile(t, md, out, "-t", tpl, "--strict-fonts")
	if err != nil {
		t.Fatalf("the role check does not apply to a custom template, so it must not fail: %v", err)
	}
	if !strings.Contains(stderr, "cannot check typographic roles") {
		t.Errorf("stderr should say the role check was skipped; got %q", stderr)
	}
	if !strings.Contains(stderr, "--require-font") {
		t.Errorf("stderr should point at the gate that does apply; got %q", stderr)
	}
}

// --require-font is exact and template-independent: it asks whether one named
// family was available, which is the one thing the warning list answers.
func TestRequireFontFailsWhenTheNamedFamilyWasUnavailable(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: unknown font family: equity ot a\n",
		fontList: allMBTypePrimaries,
	}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--require-font", "Equity OT A")
	if err == nil {
		t.Fatal("--require-font must fail when typst could not find the named family")
	}
	if !strings.Contains(err.Error(), "Equity OT A") {
		t.Errorf("error should name the family as the user spelled it; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

func TestRequireFontPassesWhenTheNamedFamilyResolved(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allMBTypePrimaries}.install(t)
	md, out := fixture(t)

	if _, err := runCompile(t, md, out, "--require-font", "Equity OT A"); err != nil {
		t.Fatalf("Equity OT A was not in the unavailable list, so the gate must pass: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("an accepted document is missing from the output path: %v", err)
	}
}

// An unmeasured typst is a caveat, not a refusal: refusing every future release
// would make the flag unshippable, which is the defect this gate was reshaped
// to fix. The unreadable-line check is what actually catches a rewording.
func TestStrictFontsNotesAnUnmeasuredTypstVersionWithoutFailing(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allMBTypePrimaries, version: "0.99.0 (cafebabe)"}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err != nil {
		t.Fatalf("an unmeasured version whose diagnostics all parsed must not fail: %v", err)
	}
	if !strings.Contains(stderr, "0.99.0") {
		t.Errorf("stderr should note the unmeasured version; got %q", stderr)
	}
}
