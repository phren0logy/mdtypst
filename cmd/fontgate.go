package cmd

import (
	"errors"
	"fmt"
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
) error {
	var problems []error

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

	// Fail closed on anything font-related we could not read. Listing the
	// offending lines matters: the fix is to teach the parser the new wording,
	// and that is not actionable without the text.
	if n := len(res.UnparsedFontDiagnostics); n > 0 {
		problems = append(problems, fmt.Errorf(
			"a font diagnostic could not be read, so the font check is not conclusive and --strict-fonts refuses the output; %d unreadable line(s):\n  %s",
			n, strings.Join(res.UnparsedFontDiagnostics, "\n  ")))
	}

	// The wording the parser depends on was measured against one typst series.
	// This is a warning rather than a refusal on purpose: an unmeasured version
	// whose diagnostics all parsed is not evidence of a problem, and refusing
	// every future typst release would make the flag unshippable again — the
	// defect this gate was reshaped to fix. The unreadable-line check above is
	// what actually catches a rewording.
	if v, err := typstcli.Version(); err == nil && !typstcli.DiagnosticsMeasuredFor(v) {
		fmt.Fprintf(cmd.ErrOrStderr(),
			"note: mdtypst's font-diagnostic parsing was measured against typst %s; you are running %s\n",
			typstcli.MeasuredVersionSeries, v)
	}

	if !ref.IsBundled() {
		// The role table describes the bundled template's chains. Against a
		// custom template it is not merely approximate, it is unrelated: it
		// would report every role satisfied for a document rendering entirely
		// in a face nobody has. Saying so is the only honest option, and
		// --require-font is the gate that does apply.
		fmt.Fprintln(cmd.ErrOrStderr(),
			"note: --strict-fonts cannot check typographic roles against a custom template (-t); it checked only that every font diagnostic was readable. Use --require-font to name the families this template needs.")
		return problems
	}

	if missing := fonts.Missing(loadInstalled()); len(missing) > 0 {
		problems = append(problems, fmt.Errorf(
			"no installed font for %s — the document was rendered in a face the template did not choose (--strict-fonts)",
			strings.Join(missing, ", ")))
	}
	return problems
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
	f, err := os.CreateTemp(dir, "."+stem+".*"+filepath.Ext(base))
	if err != nil {
		return nil, fmt.Errorf("cannot write near the output path %s: %w", dest, err)
	}
	path := f.Name()
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return nil, err
	}
	// typst writes the file itself; it only needs a name it may overwrite.
	return &pendingOutput{path: path, dest: dest}, nil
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
