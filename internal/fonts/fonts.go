package fonts

import (
	"strings"

	"charm.land/lipgloss/v2/table"
	"github.com/phren0logy/mdtypst/internal/ui"
)

// Required is the ordered list of fonts that mdtypst templates expect.
// Concourse OT 3 is used for headings; Concourse OT 6 for the cover title.
var Required = []string{"Equity OT A", "Concourse OT 3", "Concourse OT 6", "Triplicate OT B"}

// Missing returns the elements of Required that are absent from installed.
// Matching is case-insensitive substring search against the joined list.
func Missing(installed []string) []string {
	joined := strings.ToLower(strings.Join(installed, "\n"))
	var miss []string
	for _, f := range Required {
		if !strings.Contains(joined, strings.ToLower(f)) {
			miss = append(miss, f)
		}
	}
	return miss
}

// Table renders a lipgloss table showing each required font and its status.
func Table(installed []string) string {
	missSet := map[string]bool{}
	for _, m := range Missing(installed) {
		missSet[m] = true
	}
	t := table.New().Headers("Font", "Status")
	for _, f := range Required {
		if missSet[f] {
			t.Row(f, ui.Err.Render(ui.Cross+" missing"))
		} else {
			t.Row(f, ui.OK.Render(ui.Check+" found"))
		}
	}
	return t.String()
}

// Warn returns a one-line warning if any required fonts are missing, or "".
func Warn(installed []string) string {
	miss := Missing(installed)
	if len(miss) == 0 {
		return ""
	}
	return ui.Err.Render("missing fonts (falling back): " + strings.Join(miss, ", "))
}
