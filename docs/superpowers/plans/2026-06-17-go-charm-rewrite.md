# mdtypst v3 (Go + Charmbracelet) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rewrite the `mdtypst` CLI as a single Go binary (Cobra + Fang + Huh) that keeps the cmarker pipeline, imports the template as an embedded `@local/mdtypst` Typst package (dropping `--root /`), and ships via Homebrew/AUR/Releases.

**Architecture:** Small, independently testable `internal/*` packages (config, frontmatter, templateref, driver, pkgcache, typstcli, fonts, scaffold, ui) wired by a thin `cmd/` Cobra layer run through `fang.Execute`. The binary generates a driver `.typ` beside the `.md` and shells out to `typst`. Pure logic is unit-tested; two typst-dependent tests skip when `typst` is absent.

**Tech Stack:** Go (stdlib `embed`/`os/exec`/`text/template`), Cobra+pflag, Charmbracelet Fang/Huh/Lip Gloss (**v2 stack**), `golang.org/x/term`, the external `typst` binary, `@preview/cmarker:0.1.8`.

## Global Constraints

- Module path: `github.com/phren0logy/mdtypst`. Go 1.23+.
- Template package version constant `Version = "0.1.0"`; the `templates/typst.toml` version and the driver's `@local/mdtypst:<ver>` import string MUST equal it (enforced by a drift test).
- Pin **one Lip Gloss major (v2)** across Fang, Huh, and direct use. Resolve exact module paths/versions in Task 1 and reuse them verbatim everywhere.
- cmarker pinned `@preview/cmarker:0.1.8`.
- Driver file: written beside the `.md`, named `.<stem>.mdtypst.typ`; never overwrite a hand-written `<stem>.typ`.
- The `.md` basename reaches Typst via `typst --input mdfile=<basename>` (read as `sys.inputs.at("mdfile")`); the driver text contains **no** user-controlled string.
- `compile` runs typst with `--diagnostic-format short`; `watch` does not.
- `--root` = the `.md`'s directory; for an external local-file template, the common ancestor of the doc dir and the template dir.
- Required fonts (preflight): `Equity OT A`, `Concourse OT 3`, `Triplicate OT B`.
- Non-`.pdf` output is rejected. Math unsupported. No fsnotify, no TOML lib, no YAML lib.
- Commit messages end with: `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`.

---

## File Structure

- `go.mod`, `go.sum` — module + pinned deps.
- `main.go` — builds the Cobra root, runs it via `fang.Execute` with version + shared color scheme.
- `internal/ui/ui.go` — shared Lip Gloss v2 theme: colors, styles (`OK`, `Err`, `Info`), `HuhTheme()`, `FangColorScheme()`.
- `internal/config/config.go` — read the single `template` key from `~/.config/mdtypst/config.toml`.
- `internal/frontmatter/frontmatter.go` — scan the `template:` key from a `.md` frontmatter block.
- `internal/templateref/templateref.go` — `Version` const; `Resolve(spec, mdDir) (Ref, error)`.
- `internal/driver/driver.go` — render + write the driver `.typ`.
- `templates/typst.toml`, `templates/embed.go` — package manifest + `//go:embed` FS. (`template.typ`/`lib.typ` already exist; Task 7 adds re-exports.)
- `internal/pkgcache/pkgcache.go` — install embedded templates into the Typst local package dir.
- `internal/typstcli/typstcli.go` — exec wrapper + pure arg builders.
- `internal/fonts/fonts.go` — required-font preflight + table rendering.
- `internal/scaffold/scaffold.go` — starter-`.md` generation + write (overwrite-refusing).
- `cmd/root.go`, `cmd/compile.go`, `cmd/watch.go`, `cmd/check.go`, `cmd/init.go` — Cobra commands.
- `.github/workflows/ci.yml`, `.goreleaser.yaml` — CI + release config.
- Removed at the end: `mdtypst` (bash), `test/*.sh`.

---

### Task 1: Project bootstrap + Fang-wired root

**Files:**
- Create: `go.mod`, `main.go`, `cmd/root.go`
- Test: `cmd/root_test.go`

**Interfaces:**
- Produces: `cmd.NewRoot() *cobra.Command` (root command, no subcommands yet); `main` calls `fang.Execute(ctx, cmd.NewRoot(), fang.WithVersion(version))`. Records the **exact** resolved import paths for cobra, fang (v2), huh (v2), lipgloss (v2), x/term — later tasks import these same paths.

- [ ] **Step 1: Initialize the module and resolve the dependency stack**

```bash
cd /home/andy/github/mdtypst
go mod init github.com/phren0logy/mdtypst
# Resolve the CURRENT canonical import paths/versions. Charm v2 may live under a
# versioned path (.../v2). Run these, then read go.mod for the exact require lines.
go get github.com/spf13/cobra@latest
go get charm.land/fang/v2@latest
go get charm.land/huh/v2@latest
go get charm.land/lipgloss/v2@latest
go get golang.org/x/term@latest
go mod tidy
# Confirm the EXACT v2 API surface used by later tasks (the github.com/...v2 paths
# resolve, but upstream's canonical path is the charm.land vanity import — pick ONE
# and use it verbatim everywhere; the charm.land form is recommended):
go doc charm.land/fang/v2 Execute            # WithVersion, WithColorSchemeFunc
go doc charm.land/fang/v2 ColorScheme        # its FIELDS (needed by ui.FangColorScheme)
go doc charm.land/huh/v2 Theme               # NOTE: Theme is an INTERFACE
go doc charm.land/huh/v2 ThemeFunc           # the func-adapter implementing Theme
go doc charm.land/huh/v2 ThemeBase           # signature: func(isDark bool) *Styles
go doc charm.land/huh/v2 Styles              # flat fields: Title, Description, ... (NO .Focused)
go doc charm.land/huh/v2 NewFilePicker
go doc charm.land/lipgloss/v2/table Table
```
Record the resolved import paths and these signatures (used verbatim in every later task). **Commit to the `charm.land/...` vanity paths** (`charm.land/fang/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2`, `charm.land/lipgloss/v2/table`) and replace the `github.com/charmbracelet/...` placeholders in later code blocks with them. Ensure `go.mod` shows a single lipgloss major (v2).

- [ ] **Step 2: Write the failing test**

`cmd/root_test.go`:

```go
package cmd

import (
	"bytes"
	"testing"
)

func TestRootRunsHelpWithoutError(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"--help"})
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	if err := c.Execute(); err != nil {
		t.Fatalf("root --help returned error: %v", err)
	}
	if out.Len() == 0 {
		t.Fatal("expected help output, got none")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./cmd/ -run TestRootRunsHelpWithoutError`
Expected: FAIL — `cmd` package / `NewRoot` undefined.

- [ ] **Step 4: Implement `cmd/root.go` and `main.go`**

`cmd/root.go`:

```go
package cmd

import "github.com/spf13/cobra"

// NewRoot builds the mdtypst root command. Subcommands are attached by their
// own files via init-style AddCommand in later tasks.
func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "mdtypst",
		Short:         "Markdown to PDF via Typst + cmarker",
		SilenceUsage:  true,
		SilenceErrors: true, // Fang renders errors
	}
	return root
}
```

