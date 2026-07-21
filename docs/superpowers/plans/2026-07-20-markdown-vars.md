# Markdown Template Variables Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a Markdown document declare `vars:` in its frontmatter, use `{{name}}` placeholders in its text, and have `mdtypst` collect the values interactively and compile a filled PDF.

**Architecture:** Values are collected in Go and passed to typst as `--input var:<name>=<value>`. The generated driver — identical for every document — reads them from `sys.inputs`, splits the Markdown source at the frontmatter fence, and runs one regex substitution pass over each half with a different escaping policy (YAML above, Markdown below). Nothing case-specific is written to disk; the only output is the PDF.

**Tech Stack:** Go 1.25.8, Cobra, Huh v2 (forms), `gopkg.in/yaml.v3`, Typst 0.15.x, `@preview/cmarker:0.1.8`.

**Spec:** `docs/superpowers/specs/2026-07-20-markdown-vars-design.md`

## Global Constraints

- Placeholder syntax is `{{name}}`; names must match `^[A-Za-z0-9_-]+$`.
- Typst input keys are prefixed `var:` — e.g. `--input var:case=Smith`. Verified working in typst 0.15.1, `tinymist compile`, and `tinymist preview`.
- Substitution must be **one regex pass**, never a fold of `.replace()` calls. A fold re-expands inserted values into other variables, order-dependently. This is a correctness requirement.
- A `#let` method chain broken across lines in Typst markup **must be wrapped in parentheses** — otherwise the expression ends at the newline and the chained calls render as literal text in the PDF with no error.
- Body values are escaped for Markdown metacharacters: `` \ * _ ` [ ] < > # ``. Frontmatter values are escaped for a YAML double-quoted scalar: `\` then `"`.
- Blank value: `""` in frontmatter, an inline `<!--raw-typst #box(...) -->` rule in the body.
- Frontmatter placeholders must be written quoted (`title: "{{case}}"`). Documented authoring rule.
- `today` is a reserved variable name, injected by Go, and is always a legal `--var` name.
- Existing behavior for documents with no `vars:` block must not change (no `var:` inputs emitted).
- Tests use the standard library `testing` package only — no testify. Match existing table-free, direct-assertion style.

---

### Task 1: Frontmatter block extraction and `vars` declaration parsing

**Files:**
- Modify: `internal/frontmatter/frontmatter.go`
- Test: `internal/frontmatter/frontmatter_test.go`
- Create: `internal/vars/vars.go`
- Test: `internal/vars/vars_test.go`
- Modify: `go.mod`

**Interfaces:**
- Consumes: nothing from earlier tasks.
- Produces:
  - `frontmatter.Block(mdPath string) (string, error)` — raw YAML between the fences, `""` if absent.
  - `vars.Var` struct with fields `Name, Prompt, Default string`.
  - `vars.Declared(mdPath string) ([]Var, error)`.

- [ ] **Step 1: Add yaml.v3 as a direct dependency**

It is already in `go.sum` as an indirect dependency.

```bash
go get gopkg.in/yaml.v3@v3.0.1
```

- [ ] **Step 2: Write the failing test for `frontmatter.Block`**

Append to `internal/frontmatter/frontmatter_test.go`:

```go
func TestBlockExtractsYAML(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	body := "---\ntitle: \"Hi\"\nvars:\n  - name: case\n---\n\n# Heading\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	want := "title: \"Hi\"\nvars:\n  - name: case\n"
	if got != want {
		t.Errorf("Block() = %q\nwant %q", got, want)
	}
}

func TestBlockNoFrontmatter(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# Just a heading\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Block() = %q, want \"\"", got)
	}
}

func TestBlockUnterminatedFenceIsNotFrontmatter(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"Hi\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Block() = %q, want \"\" for an unterminated fence", got)
	}
}

func TestBlockHandlesLongLine(t *testing.T) {
	// bufio.Scanner's default 64 KB token limit would silently fail here.
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	long := strings.Repeat("x", 100_000)
	if err := os.WriteFile(md, []byte("---\ntitle: \""+long+"\"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, long) {
		t.Errorf("Block() truncated a %d-byte line", len(long))
	}
}
```

Ensure the test file imports `os`, `path/filepath`, and `strings`.

- [ ] **Step 3: Run the tests to verify they fail**

Run: `go test ./internal/frontmatter/ -run TestBlock -v`
Expected: FAIL — `undefined: Block`

- [ ] **Step 4: Implement `frontmatter.Block`**

Append to `internal/frontmatter/frontmatter.go`:

```go
// Block returns the raw YAML between the leading "---" fences, or "" when the
// file has no frontmatter.
//
// The contract — shared with cmarker and with the driver's fence split — is
// that the block opens with "---" as the first bytes of the file and closes
// with a "---" line. Anything else is "no frontmatter", so vars and the
// template always see the same document.
//
// This deliberately does not use bufio.Scanner: its 64 KB default token limit
// would turn a long single-line YAML value into a silent truncation.
func Block(mdPath string) (string, error) {
	f, err := os.Open(mdPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return blockFrom(f)
}

func blockFrom(r io.Reader) (string, error) {
	br := bufio.NewReader(r)
	first, err := readLine(br)
	if err != nil && err != io.EOF {
		return "", err
	}
	if strings.TrimSpace(first) != "---" {
		return "", nil
	}
	var b strings.Builder
	for {
		line, err := readLine(br)
		if err == io.EOF {
			return "", nil // unterminated fence: treat as no frontmatter
		}
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(line) == "---" {
			return b.String(), nil
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
}

// readLine reads one line without its trailing newline. A final line with no
// trailing newline is returned together with io.EOF.
func readLine(br *bufio.Reader) (string, error) {
	s, err := br.ReadString('\n')
	s = strings.TrimRight(s, "\r\n")
	if err == io.EOF && s != "" {
		return s, nil
	}
	return s, err
}
```

