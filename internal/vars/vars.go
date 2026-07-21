// Package vars implements fillable {{name}} template variables for mdtypst
// documents: parsing their declarations out of YAML frontmatter, collecting
// values from the user, and reporting mismatches between the two.
package vars

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/phren0logy/mdtypst/internal/frontmatter"
	"gopkg.in/yaml.v3"
)

// Today is the reserved variable name filled in with the current date.
const Today = "today"

// TodayISO is the reserved variable name filled in with the current date in
// ISO 8601 (YYYY-MM-DD) form. It follows exactly the same injection rules as
// Today (see Collect), and exists specifically for output-path prefixes:
// unlike Today's "July 21, 2026" (which slugs to "July-21-2026" and does not
// sort chronologically), "2026-07-21" sorts correctly as a filename prefix.
const TodayISO = "today-iso"

// Var is one declared template variable.
type Var struct {
	Name     string
	Prompt   string // form label; defaults to Name
	Default  string // pre-filled form value; may be empty
	Required bool   // must resolve to a non-empty value before compiling
}

var nameRE = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// scalar decodes any YAML scalar (string, int, bool) as its raw text, so an
// unquoted `default: 750` does not fail against a string field.
type scalar string

func (s *scalar) UnmarshalYAML(n *yaml.Node) error {
	*s = scalar(n.Value)
	return nil
}

type rawVar struct {
	Name     scalar `yaml:"name"`
	Prompt   scalar `yaml:"prompt"`
	Default  scalar `yaml:"default"`
	Required scalar `yaml:"required"`
}

// parseRequired decodes a `required:` scalar leniently: YAML already lets an
// author write true, "true", or yes interchangeably (all three arrive here
// as raw text via the scalar type above, regardless of the YAML tag), so
// this accepts the common YAML 1.1 boolean spellings case-insensitively.
// An absent key decodes to "" (false, no error) since scalar.UnmarshalYAML
// is only invoked for a key actually present in the document. Anything else
// is rejected with an error naming the offending variable, rather than
// silently treating an unrecognized value as false.
func parseRequired(varName, raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return false, nil
	case "true", "yes", "on", "1":
		return true, nil
	case "false", "no", "off", "0":
		return false, nil
	default:
		return false, fmt.Errorf("variable %q has invalid required value %q (want true/false)", varName, raw)
	}
}

// Declared parses the frontmatter `vars:` block. A document with no
// frontmatter, or no vars: key, yields (nil, nil).
func Declared(mdPath string) ([]Var, error) {
	block, err := frontmatter.Block(mdPath)
	if err != nil || block == "" {
		return nil, err
	}
	var doc struct {
		Vars []rawVar `yaml:"vars"`
	}
	if err := yaml.Unmarshal([]byte(block), &doc); err != nil {
		return nil, fmt.Errorf("parsing frontmatter of %s: %w", mdPath, err)
	}
	if len(doc.Vars) == 0 {
		return nil, nil
	}
	out := make([]Var, 0, len(doc.Vars))
	for i, rv := range doc.Vars {
		v := Var{Name: string(rv.Name), Prompt: string(rv.Prompt), Default: string(rv.Default)}
		if v.Name == "" {
			return nil, fmt.Errorf("vars[%d]: name is required", i)
		}
		if !nameRE.MatchString(v.Name) {
			return nil, fmt.Errorf("vars[%d]: invalid name %q (allowed: letters, digits, underscore, hyphen)", i, v.Name)
		}
		if v.Prompt == "" {
			v.Prompt = v.Name
		}
		required, err := parseRequired(v.Name, string(rv.Required))
		if err != nil {
			return nil, fmt.Errorf("vars[%d]: %w", i, err)
		}
		v.Required = required
		out = append(out, v)
	}
	return out, nil
}

// placeholderRE matches a {{name}} placeholder. It must stay in sync with the
// regex the driver uses for substitution.
var placeholderRE = regexp.MustCompile(`\{\{([A-Za-z0-9_-]+)\}\}`)

// Unresolved reports placeholders used in the document but not declared, and
// names declared but never used. Both lists are sorted and de-duplicated. The
// reserved Today and TodayISO variables are never reported as undeclared.
//
// "Used" for the unused-half of this check is deliberately broader than a
// {{name}} placeholder: a document may consume a declared variable another
// way entirely, e.g. reading sys.inputs directly inside a raw-typst block:
//
//	<!--raw-typst
//	#fld("attorney", 2.75in)
//	-->
//
// so a variable also counts as used when its bare name appears anywhere in
// the document BODY (see bareNameRE for the word-boundary rule, and the
// bodyOnly comment for why the frontmatter block itself is excluded from
// this scan). This does not change the undeclared half, which still keys
// off actual {{name}} placeholders only.
func Unresolved(mdPath string, decls []Var) (undeclared, unused []string, err error) {
	// Read the whole raw file, not just the body: placeholders inside
	// frontmatter scalar values (e.g. title: "Letter — {{case}}") are also
	// substituted by the driver, so they must be scanned for here too.
	b, err := os.ReadFile(mdPath)
	if err != nil {
		return nil, nil, err
	}
	text := string(b)
	body, err := bodyOnly(mdPath, text)
	if err != nil {
		return nil, nil, err
	}
	declared := make(map[string]bool, len(decls))
	for _, v := range decls {
		declared[v.Name] = true
	}
	used := map[string]bool{}
	for _, m := range placeholderRE.FindAllStringSubmatch(text, -1) {
		used[m[1]] = true
	}
	for n := range used {
		if !declared[n] && n != Today && n != TodayISO {
			undeclared = append(undeclared, n)
		}
	}
	for n := range declared {
		if used[n] || bareNameRE(n).MatchString(body) {
			continue
		}
		unused = append(unused, n)
	}
	sort.Strings(undeclared)
	sort.Strings(unused)
	return undeclared, unused, nil
}