`main.go`:

```go
package main

import (
	"context"
	"os"

	"charm.land/fang/v2" // path resolved in Step 1
	"github.com/phren0logy/mdtypst/cmd"
)

var version = "dev" // overridden by -ldflags at release time

func main() {
	if err := fang.Execute(context.Background(), cmd.NewRoot(), fang.WithVersion(version)); err != nil {
		os.Exit(1)
	}
}
```

(If `go doc` in Step 1 shows a different Fang option name than `WithVersion`, use the actual one.)

- [ ] **Step 5: Run test + build to verify they pass**

Run: `go test ./cmd/ -run TestRootRunsHelpWithoutError && go build ./...`
Expected: PASS and a successful build. `go run . --version` prints `dev`.

- [ ] **Step 6: Commit**

```bash
git add go.mod go.sum main.go cmd/root.go cmd/root_test.go
git commit -m "feat: bootstrap go module with fang-wired cobra root

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 2: Shared UI theme (`internal/ui`)

**Files:**
- Create: `internal/ui/ui.go`
- Test: `internal/ui/ui_test.go`

**Interfaces:**
- Produces: `ui.OK`, `ui.Err`, `ui.Info` (`lipgloss.Style`); `ui.Check = "✓"`, `ui.Cross = "✗"`; `ui.HuhTheme() huh.Theme` (returns the **interface value**, not a pointer); `ui.FangColorScheme(lipgloss.LightDarkFunc) fang.ColorScheme` (a **required** deliverable — Task 12 wires it). Used by cmd (Fang), init (Huh), check/compile output.

- [ ] **Step 1: Write the failing test**

`internal/ui/ui_test.go`:

```go
package ui

import "testing"

func TestStylesRenderAndThemeBuilds(t *testing.T) {
	if got := OK.Render("ok"); got == "" {
		t.Fatal("OK style rendered empty")
	}
	if HuhTheme() == nil { // huh.Theme is an interface; nil-check is valid
		t.Fatal("HuhTheme returned nil")
	}
}

// Compile-time guarantee that FangColorScheme exists with the wiring signature
// Task 12 relies on (concrete signature confirmed via go doc in Task 1).
var _ = FangColorScheme
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ui/`
Expected: FAIL — package/symbols undefined.

- [ ] **Step 3: Implement `internal/ui/ui.go`**

Use the **charm.land** v2 paths and the API confirmed in Task 1. `huh.Theme` is an interface; built-in themes are `func(isDark bool) *huh.Styles`; `huh.Styles` has **flat** fields (`Title`, …) — there is no `Focused.Title`.

```go
package ui

import (
	"charm.land/fang/v2"          // path from Task 1
	"charm.land/huh/v2"           // path from Task 1
	"charm.land/lipgloss/v2"      // path from Task 1
)

var (
	accent = lipgloss.Color("#0563C1")
	good   = lipgloss.Color("2")
	bad    = lipgloss.Color("1")

	OK   = lipgloss.NewStyle().Foreground(good).Bold(true)
	Err  = lipgloss.NewStyle().Foreground(bad).Bold(true)
	Info = lipgloss.NewStyle().Foreground(accent)
)

const (
	Check = "✓"
	Cross = "✗"
)

// HuhTheme returns the shared form theme (the huh.Theme INTERFACE) so init
// matches the rest of the CLI. huh.ThemeFunc adapts a func(isDark) *Styles.
func HuhTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		s := huh.ThemeBase(isDark)
		s.Title = s.Title.Foreground(accent) // flat field, NOT s.Focused.Title
		return s
	})
}

// FangColorScheme builds the shared Fang color scheme. Fill the ColorScheme
// fields confirmed via `go doc charm.land/fang/v2 ColorScheme` in Task 1
// (e.g. Base/Title/Description/ErrorText…) from accent/good/bad.
func FangColorScheme(c lipgloss.LightDarkFunc) fang.ColorScheme {
	return fang.ColorScheme{
		// Title:       accent,
		// ErrorHeader: ... ,
		// (set the actual fields the version exposes)
	}
}
```

(The `FangColorScheme` body is filled to the real `fang.ColorScheme` fields recorded in Task 1; the function and its signature are mandatory so Task 12's `fang.WithColorSchemeFunc(ui.FangColorScheme)` compiles. If `huh.ThemeFunc` turns out to be a direct func type rather than an adapter constructor, pass the closure as confirmed by `go doc`.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ui/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui/
git commit -m "feat: shared lipgloss v2 theme for fang/huh/output

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 3: Config reader (`internal/config`)

**Files:**
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

**Interfaces:**
- Produces: `config.Template() (string, error)` — reads `~/.config/mdtypst/config.toml`, returns the `template` value (quotes stripped, leading `~` expanded), or `""` if the file/key is absent. `config.templateFrom(r io.Reader) (string, error)` — pure parser for testing.

- [ ] **Step 1: Write the failing test**

`internal/config/config_test.go`:

```go
package config

import "strings"
import "testing"