- [ ] **Step 5: Run the tests to verify they pass**

Run: `go test ./internal/frontmatter/ -v`
Expected: PASS, including the pre-existing `Template` tests.

- [ ] **Step 6: Write the failing test for `vars.Declared`**

Create `internal/vars/vars_test.go`:

```go
package vars

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMD(t *testing.T, body string) string {
	t.Helper()
	md := filepath.Join(t.TempDir(), "doc.md")
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md
}

func TestDeclaredParsesVars(t *testing.T) {
	md := writeMD(t, `---
title: "Letter"
vars:
  - name: case
    prompt: "Re: (case caption)"
  - name: rate
    default: "750"
---

Re: {{case}}
`)
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d vars, want 2: %+v", len(got), got)
	}
	if got[0].Name != "case" || got[0].Prompt != "Re: (case caption)" {
		t.Errorf("vars[0] = %+v", got[0])
	}
	// Prompt defaults to Name.
	if got[1].Name != "rate" || got[1].Prompt != "rate" || got[1].Default != "750" {
		t.Errorf("vars[1] = %+v", got[1])
	}
}

func TestDeclaredUnquotedNumericDefault(t *testing.T) {
	// YAML parses an unquoted 750 as an int; it must still land as a string.
	md := writeMD(t, "---\nvars:\n  - name: rate\n    default: 750\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Default != "750" {
		t.Errorf("got %+v, want Default \"750\"", got)
	}
}

func TestDeclaredNoBlock(t *testing.T) {
	md := writeMD(t, "# No frontmatter\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %+v, want nil", got)
	}
}

func TestDeclaredNoVarsKey(t *testing.T) {
	md := writeMD(t, "---\ntitle: \"Letter\"\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %+v, want nil", got)
	}
}

func TestDeclaredMissingName(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - prompt: \"No name\"\n---\n")
	_, err := Declared(md)
	if err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Errorf("err = %v, want a 'name is required' error", err)
	}
}

func TestDeclaredInvalidName(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: \"bad name!\"\n---\n")
	_, err := Declared(md)
	if err == nil || !strings.Contains(err.Error(), "invalid name") {
		t.Errorf("err = %v, want an 'invalid name' error", err)
	}
}

func TestDeclaredMalformedYAML(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: [unclosed\n---\n")
	if _, err := Declared(md); err == nil {
		t.Error("want an error for malformed YAML, got nil")
	}
}
```

- [ ] **Step 7: Run the tests to verify they fail**

Run: `go test ./internal/vars/ -v`
Expected: FAIL — the package does not exist / `undefined: Declared`

- [ ] **Step 8: Implement `vars.Declared`**

Create `internal/vars/vars.go`:

```go
// Package vars implements fillable {{name}} template variables for mdtypst
// documents: parsing their declarations out of YAML frontmatter, collecting
// values from the user, and reporting mismatches between the two.
package vars

import (
	"fmt"
	"regexp"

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
```

- [ ] **Step 9: Run the tests to verify they pass**

Run: `go test ./internal/vars/ ./internal/frontmatter/ -v`
Expected: PASS

- [ ] **Step 10: Commit**

```bash
git add go.mod go.sum internal/frontmatter/ internal/vars/
git commit -m "feat(vars): parse vars: declarations from frontmatter"
```

---

### Task 2: Report undeclared and unused placeholders

**Files:**
- Modify: `internal/vars/vars.go`
- Test: `internal/vars/vars_test.go`

**Interfaces:**
- Consumes: `vars.Var` (Task 1).
- Produces: `vars.Unresolved(mdPath string, decls []Var) (undeclared, unused []string, err error)` — both lists sorted and de-duplicated.

- [ ] **Step 1: Write the failing test**

Append to `internal/vars/vars_test.go`:

```go
func TestUnresolvedFindsBothDirections(t *testing.T) {
	md := writeMD(t, `---
vars:
  - name: case
  - name: neverused
---

Re: {{case}} on {{typo}} and {{typo}} again, plus {{today}}.
`)
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	// {{typo}} is used but not declared; de-duplicated despite two uses.
	// {{today}} is reserved and must never be reported.
	if len(undeclared) != 1 || undeclared[0] != "typo" {
		t.Errorf("undeclared = %v, want [typo]", undeclared)
	}
	if len(unused) != 1 || unused[0] != "neverused" {
		t.Errorf("unused = %v, want [neverused]", unused)
	}
}

func TestUnresolvedCleanDocument(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: case\n---\n\nRe: {{case}}\n")
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 || len(unused) != 0 {
		t.Errorf("undeclared = %v, unused = %v; want both empty", undeclared, unused)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/vars/ -run TestUnresolved -v`
Expected: FAIL — `undefined: Unresolved`

- [ ] **Step 3: Implement `Unresolved`**

Append to `internal/vars/vars.go` (add `os` and `sort` to the imports):

```go
// placeholderRE matches a {{name}} placeholder. It must stay in sync with the
// regex the driver uses for substitution.
var placeholderRE = regexp.MustCompile(`\{\{([A-Za-z0-9_-]+)\}\}`)

// Unresolved reports placeholders used in the document but not declared, and
// names declared but never used. Both lists are sorted and de-duplicated. The
// reserved Today variable is never reported as undeclared.
func Unresolved(mdPath string, decls []Var) (undeclared, unused []string, err error) {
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
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/vars/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/vars/
git commit -m "feat(vars): report undeclared and unused placeholders"
```

