package cmd

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

// checkFontGates decides whether a successfully-compiled PDF may be kept.
//
// The shape of this function is dictated by one measured fact about typst
// (see typstcli.fontWarningPrefix): a font chain where nothing resolved and a
// font chain whose fallback worked produce the SAME stderr — one warning per
// unavailable entry, exit 0, and no line naming the face that was used. So
// "some family was unavailable" is not a question worth gating on; on the
// bundled template it is true on every machine, because the chains name
// Windows and macOS faces that cannot all be installed at once. A gate built
// on it fails on the best possible outcome and therefore never gets switched
// on, which is the same as having no gate.
//
// Two questions CAN be answered exactly, so those are the two gates:
//
//   - --strict-fonts: did any typographic ROLE resolve to nothing? That is
//     fonts.Missing, computed from `typst fonts` rather than from the warning
//     text, and it is precisely the question a signed-report pipeline asks. It
//     is meaningful only for the bundled template, because the role table
//     describes that template's chains and no other.
//   - --require-font NAME: was this exact family unavailable? That needs no
//     knowledge of the template, so it is the gate that works for a custom one.
//
// --strict-fonts additionally refuses when a font-related diagnostic could not
// be parsed. The family list is built by matching typst's wording; if that
// wording changes the list silently empties, and a gate that reads an empty
// list as "nothing wrong" fails open into exactly the silent-wrong-PDF failure
// this whole mechanism exists to prevent.
func checkFontGates(
	cmd *cobra.Command,
	res typstcli.CompileResult,
	ref templateref.Ref,
	loadInstalled func() []string,
	strictFonts bool,
	requireFonts []string,
	allowUnmeasured bool,
) error {
	if !strictFonts && len(requireFonts) == 0 {
		return nil
	}

	var problems []error

	problems = append(problems, versionProblems(cmd, ref, strictFonts, requireFonts, allowUnmeasured)...)

	// Fail closed on anything font-related we could not read — for EVERY gate,
	// not just --strict-fonts. Both gates read the same parsed family list, and
	// that list is built by matching typst's wording; if the wording changes it
	// silently empties, and a gate reading an empty list as "the family was
	// there" passes a document it never checked. --require-font is the gate
	// custom-template users are pointed at, so leaving it without this backstop
	// left the fail-open defect alive exactly where it mattered most.
	// Listing the offending lines matters: the fix is to teach the parser the
	// new wording, and that is not actionable without the text.
	if n := len(res.UnparsedFontDiagnostics); n > 0 {
		problems = append(problems, fmt.Errorf(
			"a font diagnostic could not be read, so the font check is not conclusive and the output is refused; %d unreadable line(s):\n  %s",
			n, strings.Join(res.UnparsedFontDiagnostics, "\n  ")))
	}

	if missing := fonts.RequireUnresolved(res.UnresolvedFonts, requireFonts); len(missing) > 0 {
		problems = append(problems, fmt.Errorf("required %s unavailable: typst could not find %s (--require-font)",
			familyWord(len(missing)), fonts.Quote(missing)))
	}

	if strictFonts {
		problems = append(problems, strictFontProblems(cmd, res, ref, loadInstalled)...)
	}

	return errors.Join(problems...)
}

func strictFontProblems(
	cmd *cobra.Command,
	res typstcli.CompileResult,
	ref templateref.Ref,
	loadInstalled func() []string,
) []error {
	var problems []error

	if !ref.IsBundled() {
		// The role table describes the bundled template's chains. Against a
		// custom template it is not merely approximate, it is unrelated: it
		// would report every role satisfied for a document rendering entirely
		// in a face nobody has.
		//
		// This is a question mdtypst does not answer today, NOT one that cannot
		// be answered. The produced PDF names the faces actually used, and
		// `TYPST_IGNORE_SYSTEM_FONTS=true typst fonts` yields typst's embedded
		// set at runtime with no list to maintain; a face in the PDF that is in
		// the embedded set and was not named by the template proves a chain
		// resolved to nothing, for any template. See the follow-up issue linked
		// from the README's Fonts section.
		fmt.Fprintln(cmd.ErrOrStderr(),
			"note: --strict-fonts does not check typographic roles against a custom template (-t) today; it checked only that every font diagnostic was readable. Use --require-font to name the families this template needs.")
		return problems
	}

	// Two role checks, and a role is reported unsatisfied if EITHER says so.
	//
	// fonts.Missing reads `typst fonts` and so is independent of the diagnostic
	// wording — a floor that survives a typst rewording. fonts.UnsatisfiedRoles
	// reads the parsed family list and is exact where Missing is generous: its
	// substring match lets an installed "Equity A Caps" stand in for the role
	// font "Equity A", which MEASURED produces a PDF whose body is typst's
	// embedded LibertinusSerif while the gate exits 0. Neither alone is both
	// exact and wording-independent, so the gate takes the union.
	unsatisfied := unionRoles(fonts.Missing(loadInstalled()), fonts.UnsatisfiedRoles(res.UnresolvedFonts))
	if len(unsatisfied) > 0 {
		// Deliberately not "rendered in a face the template did not choose":
		// the chain may have fallen through to Georgia or Courier New, which
		// the template does name. What is certain is that the preferred face
		// for the role was unavailable; what it landed on is not knowable from
		// typst's output.
		problems = append(problems, fmt.Errorf(
			"no preferred font installed for %s — the template's chain for %s fell through to a generic fallback or to typst's embedded face (--strict-fonts)",
			strings.Join(unsatisfied, ", "), roleWord(len(unsatisfied))))
	}
	return problems
}