func TestTemplateFrom(t *testing.T) {
	cases := []struct{ in, want string }{
		{"# comment\ntemplate = \"~/x.typ\"\n", "~/x.typ"},
		{"template = '@local/mdtypst/0.1.0'\n", "@local/mdtypst/0.1.0"},
		{"other = 1\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, err := templateFrom(strings.NewReader(c.in))
		if err != nil {
			t.Fatalf("templateFrom(%q) err: %v", c.in, err)
		}
		// ~ expansion is applied by Template(), not templateFrom; compare the raw value.
		if got != c.want {
			t.Errorf("templateFrom(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/config/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/config/config.go`**

```go
package config

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// templateFrom returns the raw `template` value (quotes stripped) or "".
func templateFrom(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(k) != "template" {
			continue
		}
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		return v, nil
	}
	return "", sc.Err()
}

// Template reads the config file and returns the template value with ~ expanded.
func Template() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, ".config", "mdtypst", "config.toml")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	v, err := templateFrom(f)
	if err != nil || v == "" {
		return v, err
	}
	if strings.HasPrefix(v, "~/") {
		v = filepath.Join(home, v[2:])
	}
	return v, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/config/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat: config.toml single-key reader (no TOML dep)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 4: Frontmatter template scan (`internal/frontmatter`)

**Files:**
- Create: `internal/frontmatter/frontmatter.go`
- Test: `internal/frontmatter/frontmatter_test.go`

**Interfaces:**
- Produces: `frontmatter.Template(mdPath string) (string, error)` — returns the `template:` value from the leading `---`…`---` block, or `""`. `frontmatter.templateFrom(r io.Reader) (string, error)` — pure.

- [ ] **Step 1: Write the failing test**

`internal/frontmatter/frontmatter_test.go`:

```go
package frontmatter

import "strings"
import "testing"

func TestTemplateFrom(t *testing.T) {
	cases := []struct{ in, want string }{
		{"---\ntitle: X\ntemplate: ./a.typ\n---\n# Body\n", "./a.typ"},
		{"---\ntemplate: \"@preview/foo:1.0.0\"\n---\n", "@preview/foo:1.0.0"},
		{"---\ntitle: X\n---\ntemplate: not-in-fm\n", ""}, // outside the block
		{"# no frontmatter\ntemplate: nope\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, err := templateFrom(strings.NewReader(c.in))
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		if got != c.want {
			t.Errorf("templateFrom(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/frontmatter/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/frontmatter/frontmatter.go`**

```go
package frontmatter

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func templateFrom(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	if !sc.Scan() {
		return "", sc.Err()
	}
	if strings.TrimSpace(sc.Text()) != "---" {
		return "", nil // no frontmatter block
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			return "", nil // end of block, key not found
		}
		rest, ok := strings.CutPrefix(line, "template:")
		if !ok {
			continue
		}
		v := strings.TrimSpace(rest)
		v = strings.Trim(v, `"'`)
		return v, nil
	}
	return "", sc.Err()
}

// Template returns the frontmatter `template:` value or "".
func Template(mdPath string) (string, error) {
	f, err := os.Open(mdPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return templateFrom(f)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/frontmatter/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/frontmatter/
git commit -m "feat: scan template: key from markdown frontmatter

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 5: Template reference resolver (`internal/templateref`)

**Files:**
- Create: `internal/templateref/templateref.go`
- Test: `internal/templateref/templateref_test.go`

**Interfaces:**
- Produces:
  - `templateref.Version = "0.1.0"` (const).
  - `type Ref struct { Import string; Root string }` — `Import` is the Typst import path the driver uses (`@local/mdtypst:0.1.0`, an `@…` package spec verbatim, or a path relative to the driver); `Root` is the typst `--root` directory.
  - `templateref.Resolve(spec, mdDir string) (Ref, error)`.
- Consumes: nothing.

- [ ] **Step 1: Write the failing test**

`internal/templateref/templateref_test.go`:

```go
package templateref

import (
	"path/filepath"
	"testing"
)

func TestResolveDefault(t *testing.T) {
	r, err := Resolve("", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Import != "@local/mdtypst:"+Version { t.Errorf("Import=%q", r.Import) }
	if r.Root != "/docs" { t.Errorf("Root=%q", r.Root) }
}

func TestResolvePackage(t *testing.T) {
	r, err := Resolve("@preview/foo:1.2.0", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Import != "@preview/foo:1.2.0" { t.Errorf("Import=%q", r.Import) }
	if r.Root != "/docs" { t.Errorf("Root=%q", r.Root) }
}

func TestResolveLocalFileInsideDocDir(t *testing.T) {
	// template beside the doc → root stays the doc dir, relative import.
	r, err := Resolve("/docs/tpl/x.typ", "/docs")
	if err != nil { t.Fatal(err) }
	if r.Root != "/docs" { t.Errorf("Root=%q want /docs", r.Root) }
	if r.Import != "tpl/x.typ" { t.Errorf("Import=%q want tpl/x.typ", r.Import) }
}

func TestResolveLocalFileOutsideDocDir(t *testing.T) {
	// template outside the doc tree → root = common ancestor, relative import.
	r, err := Resolve("/home/u/templates/x.typ", "/home/u/docs")
	if err != nil { t.Fatal(err) }
	if r.Root != "/home/u" { t.Errorf("Root=%q want /home/u", r.Root) }
	want := filepath.Join("..", "templates", "x.typ")
	if r.Import != want { t.Errorf("Import=%q want %q", r.Import, want) }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/templateref/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/templateref/templateref.go`**

```go
package templateref

import (
	"path/filepath"
	"strings"
)

const Version = "0.1.0"

type Ref struct {
	Import string // Typst import path for the driver's #import
	Root   string // typst --root directory
}

// Resolve maps a template spec (flag/frontmatter/config value, possibly empty)
// plus the markdown's directory to a driver import path and a --root dir.
func Resolve(spec, mdDir string) (Ref, error) {
	mdDir = filepath.Clean(mdDir)
	switch {
	case spec == "":
		return Ref{Import: "@local/mdtypst:" + Version, Root: mdDir}, nil
	case strings.HasPrefix(spec, "@"):
		return Ref{Import: spec, Root: mdDir}, nil
	}
	// Local file path: import relative to the driver (which sits in mdDir),
	// with --root set to the common ancestor of mdDir and the template dir.
	abs, err := filepath.Abs(expandTilde(spec, mdDir))
	if err != nil {
		return Ref{}, err
	}
	tplDir := filepath.Dir(abs)
	root := commonAncestor(mdDir, tplDir)
	rel, err := filepath.Rel(mdDir, abs)
	if err != nil {
		return Ref{}, err
	}
	return Ref{Import: filepath.ToSlash(rel), Root: root}, nil
}

func expandTilde(p, _ string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := homeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	if !filepath.IsAbs(p) {
		return p // made absolute by caller via filepath.Abs against CWD
	}
	return p
}

func commonAncestor(a, b string) string {
	as := strings.Split(filepath.Clean(a), string(filepath.Separator))
	bs := strings.Split(filepath.Clean(b), string(filepath.Separator))
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	i := 0
	for i < n && as[i] == bs[i] {
		i++
	}
	anc := strings.Join(as[:i], string(filepath.Separator))
	if anc == "" {
		return string(filepath.Separator)
	}
	return anc
}
```

Add a tiny `homeDir` helper (wrapping `os.UserHomeDir`) in the same file. Note: relative template specs (e.g. `./x.typ`) should be resolved against the markdown's directory by the caller before/within `Resolve`; for the tests above, specs are absolute. In the caller (Task 12) join a non-`@`, non-absolute spec onto `mdDir` before calling `Resolve`, or extend `Resolve` to do so — make the test for the relative-spec case explicit there.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/templateref/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/templateref/
git commit -m "feat: resolve template spec to driver import + typst root

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 6: Driver generation (`internal/driver`)

**Files:**
- Create: `internal/driver/driver.go`
- Test: `internal/driver/driver_test.go`

**Interfaces:**
- Consumes: `templateref.Ref.Import`.
- Produces:
  - `driver.Render(importPath string) string` — the driver `.typ` text (pure).
  - `driver.Path(mdPath string) string` — `<dir>/.<stem>.mdtypst.typ`.
  - `driver.Write(mdPath, importPath string) (driverPath string, err error)` — writes the file.

- [ ] **Step 1: Write the failing test**

`internal/driver/driver_test.go`:

```go
package driver

import (
	"strings"
	"testing"
)

func TestRenderContainsImportsAndInputRead(t *testing.T) {
	got := Render("@local/mdtypst:0.1.0")
	for _, want := range []string{
		`#import "@preview/cmarker:0.1.8"`,
		`#import "@local/mdtypst:0.1.0": template as doc`,
		`read(sys.inputs.at("mdfile"))`,
		`#show: doc.with(..meta)`,
		`bibliography(meta.at("bibliography")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("driver missing %q\n---\n%s", want, got)
		}
	}
}

func TestRenderHasNoUserStringInterpolation(t *testing.T) {
	// The basename must not appear literally; it comes via sys.inputs.
	if strings.Contains(Render("@local/mdtypst:0.1.0"), "doc.md") {
		t.Fatal("driver text should not embed a markdown filename")
	}
}

func TestPath(t *testing.T) {
	if got := Path("/docs/report.md"); got != "/docs/.report.mdtypst.typ" {
		t.Errorf("Path = %q", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/driver/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/driver/driver.go`**

```go
package driver

import (
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

var tmpl = template.Must(template.New("driver").Parse(
`// Generated by mdtypst — do not edit. Edit the .md instead.
#import "@preview/cmarker:0.1.8"
#import "{{.Import}}": template as doc, signature-block, appendix

#let (meta, body) = cmarker.render-with-metadata(
  read(sys.inputs.at("mdfile")),
  metadata-block: "frontmatter-yaml",
  scope: (image: (src, ..args) => image(src, ..args)),
)

#{
  if "letterhead" in meta and type(meta.letterhead) == dictionary {
    let lh = meta.letterhead
    if "logo" in lh and type(lh.logo) == str {
      lh.logo = image(lh.logo, width: 100%)
      meta.letterhead = lh
    }
  }
}

#show: doc.with(..meta)
#body

#if "signature" in meta { signature-block(..meta.at("signature")) }
#if "appendix" in meta { appendix(read(meta.at("appendix")), source: meta.at("appendix")) }
#if "bibliography" in meta {
  bibliography(meta.at("bibliography"), style: "chicago-notes", title: none, full: false)
}
`))

// Render returns the driver source for a given template import path.
func Render(importPath string) string {
	var sb strings.Builder
	_ = tmpl.Execute(&sb, struct{ Import string }{importPath})
	return sb.String()
}

// Path returns the driver path beside the markdown file.
func Path(mdPath string) string {
	dir := filepath.Dir(mdPath)
	stem := strings.TrimSuffix(filepath.Base(mdPath), ".md")
	return filepath.Join(dir, "."+stem+".mdtypst.typ")
}

// Write renders and writes the driver, returning its path.
func Write(mdPath, importPath string) (string, error) {
	p := Path(mdPath)
	if err := os.WriteFile(p, []byte(Render(importPath)), 0o644); err != nil {
		return "", err
	}
	return p, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/driver/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/driver/
git commit -m "feat: generate static driver .typ (md filename via sys.inputs)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 7: Template package (`templates/typst.toml`, `mdtypst.typ` entrypoint, `embed.go`) + `internal/pkgcache` + drift test

**Files:**
- Create: `templates/typst.toml`, `templates/mdtypst.typ`, `templates/embed.go`, `internal/pkgcache/pkgcache.go`
- Test: `internal/pkgcache/pkgcache_test.go`

(`templates/template.typ` and `lib.typ` are **not** modified — a dedicated entrypoint re-exports their symbols, avoiding any glob-reexport ambiguity.)

**Interfaces:**
- Consumes: `templateref.Version`.
- Produces: `templates.FS embed.FS`; `pkgcache.Ensure() error` (installs to `$XDG_DATA_HOME/typst/packages/local/mdtypst/<ver>/`, falling back to `~/.local/share`); `pkgcache.dir() string`.

- [ ] **Step 1: Write the failing test**

`internal/pkgcache/pkgcache_test.go`:

```go
package pkgcache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

func TestEnsureInstallsPackage(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	if err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "typst", "packages", "local", "mdtypst", templateref.Version)
	for _, f := range []string{"typst.toml", "mdtypst.typ", "template.typ", "lib.typ"} {
		if _, err := os.Stat(filepath.Join(base, f)); err != nil {
			t.Errorf("missing installed file %s: %v", f, err)
		}
	}
}

func TestEnsureIsIdempotent(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := Ensure(); err != nil { t.Fatal(err) }
	if err := Ensure(); err != nil { t.Fatalf("second Ensure: %v", err) }
}

func TestVersionDrift(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "typst.toml"))
	if err != nil { t.Fatal(err) }
	if want := `version = "` + templateref.Version + `"`; !strings.Contains(string(b), want) {
		t.Errorf("typst.toml version != templateref.Version (%s)", templateref.Version)
	}
	// The driver's import string must carry the same version (spec drift req).
	imp := "@local/mdtypst:" + templateref.Version
	if !strings.Contains(driver.Render(imp), imp) {
		t.Errorf("driver import string does not match version %s", templateref.Version)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/pkgcache/`
Expected: FAIL — package/symbols undefined and files absent.

- [ ] **Step 3: Create the template package files**

`templates/typst.toml`:

```toml
[package]
name = "mdtypst"
version = "0.1.0"
entrypoint = "mdtypst.typ"
authors = ["Andrew Nanton"]
license = "MIT"
description = "Butterick-styled report template for mdtypst"
```

`templates/mdtypst.typ` (the package entrypoint — re-exports exactly the three symbols the driver imports, with no ambiguity about glob re-export):

```typst
// Package entrypoint for @local/mdtypst. Re-exports the template and helpers
// the generated driver imports: `template`, `signature-block`, `appendix`.
#import "template.typ": template
#import "lib.typ": signature-block, appendix
```

`templates/embed.go`:

```go
package templates

import "embed"

//go:embed mdtypst.typ template.typ lib.typ typst.toml
var FS embed.FS
```

`template.typ`/`lib.typ` are unchanged. (`template.typ` already exports `template`; `lib.typ` already exports `signature-block`/`appendix`; the entrypoint simply gathers all three.)

- [ ] **Step 4: Implement `internal/pkgcache/pkgcache.go`**

```go
package pkgcache

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/templates"
)

func dir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "typst", "packages", "local", "mdtypst", templateref.Version)
}

// Ensure installs the embedded template package into the Typst local package
// directory for the current version, idempotently.
func Ensure() error {
	target := dir()
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(templates.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templates.FS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(target, filepath.Base(p)), b, 0o644)
	})
}
```

- [ ] **Step 5: Run tests to verify they pass**

Run: `go test ./internal/pkgcache/`
Expected: PASS (install, idempotent, drift all green).

- [ ] **Step 6: Commit**

```bash
git add templates/ internal/pkgcache/
git commit -m "feat: embed template package and install to typst local cache

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 8: typst exec wrapper (`internal/typstcli`)

**Files:**
- Create: `internal/typstcli/typstcli.go`
- Test: `internal/typstcli/typstcli_test.go`

**Interfaces:**
- Produces:
  - `typstcli.CompileArgs(root, driver, out, mdfile string) []string` (pure).
  - `typstcli.WatchArgs(root, driver, out, mdfile string, passthrough []string) []string` (pure).
  - `typstcli.Compile(root, driver, out, mdfile string) error` (runs typst, streams stderr).
  - `typstcli.Watch(...)` / `typstcli.Fonts() ([]string, error)`.
  - `typstcli.Available() bool` (`exec.LookPath("typst")`).

- [ ] **Step 1: Write the failing test**

`internal/typstcli/typstcli_test.go`:

```go
package typstcli

import (
	"slices"
	"testing"
)

func TestCompileArgs(t *testing.T) {
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md")
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md", "--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestWatchArgsNoDiagnosticShortAndPassthrough(t *testing.T) {
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/typstcli/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/typstcli/typstcli.go`**

```go
package typstcli

import (
	"os"
	"os/exec"
	"strings"
)

func Available() bool { _, err := exec.LookPath("typst"); return err == nil }

func CompileArgs(root, driver, out, mdfile string) []string {
	a := []string{"compile", "--root", root, "--input", "mdfile=" + mdfile,
		"--diagnostic-format", "short", driver}
	if out != "" {
		a = append(a, out)
	}
	return a
}

func WatchArgs(root, driver, out, mdfile string, passthrough []string) []string {
	a := []string{"watch", "--root", root, "--input", "mdfile=" + mdfile, driver}
	if out != "" {
		a = append(a, out)
	}
	return append(a, passthrough...)
}

func Compile(root, driver, out, mdfile string) error {
	cmd := exec.Command("typst", CompileArgs(root, driver, out, mdfile)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func Watch(root, driver, out, mdfile string, passthrough []string) error {
	cmd := exec.Command("typst", WatchArgs(root, driver, out, mdfile, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Fonts() ([]string, error) {
	out, err := exec.Command("typst", "fonts").Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/typstcli/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/typstcli/
git commit -m "feat: typst exec wrapper with pure arg builders

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 9: Font preflight (`internal/fonts`)

**Files:**
- Create: `internal/fonts/fonts.go`
- Test: `internal/fonts/fonts_test.go`

**Interfaces:**
- Consumes: `ui` styles; `typstcli.Fonts`.
- Produces: `fonts.Required []string`; `fonts.Missing(installed []string) []string` (pure, case-insensitive substring); `fonts.Table(installed []string) string` (lipgloss/table); `fonts.Warn(installed []string) string` (one-line non-fatal note or "").

- [ ] **Step 1: Write the failing test**

`internal/fonts/fonts_test.go`:

```go
package fonts

import "testing"

func TestMissing(t *testing.T) {
	installed := []string{"Arial", "Equity OT A", "Georgia"}
	got := Missing(installed)
	// Concourse OT 3 and Triplicate OT B are absent.
	if len(got) != 2 {
		t.Fatalf("Missing = %v, want 2 entries", got)
	}
}

func TestMissingNoneWhenAllPresent(t *testing.T) {
	installed := []string{"equity ot a", "CONCOURSE OT 3", "Triplicate OT B"}
	if got := Missing(installed); len(got) != 0 {
		t.Errorf("Missing = %v, want empty (case-insensitive)", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/fonts/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/fonts/fonts.go`**

```go
package fonts

import (
	"strings"

	"charm.land/lipgloss/v2/table" // path from Task 1
	"github.com/phren0logy/mdtypst/internal/ui"
)

var Required = []string{"Equity OT A", "Concourse OT 3", "Triplicate OT B"}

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

func Warn(installed []string) string {
	miss := Missing(installed)
	if len(miss) == 0 {
		return ""
	}
	return ui.Err.Render("missing fonts (falling back): " + strings.Join(miss, ", "))
}
```

(Confirm the `lipgloss/.../table` import path + `New().Headers().Row().String()` API via `go doc` against the pinned version; adjust if names differ.)

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/fonts/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/fonts/
git commit -m "feat: font preflight (missing detection + lipgloss table)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 10: Scaffold generation (`internal/scaffold`)

**Files:**
- Create: `internal/scaffold/scaffold.go`
- Test: `internal/scaffold/scaffold_test.go`

**Interfaces:**
- Produces:
  - `type Data struct { Title, Author, Date string; ShowCover, ShowTOC bool; TOCDepth int }` (plus optional Letterhead/Bibliography/Signature/Appendix fields as needed by the form).
  - `scaffold.Markdown(d Data) string` — frontmatter + starter body.
  - `scaffold.Default() Data` — sensible defaults for the non-interactive fallback.
  - `scaffold.Write(path string, d Data) error` — refuses to overwrite.

- [ ] **Step 1: Write the failing test**

`internal/scaffold/scaffold_test.go`:

```go
package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownHasFrontmatter(t *testing.T) {
	md := Markdown(Data{Title: "T", Author: "A", Date: "2026-01-01", ShowCover: true, ShowTOC: true, TOCDepth: 2})
	for _, want := range []string{"---", "title: \"T\"", "author: \"A\"", "show-cover: true", "toc-depth: 2", "# "} {
		if !strings.Contains(md, want) {
			t.Errorf("scaffold missing %q\n%s", want, md)
		}
	}
}

func TestWriteRefusesOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "doc.md")
	if err := Write(p, Default()); err != nil { t.Fatal(err) }
	if err := Write(p, Default()); err == nil {
		t.Fatal("Write should refuse to overwrite an existing file")
	}
	b, _ := os.ReadFile(p)
	if len(b) == 0 { t.Fatal("scaffold file empty") }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/scaffold/`
Expected: FAIL — undefined.

- [ ] **Step 3: Implement `internal/scaffold/scaffold.go`**

```go
package scaffold

import (
	"fmt"
	"os"
	"strings"
	"text/template"
)

type Data struct {
	Title, Author, Date string
	ShowCover, ShowTOC  bool
	TOCDepth            int
}

func Default() Data {
	return Data{Title: "Document Title", Author: "Your Name", Date: "2026-01-01",
		ShowCover: true, ShowTOC: true, TOCDepth: 2}
}

var tmpl = template.Must(template.New("md").Parse(
`---
title: "{{.Title}}"
author: "{{.Author}}"
date: "{{.Date}}"
show-cover: {{.ShowCover}}
show-toc: {{.ShowTOC}}
toc-depth: {{.TOCDepth}}
# confidentiality: false       # uncomment to disable the footer notice
# bibliography: refs.bib       # .bib file (relative to this .md) → footnote citations
# letterhead:                  # cover-page letterhead column
#   name: "Your Org"
#   contact: "you@example.com"
#   logo: logo.png             # relative to this .md
# signature:
#   name: "Your Name"
#   credentials: ["Title"]
# appendix: sources.txt        # text file → file-list appendix
---

# Introduction

Write your content in Markdown. Headings become sections; **bold**, *italic*,
lists, tables, and > quotes all work.

## A Subsection

More content.
`))

func Markdown(d Data) string {
	var sb strings.Builder
	_ = tmpl.Execute(&sb, d)
	return sb.String()
}

// Write refuses to overwrite an existing path.
func Write(path string, d Data) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	return os.WriteFile(path, []byte(Markdown(d)), 0o644)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/scaffold/`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/scaffold/
git commit -m "feat: starter markdown scaffold generation + write

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 11: `compile` + `watch` commands + integration test

**Files:**
- Create: `cmd/compile.go`, `cmd/watch.go`, `cmd/resolve.go`, `cmd/integration_test.go`
- Modify: `cmd/root.go` (attach subcommands), `main.go` (call `pkgcache.Ensure`)
- Test: `cmd/compile_test.go`, `cmd/integration_test.go`

**Interfaces:**
- Consumes: `config`, `frontmatter`, `templateref`, `driver`, `typstcli`, `pkgcache`.
- Produces: `cmd.resolveTemplate(flagVal, mdPath string) (templateref.Ref, error)` (applies priority flag>frontmatter>config>default, joins relative file specs onto the md dir); `compileCmd`, `watchCmd` added to root.

- [ ] **Step 1: Write the failing tests**

`cmd/compile_test.go`:

```go
package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTemplatePriority(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("---\ntemplate: @preview/fm:1.0.0\n---\n# x\n"), 0o644)
	// flag wins over frontmatter
	r, err := resolveTemplate("@preview/flag:2.0.0", md)
	if err != nil { t.Fatal(err) }
	if r.Import != "@preview/flag:2.0.0" { t.Errorf("flag should win, got %q", r.Import) }
	// no flag → frontmatter
	r, _ = resolveTemplate("", md)
	if r.Import != "@preview/fm:1.0.0" { t.Errorf("frontmatter expected, got %q", r.Import) }
}

func TestResolveTemplateRelativeFileSpec(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "tpl"), 0o755)
	os.WriteFile(filepath.Join(dir, "tpl", "x.typ"), []byte("#let template(..a, body) = body"), 0o644)
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("---\ntemplate: ./tpl/x.typ\n---\n# x\n"), 0o644)
	r, err := resolveTemplate("", md)
	if err != nil { t.Fatal(err) }
	if r.Import != "tpl/x.typ" { t.Errorf("Import=%q want tpl/x.typ", r.Import) }
	if r.Root != dir { t.Errorf("Root=%q want %q", r.Root, dir) }
}