---

### Task 3: Validate overrides and collect values

**Files:**
- Create: `internal/vars/collect.go`
- Test: `internal/vars/collect_test.go`

**Interfaces:**
- Consumes: `vars.Var`, `vars.Today` (Task 1).
- Produces:
  - `vars.ValidateOverrides(decls []Var, overrides map[string]string) error`
  - `vars.Collect(decls []Var, overrides map[string]string, interactive bool, now time.Time) (map[string]string, error)`

**Design note for the implementer:** the Huh form starts each field *empty* with the declared default shown as a placeholder, and falls back to the default when the user leaves it blank. This mirrors `cmd/init.go`, where pre-filling `Value` causes typed input to append to the default rather than replace it. Consequence, and it is intentional: a variable that has a default cannot be deliberately blanked from the form. Variables with no default blank out to an underline rule, which is the case that matters.

- [ ] **Step 1: Write the failing test**

Create `internal/vars/collect_test.go`:

```go
package vars

import (
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)

func TestCollectNonInteractiveUsesDefaultsAndOverrides(t *testing.T) {
	decls := []Var{
		{Name: "case", Prompt: "Case"},
		{Name: "rate", Prompt: "Rate", Default: "750"},
	}
	got, err := Collect(decls, map[string]string{"case": "Smith v. Jones"}, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got["case"] != "Smith v. Jones" {
		t.Errorf("case = %q, want the override", got["case"])
	}
	if got["rate"] != "750" {
		t.Errorf("rate = %q, want the declared default", got["rate"])
	}
}

func TestCollectBlankWhenNoDefault(t *testing.T) {
	got, err := Collect([]Var{{Name: "case"}}, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got["case"]
	if !ok || v != "" {
		t.Errorf("case = %q (present=%v), want an empty string", v, ok)
	}
}

func TestCollectInjectsToday(t *testing.T) {
	got, err := Collect(nil, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "July 20, 2026" {
		t.Errorf("today = %q, want \"July 20, 2026\"", got[Today])
	}
}

func TestCollectDeclaredTodayWins(t *testing.T) {
	got, err := Collect([]Var{{Name: Today, Default: "on or about Tuesday"}}, nil, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "on or about Tuesday" {
		t.Errorf("today = %q, want the declared default", got[Today])
	}
}

func TestCollectOverriddenTodayWins(t *testing.T) {
	got, err := Collect(nil, map[string]string{Today: "1 January 1970"}, false, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if got[Today] != "1 January 1970" {
		t.Errorf("today = %q, want the override", got[Today])
	}
}

func TestValidateOverridesAcceptsDeclaredAndToday(t *testing.T) {
	decls := []Var{{Name: "case"}}
	err := ValidateOverrides(decls, map[string]string{"case": "x", Today: "y"})
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestValidateOverridesRejectsUnknown(t *testing.T) {
	decls := []Var{{Name: "case"}}
	err := ValidateOverrides(decls, map[string]string{"csae": "x"})
	if err == nil {
		t.Fatal("want an error for an unknown variable, got nil")
	}
	// The message must name both the bad key and the valid options.
	if !strings.Contains(err.Error(), "csae") || !strings.Contains(err.Error(), "case") {
		t.Errorf("err = %v; want it to name both the typo and the valid names", err)
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/vars/ -run 'TestCollect|TestValidate' -v`
Expected: FAIL — `undefined: Collect`, `undefined: ValidateOverrides`

- [ ] **Step 3: Implement collection**

Create `internal/vars/collect.go`:

```go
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
			return nil, err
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
	if _, ok := values[Today]; !ok {
		values[Today] = now.Format(dateFormat)
	}
	return values, nil
}
```

- [ ] **Step 4: Run the test to verify it passes**

Run: `go test ./internal/vars/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/vars/
git commit -m "feat(vars): validate overrides and collect values via Huh"
```

---

### Task 4: Driver substitution

**Files:**
- Modify: `internal/driver/driver.go`
- Test: `internal/driver/driver_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces: no Go signature change. `driver.Render(importPath, mdfile string) string` and `driver.Write(mdPath, importPath string) (string, error)` keep their signatures — the substitution is unconditional Typst code, so every driver is identical regardless of document.

**Warning to the implementer:** the Typst below is verified working against typst 0.15.1 / cmarker 0.1.8. Two things look like style and are not:
1. The outer parentheses around the `sys.inputs.pairs()` chain are **required**. Without them the `#let` ends at the newline and the chained calls render as literal text in the PDF, with no error.
2. `fill` uses one `.replace(regex(...), fn)` pass. Do not rewrite it as a fold over `.replace()` calls — that re-expands substituted values into other variables.

- [ ] **Step 1: Write the failing test**

Append to `internal/driver/driver_test.go`:

```go
func TestRenderIncludesSubstitutionMachinery(t *testing.T) {
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	for _, want := range []string{
		`.filter(kv => kv.at(0).starts-with("var:"))`,
		`#let md-escape(s)`,
		`#let yaml-escape(s)`,
		`#let blank-rule`,
		`#let fill(text, blank, esc)`,
		`#let split-fill(src)`,
		`split-fill(read(sys.inputs.at("mdfile", default: "doc.md")))`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderChainIsParenthesized(t *testing.T) {
	// A #let method chain broken across lines must be wrapped in parens, or the
	// expression ends at the newline and the chain renders as literal text.
	got := Render("@local/mdtypst:0.1.0", "doc.md")
	if !strings.Contains(got, "#let mdvars = (\n") {
		t.Errorf("mdvars chain must be parenthesized, got:\n%s", got)
	}
}

