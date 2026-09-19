package fonts

import (
	"strings"

	"charm.land/lipgloss/v2/table"
	"github.com/phren0logy/mdtypst/internal/ui"
)

// Role is a typographic role and the Butterick fonts that satisfy it, in
// preference order. A role is satisfied if ANY of its fonts is installed.
// Generic system fallbacks (Georgia/Arial/Courier) are intentionally excluded:
// if only those are present the role renders in a generic face, which the
// preflight should flag.
type Role struct {
	Label string
	Fonts []string
}

// Roles mirror the template's font chains (Butterick names only). The check is
// fallback-aware: e.g. the cover title is satisfied by "Concourse OT 6" OR the
// older-named "Concourse 6".
var Roles = []Role{
	{"Body", []string{"Equity OT A", "Equity A"}},
	{"Headings", []string{"Concourse OT 3", "Concourse 3"}},
	{"Cover title", []string{"Concourse 6 Caps", "Concourse OT 4", "Concourse 4"}},
	{"Monospace", []string{"Triplicate OT B", "Triplicate B"}},
}

// resolve returns the first font in the role that is installed, or "".
// Matching is case-insensitive substring search against the joined list.
func resolve(installed []string, r Role) string {
	joined := strings.ToLower(strings.Join(installed, "\n"))
	for _, f := range r.Fonts {
		if strings.Contains(joined, strings.ToLower(f)) {
			return f
		}
	}
	return ""
}

// Missing returns the labels of roles with no acceptable font installed.
func Missing(installed []string) []string {
	var miss []string
	for _, r := range Roles {
		if resolve(installed, r) == "" {
			miss = append(miss, r.Label)
		}
	}
	return miss
}

// Table renders each role, the font it will actually use, and its status.
func Table(installed []string) string {
	t := table.New().Headers("Role", "Font", "Status")
	for _, r := range Roles {
		if f := resolve(installed, r); f != "" {
			t.Row(r.Label, f, ui.OK.Render(ui.Check+" found"))
		} else {
			t.Row(r.Label, strings.Join(r.Fonts, " / "), ui.Err.Render(ui.Cross+" missing"))
		}
	}
	return t.String()
}

// Warn returns a one-line warning if any role has no acceptable font, or "".
func Warn(installed []string) string {
	miss := Missing(installed)
	if len(miss) == 0 {
		return ""
	}
	return ui.Err.Render("no installed font for: " + strings.Join(miss, ", "))
}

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
// missing and points at the two checks that can actually answer the question.
//
// produced tells it whether a PDF exists: claiming anything "was rendered" is
// false when the compile failed before writing one.
func SubstitutionNote(unresolved []string, produced bool) string {
	if len(unresolved) == 0 {
		return ""
	}
	if !produced {
		return ui.Info.Render("fonts: typst did not find " + quoteAll(unresolved) +
			" (reported for completeness; the compile failed, so no PDF was written)")
	}
	return ui.Info.Render("fonts: typst did not find " + quoteAll(unresolved) +
		" — each font list falls through to its next entry; run `mdtypst check` to see which roles resolved")
}

// RequireUnresolved returns the families in required that typst could not find,
// matched case-insensitively because typst lowercases the names it echoes back.
//
// This is the one question the unresolved-family list answers exactly: was
// family X available? It needs no knowledge of the template, so it is the gate
// that works for a custom one, where the Roles table above is blind.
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