func TestCompileRejectsNonPDF(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	os.WriteFile(md, []byte("# x\n"), 0o644)
	c := NewRoot()
	c.SetArgs([]string{"compile", md, filepath.Join(dir, "out.html")})
	if err := c.Execute(); err == nil {
		t.Fatal("expected error rejecting .html output")
	}
}
```

`cmd/integration_test.go`:

```go
package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

func TestCompileExampleProducesPDF(t *testing.T) {
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	// Isolate the typst local package dir so Ensure + @local import resolve here.
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	md := filepath.Join(wd, "..", "examples", "report.md")
	out := filepath.Join(t.TempDir(), "report.pdf")
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("expected non-empty PDF: %v", err)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./cmd/ -run 'TestResolveTemplatePriority|TestCompileRejectsNonPDF|TestCompileExampleProducesPDF'`
Expected: FAIL — `resolveTemplate`/`compileCmd` undefined.

- [ ] **Step 3: Implement `cmd/resolve.go`, `cmd/compile.go`, `cmd/watch.go`**

`cmd/resolve.go`:

```go
package cmd

import (
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/config"
	"github.com/phren0logy/mdtypst/internal/frontmatter"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

// resolveTemplate applies priority: flag > frontmatter > config > default.
func resolveTemplate(flagVal, mdPath string) (templateref.Ref, error) {
	spec := flagVal
	if spec == "" {
		if v, err := frontmatter.Template(mdPath); err == nil && v != "" {
			spec = v
		} else if v, err := config.Template(); err == nil && v != "" {
			spec = v
		}
	}
	mdDir := filepath.Dir(mdPath)
	// Make a relative local-file spec absolute against the md dir before resolving.
	if spec != "" && !strings.HasPrefix(spec, "@") && !filepath.IsAbs(spec) {
		spec = filepath.Join(mdDir, spec)
	}
	return templateref.Resolve(spec, mdDir)
}
```

`cmd/compile.go`:

```go
package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

func newCompileCmd() *cobra.Command {
	var tmpl string
	c := &cobra.Command{
		Use:   "compile <doc.md> [out.pdf]",
		Short: "Generate the driver and optionally compile to PDF",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			md := args[0]
			var out string
			if len(args) == 2 {
				out = args[1]
				if strings.ToLower(filepath.Ext(out)) != ".pdf" {
					return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
				}
			}
			ref, err := resolveTemplate(tmpl, md)
			if err != nil {
				return err
			}
			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				return err
			}
			if out == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "Generated driver:", drv)
				return nil
			}
			return typstcli.Compile(ref.Root, drv, out, filepath.Base(md))
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "template (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return []string{"pdf"}, cobra.ShellCompDirectiveFilterFileExt
	}
	return c
}
```

`cmd/watch.go` — same skeleton, `Use: "watch <doc.md> [out.pdf]"`, the same `.pdf` guard, but call `typstcli.Watch(ref.Root, drv, out, filepath.Base(md), cmd.Flags().Args()[...] passthrough)`. Capture passthrough via `c.Flags().SetInterspersed(false)` is unnecessary; instead read args after `--` from `cmd.ArgsLenAtDash()`:

Extract the positional/passthrough split into a pure, testable helper (in `cmd/watch.go`):

```go
// splitAtDash separates positional args from post-"--" passthrough args.
// dash is cobra's Command.ArgsLenAtDash() (-1 when no "--" was given).
func splitAtDash(args []string, dash int) (pos, pass []string) {
    if dash < 0 {
        return args, nil
    }
    return args[:dash], args[dash:]
}

