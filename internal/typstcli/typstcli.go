package typstcli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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

// FontPathsEnv is typst's own variable for extra font directories, read by
// `typst` and `tinymist` alike (DOCUMENTED: `typst compile --help`, typst
// 0.15.1 (9dfd3a08), `--font-path <DIR>` "[env: TYPST_FONT_PATHS=]").
const FontPathsEnv = "TYPST_FONT_PATHS"

// fontPathArgs renders every font directory a typst invocation must see as
// --font-path flags: each directory named in TYPST_FONT_PATHS, then the bundled
// font directory.
//
// **Every typst invocation gets the same list, `fonts` included.** They have to
// agree: `Fonts()` is what the role preflight and the --strict-fonts floor read,
// so a compile that can see Source Sans 3 while `typst fonts` cannot would make
// the gate report a role missing from a document that rendered it correctly —
// and the reverse, which is worse. This is the same property
// `apps/web/cli/lib/report-fonts.ts` relies on from the other side.
//
// **TYPST_FONT_PATHS has to be forwarded, because a --font-path flag REPLACES
// it.** typst reads the variable only as the default for --font-path, so once
// any flag is given the variable is ignored. MEASURED, typst 0.15.1
// (9dfd3a08): `TYPST_FONT_PATHS=A typst fonts --ignore-system-fonts
// --font-path B` does not list the font in A. Emitting only the bundled
// directory therefore made every directory a caller had put on the variable
// invisible to the compile, at exit 0 — while the caller's own `typst fonts`,
// run without the flag, still counted it as present.
//
// Order is stable: the variable's entries first, in the order given, then the
// bundled directory, so among --font-path directories a caller's own copy of a
// family sits ahead of the bundled one. That is ALL the order decides. typst
// discovers system fonts first, then its embedded fonts, then --font-path
// directories, and keeps the first face it found when two tie (SOURCE, typst
// v0.15.1 `crates/typst-cli/src/fonts.rs`, `discover_fonts`, and
// `crates/typst-library/src/text/font/book.rs`), so a system-installed copy
// of a family wins outright, and typst's embedded DejaVu Sans Mono and
// Libertinus Serif beat a copy of either on any --font-path (MEASURED by
// review of phren0logy/mdtypst#13, 2026-10-01, typst 0.15.1 (9dfd3a08)).
// An unset or empty variable contributes nothing, and the bundled
// directory is omitted when its fonts are not installed, so a user whose data
// directory could not be written never gets a flag pointing at nothing.
func fontPathArgs() []string {
	bundled := ""
	if fontcache.Installed() {
		bundled = fontcache.Dir()
	}
	return FontPathArgs(os.Getenv(FontPathsEnv), bundled)
}

// FontPathArgs is fontPathArgs with its two inputs passed in: env is the raw
// TYPST_FONT_PATHS value (os.PathListSeparator-separated) and bundled is the
// installed bundled-font directory, or "" when there is none. Empty entries are
// dropped and a directory named twice is emitted once, at its first position.
func FontPathArgs(env, bundled string) []string {
	var dirs []string
	if env != "" {
		dirs = append(dirs, filepath.SplitList(env)...)
	}
	if bundled != "" {
		dirs = append(dirs, bundled)
	}
	var a []string
	seen := map[string]bool{}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		key := filepath.Clean(d)
		if seen[key] {
			continue
		}
		seen[key] = true
		a = append(a, "--font-path", d)
	}
	return a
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

// BodySourceArgs is the typst argv that evaluates driver.GeneratorSource (read
// from stdin) and prints cmarker's generated Typst for the body as a JSON
// string. mdRootPath is the markdown's path relative to root, with a leading
// "/": a document read from stdin has no directory of its own, so its read()
// paths resolve against root (MEASURED, typst 0.15.1 (9dfd3a08)), and root is
// not always the markdown's directory (a local template elsewhere widens it).
//
// `typst eval` rather than `typst query`: query prints a deprecation warning on
// typst 0.15.1 naming eval as its replacement (MEASURED, 0.15.1 (9dfd3a08)).
// No --font-path: the generator lays out a single metadata element, no text.
func BodySourceArgs(root, mdRootPath string, values map[string]string) []string {
	a := []string{"eval", "--root", root, "--input", "mdfile=" + mdRootPath}
	a = append(a, inputArgs(values)...)
	return append(a, "--in", "-", "query(<mdtypst-body-source>).first().value")
}

// BodySource runs typst on generator (driver.GeneratorSource) and returns
// cmarker's generated Typst for the markdown body. typst's own diagnostics are
// returned in the error, so a caller can report why a body was not refreshed.
func BodySource(generator, root, mdRootPath string, values map[string]string) (string, error) {
	cmd := exec.Command("typst", BodySourceArgs(root, mdRootPath, values)...)
	cmd.Stdin = strings.NewReader(generator)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("typst eval of the body generator failed: %w\n%s", err, strings.TrimSpace(stderr.String()))
	}
	var src string
	if err := json.Unmarshal([]byte(stdout.String()), &src); err != nil {
		return "", fmt.Errorf("typst eval of the body generator printed %q, not a JSON string: %w", truncate(stdout.String(), 200), err)
	}
	return src, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