func TestRenderIsIdenticalAcrossDocuments(t *testing.T) {
	// The driver carries no case data: only the mdfile default differs.
	a := Render("@local/mdtypst:0.1.0", "doc.md")
	b := Render("@local/mdtypst:0.1.0", "doc.md")
	if a != b {
		t.Error("Render is not deterministic")
	}
	c := Render("@local/mdtypst:0.1.0", "other.md")
	if strings.Replace(c, `"other.md"`, `"doc.md"`, 1) != a {
		t.Error("drivers differ by more than the mdfile default")
	}
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/driver/ -v`
Expected: FAIL — driver missing `#let fill(text, blank, esc)` etc.

- [ ] **Step 3: Add the substitution block to the driver template**

In `internal/driver/driver.go`, replace this part of the `tmpl` string:

```
#let (meta, body) = cmarker.render-with-metadata(
  read(sys.inputs.at("mdfile", default: "{{.MdFile}}")),
```

with:

```
// Template variables: values arrive as --input var:<name>=<value>. Substitution
// is ONE regex pass — a fold of .replace() calls would re-expand a substituted
// value into other variables, order-dependently.
//
// The parentheses around this chain are required: without them the #let ends at
// the newline and the chained calls render as literal text.
#let mdvars = (
  sys.inputs.pairs()
    .filter(kv => kv.at(0).starts-with("var:"))
    .map(kv => (kv.at(0).slice(4), kv.at(1)))
    .to-dict()
)

// The substitution target is two languages: YAML above the frontmatter fence,
// Markdown below it. Each half gets its own escaping and its own blank value.
#let md-escape(s) = s.replace(regex("([\\\\*_\u{60}\\[\\]<>#])"), m => "\\" + m.text)
#let yaml-escape(s) = s.replace("\\", "\\\\").replace("\"", "\\\"")
#let blank-rule = "<!--raw-typst #box(width: 1.5in, height: 0.75em, stroke: (bottom: 0.6pt)) -->"

#let fill(text, blank, esc) = text.replace(
  regex("\{\{([A-Za-z0-9_-]+)\}\}"),
  m => {
    let n = m.captures.at(0)
    if n not in mdvars { m.text }
    else if mdvars.at(n) == "" { blank }
    else { esc(mdvars.at(n)) }
  },
)

#let split-fill(src) = {
  let m = src.match(regex("(?s)^---\r?\n.*?\r?\n---[ \t]*\r?\n"))
  if m == none { fill(src, blank-rule, md-escape) }
  else { fill(m.text, "", yaml-escape) + fill(src.slice(m.end), blank-rule, md-escape) }
}

#let (meta, body) = cmarker.render-with-metadata(
  split-fill(read(sys.inputs.at("mdfile", default: "{{.MdFile}}"))),
```

**Why `\u{60}` and not a literal backtick:** `tmpl` is a Go raw-quoted (backtick) string, so a literal backtick cannot appear inside it — it would terminate the Go literal. `\u{60}` is a *Typst* string escape, so Typst produces a real backtick character inside the regex character class before the regex engine ever sees it. Both this and the regex-level `\\u{60}` form were verified to escape all of `` \ * _ ` [ ] < > # `` correctly; use the form above, which does not depend on the regex engine supporting unicode escapes. It is also a plain single backslash, safe inside the Go raw string.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test ./internal/driver/ -v`
Expected: PASS, including the pre-existing `TestRenderContainsImportsAndInputRead`.

- [ ] **Step 5: Verify the generated Typst actually compiles**

```bash
cd $(mktemp -d)
printf '%s\n' '---' 'title: "T"' '---' '' 'plain body, no vars' > d.md
go run github.com/phren0logy/mdtypst compile d.md d.pdf
```

Expected: a PDF is produced with no Typst error. This catches escaping mistakes in the Go template string that the Go tests cannot see.

- [ ] **Step 6: Commit**

```bash
git add internal/driver/
git commit -m "feat(driver): substitute {{vars}} from sys.inputs in one regex pass"
```

---

### Task 5: Pass values to typst as `--input var:*`

**Files:**
- Modify: `internal/typstcli/typstcli.go`
- Test: `internal/typstcli/typstcli_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces (all four signatures gain a trailing `values map[string]string`):
  - `CompileArgs(root, driver, out, mdfile string, values map[string]string) []string`
  - `WatchArgs(root, driver, out, mdfile string, values map[string]string, passthrough []string) []string`
  - `PreviewArgs(root, driver, mdfile string, values map[string]string, passthrough []string) []string`
  - `Compile(root, driver, out, mdfile string, values map[string]string) error`
  - `Watch(root, driver, out, mdfile string, values map[string]string, passthrough []string) error`
  - `Preview(root, driver, mdfile string, values map[string]string, passthrough []string) error`

- [ ] **Step 1: Write the failing test**

Replace `TestCompileArgs` and `TestPreviewArgs` in `internal/typstcli/typstcli_test.go` and add the new cases:

```go
func TestCompileArgs(t *testing.T) {
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil)
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md", "--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestCompileArgsWithValues(t *testing.T) {
	// Keys must be sorted so the args are deterministic and testable.
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md",
		map[string]string{"rate": "750", "case": "Smith v. Jones"})
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md",
		"--input", "var:case=Smith v. Jones",
		"--input", "var:rate=750",
		"--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestPreviewArgs(t *testing.T) {
	got := PreviewArgs("/docs", "/docs/.r.mdtypst.typ", "r.md", nil, []string{"--open"})
	want := []string{
		"preview", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("PreviewArgs = %v\nwant %v", got, want)
	}
}

