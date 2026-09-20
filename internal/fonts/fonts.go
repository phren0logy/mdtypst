package fonts

import (
	"strings"

	"github.com/phren0logy/mdtypst/internal/ui"
)

// quoteAll renders families as quoted, comma-separated items. Quoting is not
// decoration: a family name may itself contain a comma, and a bare `", "` join
// makes one family indistinguishable from two.
func quoteAll(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = `"` + n + `"`
	}
	return strings.Join(q, ", ")
}

// NoteContext is what SubstitutionNote needs to know about the run to avoid
// saying something untrue about it.
type NoteContext struct {
	// Produced reports whether a PDF was written. Claiming anything about how
	// text "was rendered" is false when the compile failed before writing one.
	Produced bool
	// Template is the resolved template spec when it is NOT the bundled one,
	// and "" when it is. `mdtypst check` reads the chains out of whichever
	// template it is given, so this is what turns the pointer into a command
	// that reports on the template the run actually used rather than on one
	// the user is not using.
	Template string
}

// SubstitutionNote renders what typst reported about fonts during a compile.
//
// It is an observation with no verdict attached, and it is styled as
// information rather than as an error, because on the default template it is
// printed on every correct run: the chains name Windows and macOS faces on
// purpose, so some entry is always unavailable. An alarm that sounds every
// time is the noise the original stderr filter was built to suppress, and
// re-raising it in red would only have reworded that problem.
//
// It also declines to say what the text was rendered in. typst does not report
// that, and a chain that fell through to nothing produces the same lines as a
// chain whose fallback worked — so the honest note names the families that were
// missing and points at the check that can answer the question for the template
// actually in use.
func SubstitutionNote(unresolved []string, ctx NoteContext) string {
	if len(unresolved) == 0 {
		return ""
	}
	if !ctx.Produced {
		return ui.Info.Render("fonts: typst did not find " + quoteAll(unresolved) +
			" (reported for completeness; the compile failed, so no PDF was written)")
	}
	pointer := "run `mdtypst check` to see which roles resolved"
	if ctx.Template != "" {
		pointer = "run `mdtypst check -t " + ctx.Template + "` to see which roles resolved against this template"
	}
	return ui.Info.Render("fonts: typst did not find " + quoteAll(unresolved) +
		" — each font list falls through to its next entry; " + pointer)
}

// RequireUnresolved returns the families in required that typst could not find,
// matched case-insensitively because typst lowercases the names it echoes back.
//
// This is the one question the unresolved-family list answers exactly: was
// family X available? It needs no knowledge of the template at all, which is
// why it survives a template whose chains could not be read — the one case
// where the role checks have nothing to say.
func RequireUnresolved(unresolved, required []string) []string {
	if len(required) == 0 {
		return nil
	}
	lower := make(map[string]bool, len(unresolved))
	for _, u := range unresolved {
		lower[strings.ToLower(strings.TrimSpace(u))] = true
	}
	var missing []string
	for _, r := range required {
		if lower[strings.ToLower(strings.TrimSpace(r))] {
			missing = append(missing, r)
		}
	}
	return missing
}

// Quote exposes quoteAll for callers rendering the same kind of list.
func Quote(names []string) string { return quoteAll(names) }