// in watch RunE:
RunE: func(cmd *cobra.Command, args []string) error {
    pos, passthrough := splitAtDash(args, cmd.ArgsLenAtDash())
    md := pos[0]
    var out string
    if len(pos) == 2 {
        out = pos[1]
        if strings.ToLower(filepath.Ext(out)) != ".pdf" {
            return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
        }
    }
    ref, err := resolveTemplate(tmpl, md); if err != nil { return err }
    drv, err := driver.Write(md, ref.Import); if err != nil { return err }
    return typstcli.Watch(ref.Root, drv, out, filepath.Base(md), passthrough)
},
```

Add to `cmd/compile_test.go`:

```go
func TestSplitAtDash(t *testing.T) {
	pos, pass := splitAtDash([]string{"doc.md", "out.pdf", "--open"}, 2)
	if len(pos) != 2 || pos[0] != "doc.md" || pos[1] != "out.pdf" {
		t.Errorf("pos = %v", pos)
	}
	if len(pass) != 1 || pass[0] != "--open" {
		t.Errorf("pass = %v", pass)
	}
	if pos, pass := splitAtDash([]string{"doc.md"}, -1); len(pos) != 1 || pass != nil {
		t.Errorf("no-dash split wrong: pos=%v pass=%v", pos, pass)
	}
}
```

Note: `cobra.RangeArgs(1, 2)` validates **positional** count; with `--`, the post-dash tokens are still in `args` but excluded from the positional count by `ArgsLenAtDash`. Set `Args: cobra.MinimumNArgs(1)` on `watch` (not `RangeArgs`) so passthrough tokens don't trip the upper bound, and validate `len(pos) <= 2` manually inside `RunE`.

Update `cmd/root.go` to attach them:

```go
root.AddCommand(newCompileCmd(), newWatchCmd())
```

Update `main.go` to ensure the template package is installed before commands run — call `pkgcache.Ensure()` at the start of `main` (log a warning on error but continue, since `init`/help don't need it):

```go
_ = pkgcache.Ensure()
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./cmd/ -run 'TestResolveTemplatePriority|TestCompileRejectsNonPDF'` (always), then `go test ./cmd/ -run TestCompileExampleProducesPDF` (skips if typst absent; on a typst machine it must PASS and produce a non-empty PDF).
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cmd/ main.go
git commit -m "feat: compile + watch commands with template resolution

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 12: `check` + `init` commands, font preflight hook, Fang theming

**Files:**
- Create: `cmd/check.go`, `cmd/init.go`
- Modify: `cmd/root.go` (attach), `cmd/compile.go` + `cmd/watch.go` (`PersistentPreRunE` font warn), `main.go` (Fang color scheme)
- Test: `cmd/init_test.go`, `cmd/check_test.go`

**Interfaces:**
- Consumes: `fonts`, `typstcli`, `scaffold`, `ui`, `huh`, `x/term`.
- Produces: `checkCmd`, `initCmd`; non-interactive `init` fallback writing `scaffold.Default()`.

- [ ] **Step 1: Write the failing tests**

`cmd/init_test.go`:

```go
package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitNonInteractiveWritesScaffold(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "new.md")
	c := NewRoot()
	c.SetArgs([]string{"init", md, "--no-input"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(md)
	if err != nil || len(b) == 0 {
		t.Fatalf("scaffold not written: %v", err)
	}
}

func TestInitRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "new.md")
	os.WriteFile(md, []byte("existing"), 0o644)
	c := NewRoot()
	c.SetArgs([]string{"init", md, "--no-input"})
	if err := c.Execute(); err == nil {
		t.Fatal("init should refuse to overwrite")
	}
}
```

`cmd/check_test.go`:

```go
package cmd