func TestWatchArgsWithValues(t *testing.T) {
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "", "r.md",
		map[string]string{"case": "X"}, []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"--input", "var:case=X",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}

func TestEmptyValuesEmitNoInputs(t *testing.T) {
	got := CompileArgs("/docs", "/d.typ", "", "r.md", map[string]string{})
	for _, a := range got {
		if strings.HasPrefix(a, "var:") {
			t.Errorf("empty values must emit no var: inputs, got %v", got)
		}
	}
}
```

Add `strings` to the test file's imports.

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./internal/typstcli/ -v`
Expected: FAIL — too many arguments in call to `CompileArgs`

- [ ] **Step 3: Implement the argument builders**

In `internal/typstcli/typstcli.go`, add `sort` to the imports and insert:

```go
// inputArgs renders the collected template variables as typst --input flags.
// Keys are sorted for deterministic, testable output; ordering does not affect
// correctness because the driver substitutes in a single regex pass.
func inputArgs(values map[string]string) []string {
	if len(values) == 0 {
		return nil
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	a := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		a = append(a, "--input", "var:"+k+"="+values[k])
	}
	return a
}
```

Then update the four builders and three runners:

```go
func CompileArgs(root, driver, out, mdfile string, values map[string]string) []string {
	a := []string{"compile", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, inputArgs(values)...)
	a = append(a, "--diagnostic-format", "short", driver)
	if out != "" {
		a = append(a, out)
	}
	return a
}

func WatchArgs(root, driver, out, mdfile string, values map[string]string, passthrough []string) []string {
	a := []string{"watch", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, inputArgs(values)...)
	a = append(a, driver)
	if out != "" {
		a = append(a, out)
	}
	return append(a, passthrough...)
}

func PreviewArgs(root, driver, mdfile string, values map[string]string, passthrough []string) []string {
	a := []string{"preview", "--root", root, "--input", "mdfile=" + mdfile}
	a = append(a, inputArgs(values)...)
	a = append(a, driver)
	return append(a, passthrough...)
}

func Compile(root, driver, out, mdfile string, values map[string]string) error {
	cmd := exec.Command("typst", CompileArgs(root, driver, out, mdfile, values)...)
	// compile uses --diagnostic-format short (one line per diagnostic), so we
	// can drop the noisy per-fallback "unknown font family" warnings line-by-line.
	fw := newFilterWriter(os.Stderr, dropFontWarning)
	cmd.Stdout, cmd.Stderr = os.Stdout, fw
	err := cmd.Run()
	fw.flush()
	return err
}

func Preview(root, driver, mdfile string, values map[string]string, passthrough []string) error {
	cmd := exec.Command("tinymist", PreviewArgs(root, driver, mdfile, values, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Watch(root, driver, out, mdfile string, values map[string]string, passthrough []string) error {
	cmd := exec.Command("typst", WatchArgs(root, driver, out, mdfile, values, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
```

- [ ] **Step 4: Update the three call sites so the tree builds**

These are updated properly in Task 6; for now pass `nil` so the build is green:
- `cmd/compile.go:59` → `typstcli.Compile(ref.Root, drv, out, filepath.Base(md), nil)`
- `cmd/watch.go:66` → `typstcli.Watch(ref.Root, drv, out, filepath.Base(md), nil, passthrough)`
- `cmd/preview.go:57` → `typstcli.Preview(ref.Root, drv, filepath.Base(md), nil, passthrough)`

- [ ] **Step 5: Run the full suite**

Run: `go build ./... && go test ./...`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add internal/typstcli/ cmd/
git commit -m "feat(typstcli): pass template variables as --input var:*"
```

---

### Task 6: Wire the CLI

**Files:**
- Create: `cmd/vars.go`
- Create: `cmd/vars_test.go`
- Modify: `cmd/compile.go`, `cmd/watch.go`, `cmd/preview.go`

**Interfaces:**
- Consumes: `vars.Declared`, `vars.Unresolved`, `vars.ValidateOverrides`, `vars.Collect` (Tasks 1–3); the typstcli signatures from Task 5.
- Produces: `parseVarFlags(pairs []string) (map[string]string, error)` and `collectVars(cmd *cobra.Command, md string, varFlags []string, noInput bool) (map[string]string, error)`, shared by all three subcommands.

- [ ] **Step 1: Write the failing test**

Create `cmd/vars_test.go`:

```go
package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseVarFlags(t *testing.T) {
	got, err := parseVarFlags([]string{"case=Smith v. Jones", "rate=750"})
	if err != nil {
		t.Fatal(err)
	}
	if got["case"] != "Smith v. Jones" || got["rate"] != "750" {
		t.Errorf("got %v", got)
	}
}

func TestParseVarFlagsSplitsOnFirstEquals(t *testing.T) {
	got, err := parseVarFlags([]string{"eq=a=b"})
	if err != nil {
		t.Fatal(err)
	}
	if got["eq"] != "a=b" {
		t.Errorf("eq = %q, want \"a=b\"", got["eq"])
	}
}

func TestParseVarFlagsEmptyValueAllowed(t *testing.T) {
	got, err := parseVarFlags([]string{"case="})
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got["case"]
	if !ok || v != "" {
		t.Errorf("case = %q (present=%v), want an explicit empty value", v, ok)
	}
}

func TestParseVarFlagsRejectsMissingEquals(t *testing.T) {
	if _, err := parseVarFlags([]string{"case"}); err == nil {
		t.Error("want an error for a flag with no '=', got nil")
	}
}

