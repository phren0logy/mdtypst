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
	// Chain is the `#let <Chain> = (…)` tuple in templates/lib.typ that this
	// role describes. TestRolesMatchTemplateChains reads the template and
	// asserts Fonts is an ordered subsequence of that tuple. The dangerous
	// direction is a Fonts entry ABSENT from the chain: typst never looks for
	// it, so it never appears in the unresolved list, so UnsatisfiedRoles
	// reports the role permanently satisfied and the gate is silently off for
	// it, with no symptom anywhere.
	Chain string
}

// Roles mirror the template's font chains (Butterick names only). The check is
// fallback-aware: e.g. the cover title is satisfied by "Concourse OT 6" OR the
// older-named "Concourse 6".
var Roles = []Role{
	{"Body", []string{"Equity OT A", "Equity A"}, "body-font"},
	{"Headings", []string{"Concourse OT 3", "Concourse 3"}, "heading-font"},
	{"Cover title", []string{"Concourse 6 Caps", "Concourse OT 4", "Concourse 4"}, "title-font"},
	{"Monospace", []string{"Triplicate OT B", "Triplicate B"}, "mono-font"},
}

// resolve returns the first font of the role that is installed, or "".
//
// Matching is on the WHOLE family name, case-insensitively. It used to be a
// substring search against the joined list, which meant an installed
// "Equity A Caps" satisfied the role font "Equity A" — and MEASURED on typst
// 0.15.1, a machine carrying the Caps variant without the text variant
// produces a PDF whose body is LibertinusSerif-Regular while every role
// reports found. `typst fonts` prints one exact family per line, so there is
// nothing a substring buys: it only ever let a longer, different family stand
// in for the one asked for.
//
// That was tolerable while Missing was advisory. It is not tolerable now that
// Missing is half of --strict-fonts, where it is the half that survives a
// typst rewording — a floor that reinstates the very defect it is a floor
// against is not a floor.
func resolve(installed []string, r Role) string {
	have := make(map[string]bool, len(installed))
	for _, i := range installed {
		have[strings.ToLower(strings.TrimSpace(i))] = true
	}
	for _, f := range r.Fonts {
		if have[strings.ToLower(strings.TrimSpace(f))] {
			return f
		}
	}
	return ""
}

// Missing returns the labels of roles with no acceptable font installed.
//
// It reads `typst fonts` rather than typst's diagnostics, so it is independent
// of the wording this repo has to parse elsewhere — which is why the gate keeps
// it alongside the exact-but-wording-dependent UnsatisfiedRoles. Since resolve
// now compares whole names, the two agree on the configuration that used to
// split them, and a typst rewording degrades the gate to a sound check instead
// of to a hole.
func Missing(installed []string) []string {
	var miss []string
	for _, r := range Roles {
		if resolve(installed, r) == "" {
			miss = append(miss, r.Label)
		}
	}
	return miss
}

// UnsatisfiedRoles returns the labels of roles for which typst could not find a
// single font of the chain, given the families it reported as unresolvable.
//
// This is the exact answer Missing only approximates, and it needs no new data
// source: every font named in Roles also appears in the bundled template's
// chains, so typst looked for each one and said so when it could not find it.
// A role is satisfied exactly when some entry of its chain is absent from that
// list. Names are compared whole and case-insensitively — typst echoes the
// family back lowercased — so "Equity A Caps" can no longer stand in for
// "Equity A".
//
// It is only meaningful for the bundled template, because Roles describes that
// template's chains and no other.
func UnsatisfiedRoles(unresolved []string) []string {
	miss := make(map[string]bool, len(unresolved))
	for _, u := range unresolved {
		miss[strings.ToLower(strings.TrimSpace(u))] = true
	}
	var unsatisfied []string
	for _, r := range Roles {
		found := false
		for _, f := range r.Fonts {
			if !miss[strings.ToLower(strings.TrimSpace(f))] {
				found = true
				break
			}
		}
		if !found {
			unsatisfied = append(unsatisfied, r.Label)
		}
	}
	return unsatisfied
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

// NoteContext is what SubstitutionNote needs to know about the run to avoid
// saying something untrue about it.
type NoteContext struct {
	// Produced reports whether a PDF was written. Claiming anything about how
	// text "was rendered" is false when the compile failed before writing one.
	Produced bool
	// Bundled reports whether the bundled template was used. `mdtypst check`
	// describes the bundled template's roles, so pointing a user of a custom
	// template at it sends them to a report about a template they are not
	// using.
	Bundled bool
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
	if !ctx.Bundled {
		pointer = "use `--require-font` to make this template's required families a hard requirement"
	}
	return ui.Info.Render("fonts: typst did not find " + quoteAll(unresolved) +
		" — each font list falls through to its next entry; " + pointer)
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