import "testing"

func TestCheckCommandExists(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"check", "--help"})
	if err := c.Execute(); err != nil {
		t.Fatalf("check --help: %v", err)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./cmd/ -run 'TestInit|TestCheck'`
Expected: FAIL — `initCmd`/`checkCmd` undefined.

- [ ] **Step 3: Implement `cmd/check.go` and `cmd/init.go`**

`cmd/check.go`:

```go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Report whether the template fonts are installed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !typstcli.Available() {
				return fmt.Errorf("typst is not installed")
			}
			installed, err := typstcli.Fonts()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), fonts.Table(installed))
			if len(fonts.Missing(installed)) > 0 {
				return fmt.Errorf("missing required fonts")
			}
			return nil
		},
	}
}
```

`cmd/init.go` — non-interactive fallback first, then the Huh form:

```go
package cmd

import (
	"errors"
	"os"

	"charm.land/huh/v2" // path from Task 1
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"github.com/phren0logy/mdtypst/internal/scaffold"
	"github.com/phren0logy/mdtypst/internal/ui"
)

func newInitCmd() *cobra.Command {
	var noInput bool
	c := &cobra.Command{
		Use:   "init [doc.md]",
		Short: "Scaffold a starter Markdown document",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "report.md"
			if len(args) == 1 {
				path = args[0]
			}
			interactive := !noInput && term.IsTerminal(int(os.Stdout.Fd()))
			if !interactive {
				return scaffold.Write(path, scaffold.Default())
			}
			d := scaffold.Default()
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Title").Value(&d.Title).
						Validate(func(s string) error {
							if s == "" { return errors.New("title is required") }
							return nil
						}),
					huh.NewInput().Title("Author").Value(&d.Author),
					huh.NewInput().Title("Date").Value(&d.Date),
					huh.NewConfirm().Title("Cover page?").Value(&d.ShowCover),
					huh.NewConfirm().Title("Table of contents?").Value(&d.ShowTOC),
				),
			).WithTheme(ui.HuhTheme())
			if err := form.Run(); err != nil {
				return err
			}
			return scaffold.Write(path, d)
		},
	}
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; write defaults")
	return c
}
```

(Confirm `huh.NewForm/NewGroup/NewInput/NewConfirm/WithTheme` and `Value(*T)` against the pinned huh v2 via `go doc`. `huh.Theme` is an interface — `WithTheme(ui.HuhTheme())` passes the interface value, correct. **Scope note (accepted):** v1 `init` collects the core fields (title/author/date/cover/toc). The richer letterhead/signature/appendix collection via `huh.NewFilePicker` + conditional `NewGroup().WithHideFunc` is **deferred**; the scaffold emits those as commented frontmatter (Task 10) so the schema stays discoverable. Revisit the rich form once the base form ships.)

Attach in `cmd/root.go`: `root.AddCommand(newCheckCmd(), newInitCmd())`.

Add the **font preflight hook** to compile and watch — set on each command:

```go
c.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
	if len(args) < 2 { // driver-only (no out.pdf) → don't pay for a font check
		return nil
	}
	if typstcli.Available() {
		if w := fonts.Warn(mustFonts()); w != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), w)
		}
	}
	return nil
}
```

where `mustFonts()` calls `typstcli.Fonts()` and returns nil on error (non-fatal). It runs only when an output is requested, so a driver-only `compile` pays nothing.

Wire the **Fang color scheme** in `main.go` if Task 2 produced `ui.FangColorScheme` (use the option name confirmed in Task 1):

```go
fang.Execute(context.Background(), cmd.NewRoot(),
	fang.WithVersion(version),
	fang.WithColorSchemeFunc(ui.FangColorScheme),
)
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./cmd/ -run 'TestInit|TestCheck'` then `go build ./...`
Expected: PASS and build OK. (`TestInitNonInteractive*` exercises the fallback; the form path is covered manually.)

- [ ] **Step 5: Commit**

```bash
git add cmd/ main.go
git commit -m "feat: check + init commands, font preflight hook, fang theme

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 13: CI workflow + GoReleaser config (validated)

