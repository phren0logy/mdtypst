package vars

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/huh/v2"
	"github.com/phren0logy/mdtypst/internal/ui"
)

// dateFormat is how the reserved Today variable renders, e.g. "July 20, 2026".
const dateFormat = "January 2, 2006"

// ValidateOverrides rejects --var flags naming variables the document does not
// declare, so a typo fails loudly instead of silently doing nothing. The
// reserved Today name is always accepted.
func ValidateOverrides(decls []Var, overrides map[string]string) error {
	valid := map[string]bool{Today: true}
	names := make([]string, 0, len(decls)+1)
	for _, v := range decls {
		valid[v.Name] = true
		names = append(names, v.Name)
	}
	names = append(names, Today)

	var bad []string
	for k := range overrides {
		if !valid[k] {
			bad = append(bad, k)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	sort.Strings(bad)
	return fmt.Errorf("unknown variable(s): %s (this document declares: %s)",
		strings.Join(bad, ", "), strings.Join(names, ", "))
}

// Collect returns name→value for every declared variable plus the reserved
// Today. Overrides win over prompts and defaults; when interactive is false no
// form is shown and declared defaults are used, leaving the rest blank.
func Collect(decls []Var, overrides map[string]string, interactive bool, now time.Time) (map[string]string, error) {
	values := make(map[string]string, len(decls)+1)
	for _, v := range decls {
		values[v.Name] = v.Default
	}

	// Prompt only for declared variables not already supplied by a flag.
	var ask []Var
	for _, v := range decls {
		if _, ok := overrides[v.Name]; !ok {
			ask = append(ask, v)
		}
	}
	if interactive && len(ask) > 0 {
		// Fields start EMPTY with the default shown as a placeholder, so typed
		// input replaces rather than appends to it (same rationale as cmd/init.go).
		typed := make([]string, len(ask))
		fields := make([]huh.Field, 0, len(ask))
		for i, v := range ask {
			fields = append(fields, huh.NewInput().
				Title(v.Prompt).
				Placeholder(v.Default).
				Value(&typed[i]))
		}
		if err := huh.NewForm(huh.NewGroup(fields...)).WithTheme(ui.HuhTheme()).Run(); err != nil {
			// %w keeps errors.Is(err, huh.ErrUserAborted) working for any
			// caller that checks for user cancellation specifically.
			return nil, fmt.Errorf("collecting template variables: %w", err)
		}
		for i, v := range ask {
			if s := strings.TrimSpace(typed[i]); s != "" {
				values[v.Name] = s
			}
		}
	}

	for k, v := range overrides {
		values[k] = v
	}

	// The reserved date fills in only when the document neither declares nor
	// overrides it, so precedence is decided here rather than by the driver.
	// A document with no declared variables at all has opted out of templating
	// entirely, so the generated date is withheld too — an explicit --var
	// override, handled above, still passes through unconditionally.
	if _, ok := values[Today]; !ok && len(decls) > 0 {
		values[Today] = now.Format(dateFormat)
	}
	return values, nil
}
