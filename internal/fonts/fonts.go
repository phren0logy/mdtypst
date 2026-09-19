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

// SubstitutionWarning renders what typst actually reported during a compile.
//
// This is deliberately an observation, not a verdict. Warn (above) is a
// preflight against the roles this package knows about, so it says nothing
// about a custom template and nothing about what the compile did. This one is
// the compile's own account of itself: these are the families typst looked for
// and did not find, so any text asking for them came out in something else.
// Whether that something else is acceptable depends on the chain, which is why
// the line points at `mdtypst check` rather than guessing.
func SubstitutionWarning(unresolved []string) string {
	if len(unresolved) == 0 {
		return ""
	}
	return ui.Err.Render("font substitution: typst could not find " +
		strings.Join(unresolved, ", ") +
		" — text requesting those families was rendered in another face; run `mdtypst check`")
}