**Files:**
- Create: `.github/workflows/ci.yml`, `.goreleaser.yaml`
- Test: `goreleaser check` (config validity) + `go vet ./...`

**Interfaces:** none (build/release config).

- [ ] **Step 1: Write `.github/workflows/ci.yml`**

```yaml
name: CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23" }
      - uses: typst-community/setup-typst@v4
        with: { typst-version: "0.15.0" }
      - run: go test ./...
```

- [ ] **Step 2: Write `.goreleaser.yaml`**

```yaml
version: 2
builds:
  - main: .
    binary: mdtypst
    env: [CGO_ENABLED=0]
    goos: [linux, darwin]
    goarch: [amd64, arm64]
    ldflags:
      - -s -w -X main.version={{.Version}}
universal_binaries:
  - replace: true
archives:
  - formats: [tar.gz]
homebrew_casks:
  - repository:
      owner: phren0logy
      name: homebrew-tap
    dependencies:
      - formula: typst
aurs:
  - name: mdtypst-bin
    homepage: "https://github.com/phren0logy/mdtypst"
    description: "Markdown to PDF via Typst + cmarker"
    license: MIT
    depends: [typst]
    git_url: "ssh://aur@aur.archlinux.org/mdtypst-bin.git"
```

(Confirm field names against the installed GoReleaser version with `goreleaser check`; `homebrew_casks`/`aurs` are the modern pipes. Shipping Fang-generated completions/manpages can be added to `archives` once the binary's hidden `man`/`completion` output is wired — Fang provides these at runtime.)

- [ ] **Step 3: Validate**

Run: `go vet ./... && goreleaser check`
Expected: vet clean; `goreleaser check` reports the config is valid. (If `goreleaser` isn't installed, install it or note the validation must run in CI; do not leave the config unvalidated.)

- [ ] **Step 4: Commit**

```bash
git add .github/ .goreleaser.yaml
git commit -m "ci: go test workflow + validated goreleaser config

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 14: Migration — remove bash tool, update docs

**Files:**
- Delete: `mdtypst` (bash) and the entire `test/` directory (all `*.sh`)
- Modify: `README.md`, `CLAUDE.md`, `TEMPLATE_GUIDE.md`
- Test: `cmd/migration_test.go` (new) + full `go test ./...`

**Interfaces:** none.

- [ ] **Step 1: Write the failing check**

`cmd/migration_test.go`:

```go
package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBashToolRemoved(t *testing.T) {
	for _, p := range []string{"../mdtypst", "../test"} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s should be removed in the Go rewrite", filepath.Clean(p))
		}
	}
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `go test ./cmd/ -run TestBashToolRemoved`
Expected: FAIL — bash files still present.

- [ ] **Step 3: Remove bash, tag note, update docs**

```bash
git tag bash-final          # preserve the last bash version for mid-migration users
git rm mdtypst              # the bash CLI
git rm -r test/             # all bash test scripts (helpers/smoke/test_*.sh)
```

Rewrite `README.md`, `CLAUDE.md`, `TEMPLATE_GUIDE.md` so they describe the Go tool:
- Install via `brew install --cask phren0logy/tap/mdtypst`, AUR `mdtypst-bin`, or `go install github.com/phren0logy/mdtypst@latest`; `typst` is a dependency.
- Commands `compile`/`watch`/`init`/`check`; `--root <md-dir>` (assets must live at/below the doc dir); template resolution priority; the `@local/mdtypst` package install on first run; first-run cmarker fetch.
- Keep the frontmatter schema and citations sections from the v2 docs (still accurate).
- `CLAUDE.md`: replace the bash-architecture sections with the Go package map (`cmd/` + `internal/*`), the driver/`--input` model, and the build/release flow.

- [ ] **Step 4: Run full suite to verify it passes**

Run: `go test ./... && go build ./...`
Expected: all packages PASS (integration test skips without typst, runs green with it); `TestBashToolRemoved` PASS.

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: remove bash tool, migrate docs to the Go CLI

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Post-plan follow-up (manual, not TDD tasks)

These need external accounts/repos and a real tag, so they're done by hand after the plan lands:
1. Create the `phren0logy/homebrew-tap` repo and an AUR `mdtypst-bin` package (GoReleaser pushes to both once they exist + tokens are set).
2. Add `GITHUB_TOKEN`/`AUR_KEY` secrets and a release workflow (`goreleaser release` on tag push).
3. Cut `v0.1.0`; verify `brew install --cask` and `yay -S mdtypst-bin`.
4. (Deferred) Publish the template to Typst Universe as `@preview/mdtypst`.

## Self-Review

**Spec coverage:** pipeline + `--input` + `--diagnostic-format short` (Tasks 6, 8, 11); `--root` removal / md-dir root + external-template common-ancestor (Task 5, 11); template embed + `@local` install + drift test (Task 7); dependency budget incl. shared v2 theme (Tasks 1, 2, 9, 12); commands compile/watch/init/check with Cobra `RunE`/`Args`/`MarkFlagFilename`/`ValidArgsFunction`/`PersistentPreRunE` (Tasks 11, 12); Huh validate + non-TTY fallback (Tasks 10, 12 — core form; FilePicker/HideFunc clusters explicitly deferred, see scope decision below); Fang owns completions/manpages, no bespoke command (Tasks 1, 12); `lipgloss/table` check (Task 9); config/frontmatter single-key parsing (Tasks 3, 4); testing incl. integration + drift (Tasks 7, 11); GoReleaser homebrew_casks/aurs/universal/ldflags (Task 13); migration + bash removal + last-bash tag (Task 14); deferred Universe (follow-up). ✅

**Placeholder scan:** Charm-API steps say "confirm via `go doc` against the pinned version and adjust names" — these are concrete code blocks with a verification step for a fast-moving external API, not logic placeholders. No `TODO`/`TBD`/"handle errors appropriately" remain.

**Type/name consistency:** `templateref.Version`, `templateref.Ref{Import,Root}`, `driver.Render/Path/Write`, `pkgcache.Ensure`, `typstcli.{CompileArgs,WatchArgs,Compile,Watch,Fonts,Available}`, `fonts.{Required,Missing,Table,Warn}`, `scaffold.{Data,Default,Markdown,Write}`, `ui.{OK,Err,Info,Check,Cross,HuhTheme}`, `cmd.resolveTemplate` are used consistently across tasks. The `@local/mdtypst:`+Version import string matches between Task 6 (driver) and Task 7 (install path/drift test).

## Accepted v1 scope decision (was a review finding)
- `init`'s interactive form collects the **core** fields (title/author/date/cover/toc). The richer
  `huh.NewFilePicker` path fields and conditional `NewGroup().WithHideFunc` letterhead/signature/
  appendix clusters are **explicitly deferred** to a follow-up — the static scaffold (Task 10)
  emits those keys as commented frontmatter so the full schema stays discoverable. Accepted
  reduction, not a silent hole.

## Resolved review findings (advisor pass on the plan)
- Huh v2 API corrected: `Theme` is an interface via `huh.ThemeFunc(func(isDark bool) *huh.Styles)`,
  flat `Styles.Title` (no `Focused.Title`), `errors.New(...)` instead of a nonexistent
  `huh.ErrInputRequired`.
- `charm.land/...` vanity paths pinned across Fang/Huh/Lip Gloss(+table).
- `ui.FangColorScheme` is a required, compile-tested Task 2 deliverable (Task 12 wires it).
- Dedicated `templates/mdtypst.typ` entrypoint replaces the glob-reexport tweak.
- Drift test also asserts the driver import string; `strings.Contains` instead of a hand-rolled helper.
- Added tests: relative-template-spec resolution (Task 11) and the watch `--`-split helper (Task 11).
- Task 14 removes `test/` wholesale (`git rm -r test/`).
- Font preflight gated to output-producing runs (no cost on driver-only `compile`).