func TestCompileRejectsUnknownVar(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	var errBuf bytes.Buffer
	c.SetErr(&errBuf)
	c.SetArgs([]string{"compile", md, dir + "/out.pdf", "--var", "csae=X", "--no-input"})
	err := c.Execute()
	if err == nil || !strings.Contains(err.Error(), "csae") {
		t.Errorf("err = %v, want an unknown-variable error naming 'csae'", err)
	}
}

func TestCompileDriverOnlyDoesNotPrompt(t *testing.T) {
	// With no out.pdf, compile never invokes typst, so collecting values would
	// throw the answers away. It must not even validate --var.
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	c.SetArgs([]string{"compile", md})
	if err := c.Execute(); err != nil {
		t.Fatalf("driver-only compile failed: %v", err)
	}
}

func TestCompileWarnsOnUndeclaredPlaceholder(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	var errBuf bytes.Buffer
	c.SetErr(&errBuf)
	c.SetArgs([]string{"compile", md, dir + "/out.pdf", "--no-input"})
	_ = c.Execute() // typst may be absent; we only care about the warning
	if !strings.Contains(errBuf.String(), "typo") {
		t.Errorf("stderr = %q, want a warning naming the undeclared {{typo}}", errBuf.String())
	}
}
```

Add this helper to `cmd/vars_test.go`:

```go
func writeVarsDoc(t *testing.T, dir string) string {
	t.Helper()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: case\n---\n\nRe: {{case}} and {{typo}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md
}
```

Add `os` to the test imports.

- [ ] **Step 2: Run the test to verify it fails**

Run: `go test ./cmd/ -run 'TestParseVar|TestCompileRejects|TestCompileDriverOnly|TestCompileWarns' -v`
Expected: FAIL — `undefined: parseVarFlags`

- [ ] **Step 3: Implement the shared helpers**

Create `cmd/vars.go`:

```go
package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	cterm "github.com/charmbracelet/x/term"
	"github.com/phren0logy/mdtypst/internal/vars"
	"github.com/spf13/cobra"
)

// parseVarFlags turns repeated --var name=value flags into a map. The split is
// on the FIRST "=", so a value may itself contain "=".
func parseVarFlags(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(pairs))
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("--var expects name=value (got %q)", p)
		}
		out[k] = v
	}
	return out, nil
}

// collectVars resolves the document's template variables: declarations from
// frontmatter, overrides from --var, the rest from an interactive form when
// stdin and stdout are both a terminal.
func collectVars(cmd *cobra.Command, md string, varFlags []string, noInput bool) (map[string]string, error) {
	decls, err := vars.Declared(md)
	if err != nil {
		return nil, err
	}
	overrides, err := parseVarFlags(varFlags)
	if err != nil {
		return nil, err
	}
	if err := vars.ValidateOverrides(decls, overrides); err != nil {
		return nil, err
	}
	if undeclared, unused, err := vars.Unresolved(md, decls); err == nil {
		if len(undeclared) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"warning: used but not declared in vars: %s\n", strings.Join(undeclared, ", "))
		}
		if len(unused) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"warning: declared but never used: %s\n", strings.Join(unused, ", "))
		}
	}
	interactive := !noInput &&
		cterm.IsTerminal(uintptr(os.Stdout.Fd())) &&
		cterm.IsTerminal(uintptr(os.Stdin.Fd()))
	return vars.Collect(decls, overrides, interactive, time.Now())
}
```

- [ ] **Step 4: Wire `compile`**

In `cmd/compile.go`, add `varFlags []string` and `noInput bool` beside the existing `tmpl` declaration, register the flags next to `--template`:

```go
	c.Flags().StringArrayVar(&varFlags, "var", nil, "set a template variable (repeatable): --var name=value (appears in shell history)")
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; use declared defaults")
```

and replace the tail of `RunE` (from the `driver.Write` call onward) with:

```go
			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				return err
			}
			if out == "" {
				// Driver-only mode never invokes typst, so collecting values
				// would only throw them away.
				fmt.Fprintln(cmd.OutOrStdout(), "Generated driver:", drv)
				return nil
			}
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			if err := typstcli.Compile(ref.Root, drv, out, filepath.Base(md), values); err != nil {
				// typst already printed its diagnostics; keep our message terse.
				return fmt.Errorf("typst could not compile %s", filepath.Base(md))
			}
			return nil
```

- [ ] **Step 5: Wire `watch`**

In `cmd/watch.go`, declare `varFlags []string` and `noInput bool` beside `tmpl`, register the same two flags, and replace the final `return typstcli.Watch(...)` with:

```go
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			return typstcli.Watch(ref.Root, drv, out, filepath.Base(md), values, passthrough)
```

- [ ] **Step 6: Wire `preview`**

In `cmd/preview.go`, declare `varFlags []string` and `noInput bool` beside `tmpl`, register the same two flags, and replace the final `return typstcli.Preview(...)` with:

```go
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			return typstcli.Preview(ref.Root, drv, filepath.Base(md), values, passthrough)
```

- [ ] **Step 7: Run the full suite**

Run: `go build ./... && go test ./...`
Expected: PASS

- [ ] **Step 8: Commit**

```bash
git add cmd/
git commit -m "feat(cmd): collect template variables for compile, watch, preview"
```

---

### Task 7: End-to-end verification and documentation

**Files:**
- Create: `cmd/vars_integration_test.go`
- Modify: `CLAUDE.md`, `README.md`

**Interfaces:**
- Consumes: everything from Tasks 1–6.
- Produces: no new API.

**Note:** this is the task that proves the escaping design. Every case below corresponds to a bug found during spec review; do not weaken them.

**How these tests assert.** A PDF's bytes are not a usable oracle — Typst embeds a creation timestamp, so two compiles of the same input differ byte-for-byte, and comparing file *sizes* would pass even when substitution is wrong. Instead the tests pass `-t` a template that **asserts on the frontmatter values it receives**. Substitution runs in the driver before cmarker parses, so those values are the substituted ones; a failed `assert.eq` makes typst exit non-zero, which fails the compile and therefore the test. `TestVarsAssertTemplateCatchesWrongValue` is the negative control proving the harness is not vacuous.

The body half is not machine-checked — extracting text from a PDF would need a dependency this project does not have. It gets a compile-succeeds smoke test plus the manual visual check in Step 3. Tests are named for what they actually verify.

- [ ] **Step 1: Write the end-to-end test**

Create `cmd/vars_integration_test.go`:

```go
package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