// bareNameRE matches name as a whole word: bounded by \b on both sides, so a
// declared variable named "rate" is not spuriously "used" merely because the
// word "corporate" appears somewhere in the document — the substring "rate"
// there has a word character ("o") immediately before it, so no boundary
// exists and the match fails. This is a simple heuristic, not a Typst
// parser: it can still be fooled (e.g. by a name that also happens to be an
// unrelated whole word elsewhere), but that trade-off favors fewer false
// "declared but never used" warnings over perfect precision.
func bareNameRE(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
}

// bodyOnly returns text with the frontmatter block (if any) removed, so the
// bare-name scan in Unresolved never matches a variable's own "- name: foo"
// (or "name: foo") declaration line inside vars:. Without this exclusion,
// every declared variable's name is trivially present in its own
// declaration, and the "declared but never used" check would never fire.
// Genuine frontmatter placeholder usage (e.g. title: "{{foo}}") is already
// handled separately above via placeholderRE against the full text, so
// restricting this particular scan to the body loses no real coverage.
func bodyOnly(mdPath, text string) (string, error) {
	block, err := frontmatter.Block(mdPath)
	if err != nil {
		return "", err
	}
	if block == "" {
		return text, nil
	}
	// frontmatter.Block normalizes line endings as it assembles the block
	// (its readLine strips a trailing "\r\n" or "\n" and the builder rejoins
	// with a bare "\n"), but text here is the raw file as read from disk,
	// which keeps whatever line ending the document actually uses. On a
	// CRLF-authored document the LF-normalized block is therefore never a
	// byte-for-byte substring of the CRLF text, strings.Index would return
	// -1, and the fail-open fallback below would return the FULL text
	// (frontmatter included) — silently defeating the unused-variable check,
	// since every declared variable's own "- name: foo" line would then
	// self-satisfy the bare-name scan. Normalize a local copy of text the
	// same way before searching, so the block is found regardless of the
	// document's line endings. This normalized copy is only used to locate
	// the split point; the returned body feeds bareNameRE.MatchString, whose
	// \b word-boundary behavior is identical whether lines end in \n or
	// \r\n (both are non-word characters either way).
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	if idx := strings.Index(normalized, block); idx >= 0 {
		return normalized[idx+len(block):], nil
	}
	// Should not happen (block came from the same file, now normalized the
	// same way), but fail open rather than silently under-scanning.
	return text, nil
}

// singleQuotedScalarRE matches a single-quoted YAML scalar — an opening `'`,
// a run of non-quote characters containing at least one {{placeholder}}, and
// a closing `'` — anywhere on a line. Scanning for the quote PAIR (rather
// than only checking what follows a line's first colon) is what catches a
// single-quoted sequence entry (`- 'Letter for {{case}}'`, no colon at all)
// and a single-quoted scalar nested inside a flow mapping on the same line as
// its outer key (`letterhead: { name: 'Law Offices of {{case}}' }`). It also
// naturally avoids false positives: a double-quoted scalar containing a
// single apostrophe (`title: "Smith's Estate {{case}}"`) has only one `'` on
// the line, so no pair — and hence no match — is found.
var singleQuotedScalarRE = regexp.MustCompile(`'[^'\n]*\{\{[A-Za-z0-9_-]+\}\}[^'\n]*'`)

// doubleQuotedSpanRE matches a double-quoted YAML scalar span on a single
// line — an opening `"` up to the next `"` on the same line. SingleQuoted
// strips these spans out of each line before applying singleQuotedScalarRE,
// because two apostrophes inside a double-quoted value (e.g.
// `title: "O'Brien {{case}} and D'Angelo"`) otherwise read as a
// single-quote PAIR containing a placeholder — a false positive, since the
// value is correctly double-quoted and needs no warning at all.
var doubleQuotedSpanRE = regexp.MustCompile(`"[^"\n]*"`)

// SingleQuoted reports placeholders that appear inside a single-quoted
// frontmatter scalar, e.g. `title: 'Letter — {{case}}'`. The driver's
// yaml-escape is correct only inside a DOUBLE-quoted YAML scalar — in a
// single-quoted scalar `\"` is literal text, not an escape — so a value
// containing a backslash or double quote is silently corrupted there. This
// is a heuristic line scan, not a YAML parser: for each line, double-quoted
// spans are stripped first (see doubleQuotedSpanRE), then what remains is
// scanned for a single-quote pair with a {{placeholder}} inside it (plain
// scalars, sequence entries, and same-line flow mappings alike). It does not
// attempt to handle multi-line, folded, or otherwise exotic YAML scalar
// shapes that span more than one line. The returned names are sorted and
// de-duplicated.
func SingleQuoted(mdPath string) ([]string, error) {
	block, err := frontmatter.Block(mdPath)
	if err != nil || block == "" {
		return nil, err
	}
	found := map[string]bool{}
	for _, line := range strings.Split(block, "\n") {
		stripped := doubleQuotedSpanRE.ReplaceAllString(line, "")
		for _, scalar := range singleQuotedScalarRE.FindAllString(stripped, -1) {
			for _, m := range placeholderRE.FindAllStringSubmatch(scalar, -1) {
				found[m[1]] = true
			}
		}
	}
	if len(found) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(found))
	for n := range found {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}
