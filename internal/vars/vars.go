// Package vars implements fillable {{name}} template variables for mdtypst
// documents: parsing their declarations out of YAML frontmatter, collecting
// values from the user, and reporting mismatches between the two.
package vars

import (
	"fmt"
	"os"
	"regexp"
	"sort"

	"github.com/phren0logy/mdtypst/internal/frontmatter"
	"gopkg.in/yaml.v3"
)

// Today is the reserved variable name filled in with the current date.
const Today = "today"

// Var is one declared template variable.
type Var struct {
	Name    string
	Prompt  string // form label; defaults to Name
	Default string // pre-filled form value; may be empty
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
	Name    scalar `yaml:"name"`
	Prompt  scalar `yaml:"prompt"`
	Default scalar `yaml:"default"`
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
		out = append(out, v)
	}
	return out, nil
}

// placeholderRE matches a {{name}} placeholder. It must stay in sync with the
// regex the driver uses for substitution.
var placeholderRE = regexp.MustCompile(`\{\{([A-Za-z0-9_-]+)\}\}`)

// Unresolved reports placeholders used in the document but not declared, and
// names declared but never used. Both lists are sorted and de-duplicated. The
// reserved Today variable is never reported as undeclared.
func Unresolved(mdPath string, decls []Var) (undeclared, unused []string, err error) {
	// Read the whole raw file, not just the body: placeholders inside
	// frontmatter scalar values (e.g. title: "Letter — {{case}}") are also
	// substituted by the driver, so they must be scanned for here too.
	b, err := os.ReadFile(mdPath)
	if err != nil {
		return nil, nil, err
	}
	declared := make(map[string]bool, len(decls))
	for _, v := range decls {
		declared[v.Name] = true
	}
	used := map[string]bool{}
	for _, m := range placeholderRE.FindAllStringSubmatch(string(b), -1) {
		used[m[1]] = true
	}
	for n := range used {
		if !declared[n] && n != Today {
			undeclared = append(undeclared, n)
		}
	}
	for n := range declared {
		if !used[n] {
			unused = append(unused, n)
		}
	}
	sort.Strings(undeclared)
	sort.Strings(unused)
	return undeclared, unused, nil
}
