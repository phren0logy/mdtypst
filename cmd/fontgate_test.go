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

// allBundledPrimaries is the first entry of every chain the BUNDLED template
// declares, i.e. the machine this fake stands in for has exactly the faces that
// template prefers. Read off templates/lib.typ; internal/fonts no longer
// carries a second copy of them, and TestGateFixtureMatchesTheBundledChains
// keeps this list honest.
var allBundledPrimaries = []string{"Libertinus Serif", "Source Sans 3", "DejaVu Sans Mono"}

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
		fontList: allBundledPrimaries,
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
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries}.install(t)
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
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries}.install(t)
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
	if !strings.Contains(err.Error(), "no preferred font installed for") {
		t.Errorf("error should name the roles; got %q", err)
	}
	for _, role := range []string{"body-font", "heading-font", "title-font", "mono-font"} {
		if !strings.Contains(err.Error(), role) {
			t.Errorf("error should name role %q; got %q", role, err)
		}
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// B4. The gate must take the document away, not merely disapprove of it: a
// pipeline reads the path, not the exit status.
func TestFailedCompileLeavesNoPartialOutput(t *testing.T) {
	fakeTypst{fontList: allBundledPrimaries, failCompile: true}.install(t)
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

// A template whose font chains cannot be READ is the one case left where the
// role check has nothing to say — a template that sets its fonts some way this
// parser does not recognise. It must say it did not answer rather than answer
// wrongly, and it must not refuse: compiling such a template is legitimate.
func TestStrictFontsSaysSoWhenItCannotReadATemplatesChains(t *testing.T) {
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
	if !strings.Contains(stderr, "checked no typographic role") {
		t.Errorf("stderr should say the role check was skipped; got %q", stderr)
	}
	if !strings.Contains(stderr, "could not read this template's font chains") {
		t.Errorf("stderr should say WHY no role was checked; got %q", stderr)
	}
	if !strings.Contains(stderr, "--require-font") {
		t.Errorf("stderr should point at the gate that does apply; got %q", stderr)
	}
}

// --require-font is exact and template-independent: it asks whether one named
// family was available, which is the one thing the warning list answers.
func TestRequireFontFailsWhenTheNamedFamilyWasUnavailable(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: unknown font family: libertinus serif\n",
		fontList: allBundledPrimaries,
	}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--require-font", "Libertinus Serif")
	if err == nil {
		t.Fatal("--require-font must fail when typst could not find the named family")
	}
	if !strings.Contains(err.Error(), "Libertinus Serif") {
		t.Errorf("error should name the family as the user spelled it; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

func TestRequireFontPassesWhenTheNamedFamilyResolved(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries}.install(t)
	md, out := fixture(t)

	if _, err := runCompile(t, md, out, "--require-font", "Libertinus Serif"); err != nil {
		t.Fatalf("Libertinus Serif was not in the unavailable list, so the gate must pass: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("an accepted document is missing from the output path: %v", err)
	}
}

// An unmeasured typst is a caveat, not a refusal: refusing every future release
// would make the flag unshippable, which is the defect this gate was reshaped
// to fix. The unreadable-line check is what actually catches a rewording.
func TestStrictFontsNotesAnUnmeasuredTypstVersionWithoutFailing(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries, version: "0.99.0 (cafebabe)"}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err != nil {
		t.Fatalf("an unmeasured version whose diagnostics all parsed must not fail: %v", err)
	}
	if !strings.Contains(stderr, "0.99.0") {
		t.Errorf("stderr should note the unmeasured version; got %q", stderr)
	}
}

// R1. The role gate used to ask `typst fonts` with a substring match, so an
// installed "Libertinus Serif Display" satisfied the chain entry
// "Libertinus Serif" and the gate
// accepted a PDF whose body had rendered in typst's embedded face — while the
// same run printed the proof, `did not find "libertinus serif", …`, on
// stderr. MEASURED against typst 0.15.1 in a sandbox holding exactly this set.
func TestStrictFontsFailsWhenACapsVariantStandsInForTheTextFace(t *testing.T) {
	fakeTypst{
		// typst looked for every body-chain entry and found none of them.
		stderr: "doc.typ:1:16: warning: unknown font family: libertinus serif\n" +
			"doc.typ:1:16: warning: unknown font family: georgia\n" +
			"doc.typ:1:16: warning: unknown font family: times new roman\n",
		// ...while `typst fonts` lists a name that CONTAINS "Libertinus Serif".
		fontList: []string{"Libertinus Serif Display", "Source Sans 3", "DejaVu Sans Mono"},
	}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--strict-fonts")
	if err == nil {
		t.Fatal("--strict-fonts accepted a document whose body font resolved to nothing, while holding the proof that it did")
	}
	if !strings.Contains(err.Error(), "body-font") {
		t.Errorf("error should name the body-font role; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// The wording-independent floor must survive too: if the diagnostic list is
// clean but `typst fonts` has nothing for a role, the gate still refuses.
func TestStrictFontsKeepsTheInstalledListFloor(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: []string{"DejaVu Sans"}}.install(t)
	md, out := fixture(t)

	if _, err := runCompile(t, md, out, "--strict-fonts"); err == nil {
		t.Fatal("--strict-fonts must still refuse when `typst fonts` satisfies no role")
	}
}

// R2. --require-font is the gate custom-template users are pointed at, and it
// reads the same parsed family list. Without the fail-closed backstop it read
// an empty list as "the family was there" — B1, alive on the path that matters
// most.
func TestRequireFontFailsClosedOnUnreadableDiagnostic(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: could not find font family `libertinus serif`\n",
		fontList: allBundledPrimaries,
	}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--require-font", "Libertinus Serif")
	if err == nil {
		t.Fatal("--require-font alone passed on a font diagnostic it could not read: the gate fails open")
	}
	if !strings.Contains(err.Error(), "not conclusive") {
		t.Errorf("error should say the check was inconclusive; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// With no gate armed, an unreadable diagnostic is not an error — it is only
// unreadable. Refusing here would fail every ordinary compile.
func TestUnreadableDiagnosticIsNotAnErrorWithoutAGate(t *testing.T) {
	fakeTypst{
		stderr:   "doc.typ:1:16: warning: could not find font family `georgia`\n",
		fontList: allBundledPrimaries,
	}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out)
	if err != nil {
		t.Fatalf("a plain compile must not fail on an unreadable font line: %v", err)
	}
	if !strings.Contains(stderr, "could not find font family") {
		t.Errorf("the line must still reach the user verbatim; got %q", stderr)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Errorf("the PDF should have been delivered: %v", statErr)
	}
}

// R3. os.CreateTemp creates 0600 and ignores the umask; typst truncates in
// place rather than unlinking, so that mode survived the rename and the
// delivered PDF became unreadable to any other uid in a pipeline. The mode
// must be whatever a normal create yields here, umask included — not a
// hardcoded constant, which would only move the bug.
func TestPromotedPDFCarriesTheSameModeAsANormalCreate(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries}.install(t)
	md, out := fixture(t)

	if _, err := runCompile(t, md, out); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	got, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}

	reference := filepath.Join(filepath.Dir(out), "reference.pdf")
	f, err := os.Create(reference)
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	want, err := os.Stat(reference)
	if err != nil {
		t.Fatal(err)
	}

	if got.Mode().Perm() != want.Mode().Perm() {
		t.Errorf("delivered PDF is mode %04o, want %04o (what os.Create yields under this umask)",
			got.Mode().Perm(), want.Mode().Perm())
	}
}

// N1, end to end. Reword one NOUN — "unknown font family:" to "unknown face:",
// where "face" is absent from the font-word list while "typeface" is present —
// and the line is neither parsed nor flagged unreadable. Both lists come back
// empty, UnsatisfiedRoles goes vacuously quiet, and the union collapses onto
// fonts.Missing. With Missing substring-matching, "Libertinus Serif Display"
// satisfied "Libertinus Serif" and the gate passed a PDF whose body was a face
// the template never named:
// bit for bit the R1 failure, reached through the half that was supposed to be
// the floor.
func TestStrictFontsSurvivesANounRewordingOnACapsOnlyMachine(t *testing.T) {
	fakeTypst{
		stderr: "doc.typ:1:16: warning: unknown face: libertinus serif\n" +
			"doc.typ:1:16: warning: unknown face: georgia\n" +
			"doc.typ:1:16: warning: unknown face: times new roman\n",
		fontList: []string{"Libertinus Serif Display", "Source Sans 3", "DejaVu Sans Mono"},
	}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--strict-fonts")
	if err == nil {
		t.Fatal("a one-noun rewording reinstated R1: --strict-fonts accepted a document whose body font resolved to nothing")
	}
	if !strings.Contains(err.Error(), "body-font") {
		t.Errorf("error should name the body-font role; got %q", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a refused document was left at the caller's output path")
	}
}

// The error text must not claim to know what the text was rendered in: a chain
// that fell through to Georgia landed on a face the template DOES name.
func TestRoleFailureDoesNotClaimToKnowTheSubstitutedFace(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: []string{"DejaVu Sans"}}.install(t)
	md, out := fixture(t)

	_, err := runCompile(t, md, out, "--strict-fonts")
	if err == nil {
		t.Fatal("expected a role failure")
	}
	if strings.Contains(err.Error(), "did not choose") {
		t.Errorf("error over-claims what the document rendered in; got %q", err)
	}
	if !strings.Contains(err.Error(), "no preferred font installed") {
		t.Errorf("error should state what is actually known; got %q", err)
	}
}

// An unmeasured typst is a refusal for the gates with no wording-independent
// floor, because there a rewording is silence rather than degradation.
func TestUnmeasuredTypstRefusesAFloorlessGate(t *testing.T) {
	cases := []struct {
		name   string
		custom bool
		args   []string
	}{
		{"require-font has only the parsed list", false, []string{"--require-font", "Libertinus Serif"}},
		{"strict-fonts on an unreadable chain can only check readability", true, []string{"--strict-fonts"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeTypst{stderr: realWording, fontList: allBundledPrimaries, version: "0.99.0 (cafebabe)"}.install(t)
			md, out := fixture(t)

			args := []string{md, out}
			if tc.custom {
				tpl := filepath.Join(filepath.Dir(md), "custom.typ")
				if err := os.WriteFile(tpl, []byte(`#let template(..args, body) = { body }`), 0o644); err != nil {
					t.Fatal(err)
				}
				args = append(args, "-t", tpl)
			}
			args = append(args, tc.args...)

			_, err := runCompile(t, args...)
			if err == nil {
				t.Fatal("a gate with no wording-independent floor must refuse an unmeasured typst")
			}
			if !strings.Contains(err.Error(), "0.99.0") || !strings.Contains(err.Error(), "--allow-unmeasured-typst") {
				t.Errorf("error should name the version and the escape hatch; got %q", err)
			}
			if _, statErr := os.Stat(out); statErr == nil {
				t.Error("a refused document was left at the caller's output path")
			}

			// The escape hatch must actually work, or the refusal is a wall.
			if _, err := runCompile(t, append(args, "--allow-unmeasured-typst")...); err != nil {
				t.Fatalf("--allow-unmeasured-typst must let the gate run: %v", err)
			}
		})
	}
}

// ...but --strict-fonts on a template whose chains WERE read keeps the note, because
// fonts.Missing underneath it survives a rewording. Refusing here would be B2
// again: a correct configuration turned away.
func TestUnmeasuredTypstOnlyNotesWhenTheGateHasAFloor(t *testing.T) {
	fakeTypst{stderr: realWording, fontList: allBundledPrimaries, version: "0.99.0 (cafebabe)"}.install(t)
	md, out := fixture(t)

	stderr, err := runCompile(t, md, out, "--strict-fonts")
	if err != nil {
		t.Fatalf("--strict-fonts on the bundled template has a floor and must not refuse: %v", err)
	}
	if !strings.Contains(stderr, "0.99.0") {
		t.Errorf("stderr should still note the unmeasured version; got %q", stderr)
	}
	if _, statErr := os.Stat(out); statErr != nil {
		t.Errorf("the PDF should have been delivered: %v", statErr)
	}
}
