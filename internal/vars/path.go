package vars

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// nonSlugRE matches any character that is not ASCII alphanumeric, a space, a
// hyphen, or an underscore. Everything it matches is removed by Slug — in
// particular '/', '\', and '.', which is what makes a slugged value safe as
// a single path component: it cannot introduce a directory separator or a
// ".."/"." traversal segment.
var nonSlugRE = regexp.MustCompile(`[^A-Za-z0-9 _\-]`)

// whitespaceRunRE and hyphenRunRE fold runs of whitespace into a single
// hyphen and then collapse any resulting run of hyphens (e.g. from a
// hyphen already surrounded by spaces) into one.
var whitespaceRunRE = regexp.MustCompile(`\s+`)
var hyphenRunRE = regexp.MustCompile(`-+`)

// Slug converts an arbitrary template-variable value into a form safe for
// use as a filename component:
//
//  1. every character that is not ASCII alphanumeric, space, hyphen, or
//     underscore is removed (case is preserved — this is not a
//     lowercasing slugify);
//  2. runs of whitespace become a single hyphen;
//  3. runs of hyphens collapse to one, and leading/trailing hyphens are
//     trimmed.
//
// Non-ASCII letters (é, 日本, …) are removed rather than transliterated;
// that is a deliberate simplification, not an oversight.
//
// Worked example: `In re: Estate of O'Brien, No. 24CV-1138` becomes
// `In-re-Estate-of-OBrien-No-24CV-1138`.
func Slug(s string) string {
	s = nonSlugRE.ReplaceAllString(s, "")
	s = whitespaceRunRE.ReplaceAllString(s, "-")
	s = hyphenRunRE.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// ExpandPath substitutes {{name}} placeholders in an output-path template
// with the collected variable values, slugging each substituted value (see
// Slug) so it is safe as a path component. Literal parts of the path are
// never touched, so a slugged value cannot introduce a path separator or a
// traversal segment.
//
// This differs deliberately from in-document substitution in two ways:
//
//   - An undeclared {{name}} is always an error naming it and listing the
//     declared names, rather than being left literal — a literal {{foo}}
//     surviving into a filename is always a mistake, never intentional.
//   - A placeholder resolving to an empty value — whether empty before
//     slugging (an unset or blank variable) or only after slugging (a value
//     made entirely of punctuation, e.g. "...") — is an error rather than a
//     silently truncated filename.
//
// The reserved Today and TodayISO names are always accepted, matching
// ValidateOverrides; if the document declares no vars: block at all, Collect
// never injects a value for either, so using {{today}} or {{today-iso}} in
// the output path in that situation surfaces as the same "is empty" error as
// any other unset variable.
func ExpandPath(tmpl string, values map[string]string, decls []Var) (string, error) {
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
	sort.Strings(names)

	var firstErr error
	result := placeholderRE.ReplaceAllStringFunc(tmpl, func(m string) string {
		if firstErr != nil {
			return m
		}
		name := placeholderRE.FindStringSubmatch(m)[1]
		if !valid[name] {
			firstErr = fmt.Errorf("cannot build output path: undeclared variable %q (declared: %s)",
				name, strings.Join(names, ", "))
			return m
		}
		slug := Slug(values[name])
		if slug == "" {
			firstErr = fmt.Errorf("cannot build output path: variable %q is empty", name)
			return m
		}
		return slug
	})
	if firstErr != nil {
		return "", firstErr
	}
	return result, nil
}
