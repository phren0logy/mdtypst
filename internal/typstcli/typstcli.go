package typstcli

import (
	"os"
	"os/exec"
	"sort"
	"strings"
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

func CompileArgs(root, driver, out, mdfile string, values map[string]string) []string {
	a := []string{"compile", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, inputArgs(values)...)
	a = append(a, "--diagnostic-format", "short", driver)
	if out != "" {
		a = append(a, out)
	}
	return a
}

func WatchArgs(root, driver, out, mdfile string, values map[string]string, passthrough []string) []string {
	a := []string{"watch", "--root", root, "--input", "mdfile=" + mdfile}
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
// refuse a document rendered in the wrong typeface — mdtypst's own
// --strict-fonts, or any program driving mdtypst — needs that fact as a value,
// not as text it has to scrape back out of a stream.
type CompileResult struct {
	// UnresolvedFonts lists, deduplicated and in first-seen order, every font
	// family the document asked for that typst could not find. A non-empty
	// slice means at least one text run did not get its requested face; it
	// does NOT by itself mean the document is wrong, because a later entry in
	// the same fallback chain may have matched. It is always worth reporting:
	// an empty slice is the only state that guarantees the PDF uses exactly
	// the typefaces the template named.
	UnresolvedFonts []string
}

func Compile(root, driver, out, mdfile string, values map[string]string) (CompileResult, error) {
	cmd := exec.Command("typst", CompileArgs(root, driver, out, mdfile, values)...)
	// compile uses --diagnostic-format short (one line per diagnostic), so the
	// per-entry "unknown font family" warnings can be captured line-by-line and
	// replaced with a single summary the caller emits. Every other stderr line
	// — errors, warnings of any other kind — passes through untouched.
	fonts := newFontWarnings()
	fw := newFilterWriter(os.Stderr, fonts.consume)
	cmd.Stdout, cmd.Stderr = os.Stdout, fw
	err := cmd.Run()
	fw.flush()
	return CompileResult{UnresolvedFonts: fonts.Families()}, err
}

func PreviewArgs(root, driver, mdfile string, values map[string]string, passthrough []string) []string {
	a := []string{"preview", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, inputArgs(values)...)
	a = append(a, driver)
	return append(a, passthrough...)
}

// Preview runs tinymist's live browser preview against the driver.
func Preview(root, driver, mdfile string, values map[string]string, passthrough []string) error {
	cmd := exec.Command("tinymist", PreviewArgs(root, driver, mdfile, values, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Watch(root, driver, out, mdfile string, values map[string]string, passthrough []string) error {
	cmd := exec.Command("typst", WatchArgs(root, driver, out, mdfile, values, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Fonts() ([]string, error) {
	out, err := exec.Command("typst", "fonts").Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}
