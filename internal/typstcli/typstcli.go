package typstcli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/phren0logy/mdtypst/internal/fontcache"
)

func Available() bool { _, err := exec.LookPath("typst"); return err == nil }

func TinymistAvailable() bool { _, err := exec.LookPath("tinymist"); return err == nil }

// inputArgs renders the collected template variables as typst --input flags.
// Keys are sorted for deterministic, testable output; ordering does not affect
// correctness because the driver substitutes in a single regex pass.
func inputArgs(values map[string]string) []string {
	if len(values) == 0 {
		return nil
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	a := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		a = append(a, "--input", "var:"+k+"="+values[k])
	}
	return a
}

// fontPathArgs renders the bundled-font directory as a typst --font-path flag.
//
// **Every typst invocation gets the same one, `fonts` included.** They have to
// agree: `Fonts()` is what the role preflight and the --strict-fonts floor read,
// so a compile that can see Source Sans 3 while `typst fonts` cannot would make
// the gate report a role missing from a document that rendered it correctly —
// and the reverse, which is worse. This is the same property
// `apps/web/cli/lib/report-fonts.ts` relies on from the other side.
//
// --font-path ADDS a directory (DOCUMENTED: `typst compile --help`, typst
// 0.15.1 (9dfd3a08), "Adds additional directories that are recursively searched
// for fonts"), so an installed system copy of the same family is still found
// and nothing a user already had stops working.
//
// Empty when the bundled fonts are not installed, so a user whose data
// directory could not be written gets the pre-existing behaviour rather than a
// flag pointing at nothing. MEASURED, same typst: a --font-path naming a
// missing directory is accepted and ignored, so this guard is belt-and-braces
// rather than load-bearing — but a future typst that rejected it would
// otherwise break every command at once.
func fontPathArgs() []string {
	if !fontcache.Installed() {
		return nil
	}
	return []string{"--font-path", fontcache.Dir()}
}

func CompileArgs(root, driver, out, mdfile string, values map[string]string, fontPath []string) []string {
	a := []string{"compile", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, fontPath...)
	a = append(a, inputArgs(values)...)
	a = append(a, "--diagnostic-format", "short", driver)
	if out != "" {
		a = append(a, out)
	}
	return a
}

func WatchArgs(root, driver, out, mdfile string, values map[string]string, fontPath []string, passthrough []string) []string {
	a := []string{"watch", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, fontPath...)
	a = append(a, inputArgs(values)...)
	a = append(a, driver)
	if out != "" {
		a = append(a, out)
	}
	return append(a, passthrough...)
}

// CompileResult reports what the compile did beyond succeeding or failing.
//
// It exists because typst signals font substitution only as stderr warnings
// with an exit status of 0 (see fontWarningPrefix). A caller that wants to
// refuse a document rendered in the wrong typeface — mdtypst's own font gates,
// or any program driving mdtypst — needs that fact as a value, not as text it
// has to scrape back out of a stream.
type CompileResult struct {
	// UnresolvedFonts lists, deduplicated and in first-seen order, every font
	// family the document asked for that typst could not find.
	//
	// Read the limit in fontWarningPrefix before building anything on this: a
	// non-empty slice means some entry of some chain was unavailable, and says
	// NOTHING about whether the chain as a whole resolved. On the default
	// template it is non-empty on every machine, because the chains name
	// Windows and macOS faces that cannot all be present at once. It answers
	// exactly one question exactly: was family X available? — which is what
	// RequireUnresolved uses it for.
	UnresolvedFonts []string

	// UnparsedFontDiagnostics holds font-related stderr lines this package
	// could not read (see fontishRe). Non-empty means the family list is
	// incomplete by an unknown amount, so any gate depending on it must
	// refuse rather than pass.
	UnparsedFontDiagnostics []string
}

// Compile runs typst and returns what it said about fonts.
//
// stderr receives typst's diagnostics; pass cmd.ErrOrStderr() so the raw output
// and mdtypst's own summary land on the same stream and a test can observe
// both. A nil stderr falls back to os.Stderr.
func Compile(stderr io.Writer, root, driver, out, mdfile string, values map[string]string) (CompileResult, error) {
	if stderr == nil {
		stderr = os.Stderr
	}
	cmd := exec.Command("typst", CompileArgs(root, driver, out, mdfile, values, fontPathArgs())...)
	// compile uses --diagnostic-format short (one line per diagnostic), so the
	// per-entry "unknown font family" warnings can be captured line-by-line and
	// replaced with a single summary the caller emits. Every other stderr line
	// — errors, warnings of any other kind, and any font line that did not
	// parse — passes through untouched.
	diags := newFontDiagnostics()
	fw := newFilterWriter(stderr, diags.consume)
	cmd.Stdout, cmd.Stderr = os.Stdout, fw
	err := cmd.Run()
	fw.flush()
	return CompileResult{
		UnresolvedFonts:         diags.Families(),
		UnparsedFontDiagnostics: diags.Unparsed(),
	}, err
}

// diagnosticsMeasuredPrefix is the typst series whose stderr wording every
// MEASURED claim in this package was taken from. It is a prefix match on
// major.minor: patch releases do not rephrase diagnostics, minor ones may.
const diagnosticsMeasuredPrefix = "0.15."

var versionRe = regexp.MustCompile(`\b(\d+\.\d+\.\d+)\b`)

// Version returns the installed typst's version, e.g. "0.15.1".
func Version() (string, error) {
	out, err := exec.Command("typst", "--version").Output()
	if err != nil {
		return "", err
	}
	m := versionRe.FindStringSubmatch(string(out))
	if m == nil {
		return "", fmt.Errorf("could not read a version from %q", strings.TrimSpace(string(out)))
	}
	return m[1], nil
}

// DiagnosticsMeasuredFor reports whether this package's font-warning parsing
// was measured against the given typst version. A false answer is not a
// failure — it means the wording is unverified here, which a strict caller
// should say out loud rather than quietly rely on.
func DiagnosticsMeasuredFor(version string) bool {
	return strings.HasPrefix(version, diagnosticsMeasuredPrefix)
}

// MeasuredVersionSeries is the typst series named in this package's MEASURED
// claims, for use in messages.
const MeasuredVersionSeries = diagnosticsMeasuredPrefix + "x"

func PreviewArgs(root, driver, mdfile string, values map[string]string, fontPath []string, passthrough []string) []string {
	a := []string{"preview", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, fontPath...)
	a = append(a, inputArgs(values)...)
	a = append(a, driver)
	return append(a, passthrough...)
}

// Preview runs tinymist's live browser preview against the driver.
func Preview(root, driver, mdfile string, values map[string]string, passthrough []string) error {
	// tinymist takes --font-path with the same meaning (DOCUMENTED:
	// `tinymist preview --help`, "Add additional directories that are
	// recursively searched for fonts"), so the preview is set in the same
	// faces as the compile rather than in whatever the machine happens to
	// have.
	cmd := exec.Command("tinymist", PreviewArgs(root, driver, mdfile, values, fontPathArgs(), passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Watch(root, driver, out, mdfile string, values map[string]string, passthrough []string) error {
	cmd := exec.Command("typst", WatchArgs(root, driver, out, mdfile, values, fontPathArgs(), passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// Fonts lists the families typst can see, INCLUDING the bundled ones.
//
// It must enumerate exactly the set a compile sees — see fontPathArgs. A
// mismatch here does not produce a wrong document; it produces a wrong verdict
// about one, in both directions.
func Fonts() ([]string, error) {
	out, err := exec.Command("typst", append([]string{"fonts"}, fontPathArgs()...)...).Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}
