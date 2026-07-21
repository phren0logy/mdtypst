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

// isoDateFormat is how the reserved TodayISO variable renders, e.g.
// "2026-07-20" — chosen so it sorts chronologically as a filename prefix.
const isoDateFormat = "2006-01-02"

// reservedNames lists the reserved variable names in a stable order, used
// by both ValidateOverrides and ExpandPath (path.go) to build a
// declared-names list without listing either twice when a document also
// declares its own "today" or "today-iso".
var reservedNames = []string{Today, TodayISO}

// ValidateOverrides rejects --var flags naming variables the document does not
// declare, so a typo fails loudly instead of silently doing nothing. The
// reserved Today and TodayISO names are always accepted.
func ValidateOverrides(decls []Var, overrides map[string]string) error {
	valid := map[string]bool{Today: true, TodayISO: true}
	seen := map[string]bool{}
	names := make([]string, 0, len(decls)+len(reservedNames))
	for _, v := range decls {
		valid[v.Name] = true
		if !seen[v.Name] {
			seen[v.Name] = true
			names = append(names, v.Name)
		}
	}
	for _, r := range reservedNames {
		if !seen[r] {
			seen[r] = true
			names = append(names, r)
		}
	}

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

// requiredValidator is the Huh per-field Validate function for a required
// variable's form input, following the same pattern as the Title field in
// cmd/init.go. An empty typed answer is rejected UNLESS the variable already
// has a non-empty declared default: leaving the field blank in that case
// keeps the default (see the merge logic in Collect below), so it is not
// actually missing anything and must be allowed through.
func requiredValidator(v Var) func(string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" && strings.TrimSpace(v.Default) == "" {
			return fmt.Errorf("%s is required", v.Prompt)
		}
		return nil
	}
}

// Collect returns name→value for every declared variable plus the reserved
// Today. Overrides win over prompts and defaults; when interactive is false no
// form is shown and declared defaults are used, leaving the rest blank.
//
// After overrides and any interactive answers are merged, every variable
// declared `required: true` must resolve to a non-empty value — from a
// non-empty default, a non-empty --var override, or a non-empty interactive
// answer. This check runs regardless of interactive mode: it is the
// non-interactive enforcement point (--no-input, or no TTY, per the package
// doc), and it is also the safety net for an explicit empty override
// (--var attorney=) on a required variable, which is deliberately treated as
// an error rather than a silent blank — the author asked for it to be
// required. If any required variable is still empty, Collect returns an
// error naming all of them rather than partially succeeding.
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
			field := huh.NewInput().
				Title(v.Prompt).
				Placeholder(v.Default).
				Value(&typed[i])
			if v.Required {
				field = field.Validate(requiredValidator(v))
			}
			fields = append(fields, field)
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

	var missing []string
	for _, v := range decls {
		if v.Required && strings.TrimSpace(values[v.Name]) == "" {
			missing = append(missing, v.Name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("missing required variable(s): %s", strings.Join(missing, ", "))
	}

	// The reserved dates fill in only when the document neither declares nor
	// overrides them, so precedence is decided here rather than by the driver.
	// A document with no declared variables at all has opted out of templating
	// entirely, so the generated date is withheld too — an explicit --var
	// override, handled above, still passes through unconditionally.
	if _, ok := values[Today]; !ok && len(decls) > 0 {
		values[Today] = now.Format(dateFormat)
	}
	if _, ok := values[TodayISO]; !ok && len(decls) > 0 {
		values[TodayISO] = now.Format(isoDateFormat)
	}
	return values, nil
}