// assertTemplate asserts on the frontmatter values it is handed. The driver
// substitutes before cmarker parses, so these are the substituted values; a
// failed assert exits typst non-zero and fails the compile.
const assertTemplate = `#let template(..rest, body) = {
  let m = rest.named()
  assert.eq(m.at("title"), "Letter — In re: Smith *v.* Jones \"Bud\"",
    message: "title wrong: " + repr(m.at("title")))
  assert.eq(m.at("blanked"), "",
    message: "a blank value must be an empty string in frontmatter: " + repr(m.at("blanked")))
  assert.eq(m.at("recursive"), "{{rate}}",
    message: "a substituted value must not be re-expanded: " + repr(m.at("recursive")))
  assert.eq(m.at("undeclared"), "{{nosuchvar}}",
    message: "an undeclared placeholder must be left literal: " + repr(m.at("undeclared")))
  body
}
`

// varsTestDir skips without typst, isolates the typst package dir (the driver
// imports helpers from @local/mdtypst), and returns a scratch directory. Same
// pattern as the existing integration tests in this package.
func varsTestDir(t *testing.T) string {
	t.Helper()
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	return t.TempDir()
}

// varsFixture writes the assert template and a document exercising every case
// that broke an earlier design: a colon in a value spliced into quoted YAML,
// Markdown metacharacters, an embedded quote, a value that looks like a
// placeholder, a blank, and an undeclared placeholder.
func varsFixture(t *testing.T, dir string) (md, tpl string) {
	t.Helper()
	tpl = filepath.Join(dir, "assert.typ")
	if err := os.WriteFile(tpl, []byte(assertTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	md = filepath.Join(dir, "letter.md")
	body := `---
title: "Letter — {{case}}"
blanked: "{{blankvar}}"
recursive: "{{recursive}}"
undeclared: "{{nosuchvar}}"
vars:
  - name: case
    prompt: "Case"
  - name: rate
    default: "750"
  - name: recursive
  - name: blankvar
---

Re: {{case}}

My rate is ${{rate}} per hour. Blank: {{blankvar}} end.
`
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md, tpl
}

func TestVarsFrontmatterSubstitution(t *testing.T) {
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	c := NewRoot()
	c.SetArgs([]string{
		"compile", md, filepath.Join(dir, "letter.pdf"), "-t", tpl, "--no-input",
		"--var", `case=In re: Smith *v.* Jones "Bud"`,
		"--var", "recursive={{rate}}",
	})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed — a template assertion did not hold: %v", err)
	}
}

func TestVarsAssertTemplateCatchesWrongValue(t *testing.T) {
	// Negative control: if this passes, the assertions above prove nothing.
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	c := NewRoot()
	c.SetArgs([]string{
		"compile", md, filepath.Join(dir, "letter.pdf"), "-t", tpl, "--no-input",
		"--var", "case=WRONG",
		"--var", "recursive={{rate}}",
	})
	if err := c.Execute(); err == nil {
		t.Fatal("compile succeeded with a deliberately wrong value; the assert template is vacuous")
	}
}

func TestVarsOrderIndependence(t *testing.T) {
	// Under the rejected fold design, recursive="{{rate}}" would re-expand into
	// rate's value depending on flag order. The template asserts it stays
	// literal, so both orders must compile.
	dir := varsTestDir(t)
	md, tpl := varsFixture(t, dir)
	run := func(name string, varArgs ...string) {
		t.Helper()
		c := NewRoot()
		args := []string{"compile", md, filepath.Join(dir, name), "-t", tpl, "--no-input"}
		c.SetArgs(append(args, varArgs...))
		if err := c.Execute(); err != nil {
			t.Fatalf("%s: compile failed — assertion did not hold: %v", name, err)
		}
	}
	run("a.pdf", "--var", `case=In re: Smith *v.* Jones "Bud"`, "--var", "recursive={{rate}}")
	run("b.pdf", "--var", "recursive={{rate}}", "--var", `case=In re: Smith *v.* Jones "Bud"`)
}

func TestPlainDocumentStillCompiles(t *testing.T) {
	// A document with no vars: block must be unaffected by the feature.
	dir := varsTestDir(t)
	md := filepath.Join(dir, "plain.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"Plain\"\n---\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "plain.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatalf("plain document must still compile: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("no PDF produced: %v", err)
	}
}

func TestUndeclaredPlaceholderInBodyStillCompiles(t *testing.T) {
	// Smoke test only: that the placeholder renders literally is verified by
	// the frontmatter assertions and by the manual check in Step 3.
	dir := varsTestDir(t)
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"T\"\n---\n\nKeep {{notavar}} intact.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "doc.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("no PDF produced: %v", err)
	}
}
```

- [ ] **Step 2: Run the end-to-end tests**

Run: `go test ./cmd/ -run TestVars -v`
Expected: PASS (or SKIP if typst is unavailable — run it somewhere typst exists).

- [ ] **Step 3: Visually verify one PDF**

The Go tests confirm compilation, not rendering. Confirm the escaping renders as intended:

```bash
cd $(mktemp -d)
printf '%s\n' '---' 'title: "Letter — {{case}}"' 'vars:' '  - name: case' '  - name: blankvar' '---' '' 'Re: {{case}}' '' 'Blank: {{blankvar}} end.' > l.md
go run github.com/phren0logy/mdtypst compile l.md l.pdf --no-input --var 'case=In re: Smith *v.* Jones'
open l.pdf
```

Expected in the PDF:
- `Re: In re: Smith *v.* Jones` — asterisks visible as literal text, **not** italics.
- `Blank: ____ end.` — an inline underline rule, not an empty gap and not the raw comment text.
- No YAML or Typst error.

- [ ] **Step 4: Document the feature in CLAUDE.md**

In the **Markdown Frontmatter Schema** table, add:

```markdown
| `vars` | list | Fillable template variables. Each entry: `name` (required, `[A-Za-z0-9_-]+`), `prompt` (form label, defaults to `name`), `default` (pre-filled value). Consumed by the CLI, never passed to the template. |
```

Add this section after **Template Resolution**:

````markdown
### Template Variables

A document may declare fillable variables and reference them as `{{name}}`:

```yaml
---
title: "Engagement Letter — {{case}}"
vars:
  - name: case
    prompt: "Re: (case caption)"
  - name: rate
    default: "750"
---

Re: {{case}}

My rate is ${{rate}} per hour.
```

`compile`, `watch`, and `preview` prompt for any unfilled value on a TTY.
`--var name=value` (repeatable) pre-fills or skips a prompt; `--no-input` uses
declared defaults. `compile` with no output path skips collection entirely,
since it never invokes typst.

`{{today}}` is reserved and always available (e.g. `July 20, 2026`) unless the
document declares or overrides it.

Values reach Typst as `--input var:<name>=<value>` and are substituted by the
generated driver, so **no case data is written to disk** — only the PDF. Note
that `--var` values do land in shell history; the interactive form is the
private path.

Substitution rules:

- **One regex pass.** A value containing `{{other}}` is inserted literally and
  never re-expanded, so flag order cannot change the output.
- **Body values are literal text.** Markdown metacharacters are escaped, so
  `Smith *v.* Jones` renders with visible asterisks.
- **Frontmatter placeholders must be quoted** — `title: "{{case}}"`, never bare
  `title: {{case}}`. Values are escaped for a YAML double-quoted scalar, which
  is what makes a caption like `In re: Estate` safe.
- **A blank value** renders an underline rule in the body (fill it in by hand)
  and an empty string in frontmatter.
- **An undeclared `{{foo}}`** is left in the document untouched, with a warning.

Known limitations:

- **Placeholders inside code spans and fenced code blocks are not supported.**
  Substitution happens before Markdown is parsed, so a value there is still
  Markdown-escaped and its backslashes become visible: `C:\Users\a*b` renders
  inside a fence as `C:\\Users\\a\*b`.
- **`|` and `&` are not escaped.** A value containing `|` inside a table row
  will split the cell; a value containing `&amp;` decodes to `&`.
- **A document that opens with a thematic break** (`---` followed by a blank
  line) is correctly treated as having no frontmatter. Real frontmatter always
  has a key on the line immediately after the opening fence.
````

- [ ] **Step 5: Document the feature in README.md**

Add this section to `README.md`, after the section describing frontmatter and before the configuration section:

````markdown
## Template variables

Declare fillable variables in frontmatter and reference them as `{{name}}`:

```yaml
---
title: "Engagement Letter — {{case}}"
vars:
  - name: case
    prompt: "Re: (case caption)"
  - name: rate
    default: "750"
---

Re: {{case}}

My rate is ${{rate}} per hour.
```

```bash
mdtypst compile letter.md letter.pdf
```

You are prompted for each value, then the filled PDF is written. Values are
never saved to disk — only the PDF is.

| Flag | Effect |
|------|--------|
| `--var name=value` | Pre-fill or skip one prompt (repeatable). Note: lands in shell history. |
| `--no-input` | Skip the form; use declared defaults and leave the rest blank. |

`{{today}}` is always available (`July 20, 2026`) without being declared.

A few rules worth knowing:

- **Blank values become a fill-in-by-hand underline** in the PDF, so you can
  generate a letter and pen in the last details.
- **Values are literal text.** `Smith *v.* Jones` renders with visible
  asterisks rather than italics.
- **Quote frontmatter placeholders** — `title: "{{case}}"`, not
  `title: {{case}}`. This is what keeps a caption like `In re: Estate` from
  breaking the YAML.
- **An undeclared `{{foo}}`** is left in the document as-is, with a warning.
````

- [ ] **Step 6: Run the whole suite one last time**

Run: `go build ./... && go test ./...`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add cmd/ CLAUDE.md README.md
git commit -m "test(vars): end-to-end escaping and order-independence; document vars"
```

---

## Follow-on (not part of this plan)

Add the `vars:` block to `letters/engagement-letter.md` — `case`, `rate`, `advance`, `engagement-fee` — replacing the literal values in the Fees and Advance sections with placeholders and the `Date:` line with `{{today}}`. That directory is gitignored, so it is a private edit tracked separately from the tool change.