// versionProblems decides what an unmeasured typst means for the gates in play.
//
// Two of them have no wording-independent floor: --require-font reads only the
// parsed family list, and --strict-fonts under a custom template can do nothing
// but check that the diagnostics were readable. For those, a typst whose
// diagnostic wording this repo has never measured is not a caveat — it is an
// unverified toolchain underneath a gate whose entire job is to refuse a
// document. MEASURED: rewording one noun, `unknown font family:` to
// `unknown face:`, leaves both lists empty and both gates silent. No vocabulary
// list wins that race, so the answer is to refuse the unknown rather than to
// keep guessing at it.
//
// This is not B2 in new clothes. B2 refused a CORRECT configuration and so
// could never be switched on; this refuses an UNVERIFIED one, and it has two
// escapes an operator controls: pin typst to the measured series, or pass
// --allow-unmeasured-typst, which is self-documenting in a CI log in a way
// that quietly bumping a constant in this repo is not.
//
// --strict-fonts on the bundled template keeps the old note instead, because
// there it has fonts.Missing underneath it: a rewording degrades that gate to a
// sound check rather than to silence.
func versionProblems(
	cmd *cobra.Command,
	ref templateref.Ref,
	strictFonts bool,
	requireFonts []string,
	allowUnmeasured bool,
) []error {
	v, err := typstcli.Version()
	if err != nil || typstcli.DiagnosticsMeasuredFor(v) {
		return nil
	}

	floorless := len(requireFonts) > 0 || (strictFonts && !ref.IsBundled())
	if !floorless || allowUnmeasured {
		fmt.Fprintf(cmd.ErrOrStderr(),
			"note: mdtypst's font-diagnostic parsing was measured against typst %s; you are running %s\n",
			typstcli.MeasuredVersionSeries, v)
		return nil
	}

	which := "--require-font"
	if len(requireFonts) == 0 {
		which = "--strict-fonts against a custom template"
	}
	return []error{fmt.Errorf(
		"typst %s is outside the series mdtypst measured its font diagnostics against (%s), and %s has nothing to fall back on if the wording changed — install a typst %s, or pass --allow-unmeasured-typst to accept the risk",
		v, typstcli.MeasuredVersionSeries, which, typstcli.MeasuredVersionSeries)}
}

func roleWord(n int) string {
	if n == 1 {
		return "that role"
	}
	return "those roles"
}

// unionRoles merges two role-label lists, keeping fonts.Roles order and
// dropping duplicates.
func unionRoles(a, b []string) []string {
	in := make(map[string]bool, len(a)+len(b))
	for _, l := range a {
		in[l] = true
	}
	for _, l := range b {
		in[l] = true
	}
	var out []string
	for _, r := range fonts.Roles {
		if in[r.Label] {
			out = append(out, r.Label)
		}
	}
	return out
}

func familyWord(n int) string {
	if n == 1 {
		return "font family"
	}
	return "font families"
}

// pendingOutput is a scratch file beside the caller's destination that becomes
// the destination only on promote. A rejected document must not be left at the
// path the caller named: the next step of a pipeline reads the path, not the
// exit status, so a PDF that failed its font gate and stayed on disk has not
// been rejected at all.
type pendingOutput struct {
	path string
	dest string
	done bool
}

func newPendingOutput(dest string) (*pendingOutput, error) {
	dir := filepath.Dir(dest)
	base := filepath.Base(dest)
	// The scratch name must keep the .pdf extension: typst infers the output
	// format from it and refuses a path it cannot classify. The leading dot
	// keeps it hidden, and the random middle keeps two concurrent compiles to
	// the same destination from colliding.
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	path, err := createScratch(dir, "."+stem+".", filepath.Ext(base))
	if err != nil {
		return nil, fmt.Errorf("cannot write near the output path %s: %w", dest, err)
	}
	// typst writes the file itself; it only needs a name it may overwrite.
	return &pendingOutput{path: path, dest: dest}, nil
}

// createScratch makes an empty file with the mode a normal create would give
// it, and returns its path.
//
// It exists instead of os.CreateTemp because CreateTemp hardcodes 0600 and
// ignores the umask. typst truncates the file in place rather than unlinking
// and recreating it, so that 0600 survives both the compile and the rename,
// and the delivered PDF ends up private where it used to be world-readable —
// a regression that only surfaces one step downstream, when some other uid in
// a pipeline cannot read the report. Passing 0666 puts the decision back where
// it belongs: the kernel subtracts the process umask, exactly as it does for
// the file typst would otherwise have created at the destination itself.
func createScratch(dir, prefix, suffix string) (string, error) {
	for range 10000 {
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", err
		}
		path := filepath.Join(dir, prefix+hex.EncodeToString(b[:])+suffix)
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(path)
			return "", err
		}
		return path, nil
	}
	return "", fmt.Errorf("could not find an unused scratch name in %s", dir)
}

// promote moves the scratch file onto the destination. Same directory, so the
// rename is atomic and cannot cross a filesystem boundary.
func (p *pendingOutput) promote() error {
	if err := os.Rename(p.path, p.dest); err != nil {
		return fmt.Errorf("could not move the compiled PDF to %s: %w", p.dest, err)
	}
	p.done = true
	return nil
}

// cleanup removes the scratch file unless it was promoted. Safe to call twice.
func (p *pendingOutput) cleanup() {
	if !p.done {
		_ = os.Remove(p.path)
	}
}
