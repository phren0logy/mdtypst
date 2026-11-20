# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**mdtypst** is a Markdown-to-PDF converter built on Typst and `@preview/cmarker`. It is a Go CLI that generates a thin driver `.typ` file which uses cmarker to parse the Markdown at Typst compile time, applies a parameterized template, and compiles to PDF.

**Core workflow:**
```
Markdown (.md) → [mdtypst generates .<stem>.mdtypst.typ driver] → [typst compile/watch] → PDF
```

No intermediate conversion tool is involved. The Markdown is read directly by Typst via cmarker's `render-with-metadata` call in the generated driver, using `sys.inputs.at("mdfile")` to receive the filename.

## Key Commands

### Compile
```bash
mdtypst compile document.md              # Generate driver only (.<stem>.mdtypst.typ)
mdtypst compile document.md output.pdf   # Generate driver and compile to PDF
mdtypst compile document.md output.pdf -t ./custom.typ   # Custom template
```

### Watch
```bash
mdtypst watch document.md output.pdf           # Generate driver, run typst watch
mdtypst watch document.md output.pdf -- --open # Pass flags through to typst
```

### Preview
```bash
mdtypst preview document.md            # Generate driver, run tinymist preview (browser)
mdtypst preview document.md -- --open  # Pass flags through to tinymist
```
Requires `tinymist` in PATH. Re-renders on every save of the `.md`.

`mdtypst preview document.md --body-file gen/body.typ` (opt-in, for click-to-source): the
driver imports the body from that file instead of `eval`-ing it, and mdtypst regenerates the
file whenever the `.md` changes (`internal/previewbody`). See "Preview body-file mode" below.

### Init and Check
```bash
mdtypst init report.md    # Scaffold a starter document + its driver (interactive on TTY)
mdtypst check             # Report bundled-template-package state + font preflight
mdtypst check -t ./x.typ  # ...for that template's own chains instead
```

### Testing
```bash
go test ./...         # Full test suite (all packages)
go build ./...        # Verify the binary builds
```

## Architecture

### Go Package Map

```
main.go                       # Entry point: pkgcache.Ensure(), fang.Execute()
cmd/
  root.go                     # NewRoot() — builds Cobra command tree
  compile.go                  # compile subcommand
  watch.go                    # watch subcommand
  preview.go                  # preview subcommand (tinymist live browser preview)
  init.go                     # init subcommand (Huh interactive form on TTY)
  check.go                    # check subcommand (template-package state + per-role font table for -t's template)
  fontgate.go                 # --strict-fonts / --require-font gates; pendingOutput (scratch-then-rename)
  resolve.go                  # resolveTemplate() — priority: flag > frontmatter > config > default
internal/
  config/        config.go    # Read ~/.config/mdtypst/config.toml → template key
  frontmatter/   frontmatter.go  # Parse YAML frontmatter → template key
  templateref/   templateref.go  # Ref{Import, Root}, Resolve(), Version constant
  driver/        driver.go    # Render(), Path(), Write() — generate the .typ driver
  pkgcache/      pkgcache.go  # Ensure()/Inspect() — install or refresh the embedded template in Typst local packages
  typstcli/      typstcli.go  # CompileArgs/WatchArgs/PreviewArgs/Compile/Watch/Preview/Fonts/Available/TinymistAvailable
                 filter.go    # captures typst's per-family "unknown font family" warnings so Compile can return them
  fonts/         fonts.go     # Missing/Table/Warn — role preflight; SubstitutionNote/RequireUnresolved — what the compile reported
  scaffold/      scaffold.go  # Data/Default/Markdown/Write — mdtypst init scaffold
  ui/            ui.go        # OK/Err/Info/Check/Cross/HuhTheme/FangColorScheme — shared styles
templates/                    # Embedded template package (go:embed)
  typst.toml
  mdtypst.typ
  template.typ
  lib.typ
```

### Driver / sys.inputs Model

`driver.Write(mdPath, importPath)` generates `.<stem>.mdtypst.typ` beside the `.md`. The driver reads the Markdown file via `sys.inputs.at("mdfile", default: "<basename>")`, where `mdfile` is passed on the typst command line as `--input mdfile=<basename>`. This means:

1. Typst's dependency tracker sees the `read(...)` call and recompiles automatically when the `.md` changes during `typst watch`.
2. The `.md` basename is all that is needed because the driver always sits beside the `.md`.
3. The embedded `default:` (the basename, escaped for a Typst string literal) makes the driver self-contained: it also compiles without any `--input` flag — plain `typst compile`, `tinymist preview`, and editor-integrated tinymist previews all work on it directly. An explicit `--input mdfile=...` overrides the default.

The typst invocations use:
```bash
# Compile:
typst compile --root <md-dir> --input mdfile=<stem>.md --diagnostic-format short .<stem>.mdtypst.typ output.pdf

# Watch:
typst watch --root <md-dir> --input mdfile=<stem>.md .<stem>.mdtypst.typ [output.pdf] [passthrough...]

# Preview (tinymist, not typst):
tinymist preview --root <md-dir> --input mdfile=<stem>.md .<stem>.mdtypst.typ [passthrough...]
```

### --root and Asset Paths

mdtypst sets `--root` to the document directory (or the common ancestor of the document directory and a local template file). Assets referenced in your document (images, bibliography files, logos) **must live at or below** the document directory. Files above the root are not accessible to Typst.

For the default bundled template (`@local/mdtypst`), package notation means Typst resolves it from its own package cache rather than a filesystem path, so `--root` stays at the document directory.

### Template Resolution

`cmd/resolve.go` implements the priority chain:

1. `-t/--template` flag (command-line)
2. `template:` key in YAML frontmatter (`internal/frontmatter`)
3. `template` key in `~/.config/mdtypst/config.toml` (`internal/config`)
4. Empty string → `templateref.Resolve("", mdDir)` → `@local/mdtypst:<Version>`

`templateref.Resolve(spec, mdDir)` returns a `Ref{Import, Root}`:
- **Empty spec**: `Ref{Import: "@local/mdtypst:<Version>", Root: mdDir}`
- **@-prefixed spec**: `Ref{Import: spec, Root: mdDir}` (Typst resolves packages from its cache)
- **Local file path**: Import is a relative path from the driver's directory; Root is `commonAncestor(mdDir, templateDir)`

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
since it never invokes typst. Leaving a form field empty keeps the declared
default rather than blanking it — the only way to force a blank value for a
variable that has a `default:` is `--var name=`.

`{{today}}` is reserved and always available (e.g. `July 20, 2026`) in any
document that declares at least one `vars:` entry, unless that document itself
declares or overrides `today`. A document with no `vars:` block at all has
opted out of templating entirely, so `{{today}}` there is left untouched — an
explicit `--var today=...` still overrides it regardless.

`{{today-iso}}` is a second reserved variable, rendered in ISO 8601 form (e.g.
`2026-07-21`) instead of `{{today}}`'s `July 20, 2026`. It follows exactly the
same rules as `{{today}}` (injected only when `vars:` declares at least one
entry, only when not itself declared/overridden by the document, always a
legal `--var name`, never reported as undeclared). Prefer `{{today-iso}}` over
`{{today}}` for output-path prefixes specifically: `{{today}}` slugs to
`July-21-2026`, which does not sort chronologically in a file listing
(`April-*` sorts before `July-*`); `{{today-iso}}` slugs to `2026-07-21`,
which does.

A `vars:` entry may set `required: true` (also accepts `"true"`, `yes`, `on`,
and their `false`/`no`/`off` counterparts, case-insensitively; anything else is
a compile-time error naming the offending variable). A required variable must
resolve to a non-empty value — from a non-empty `default:`, a non-empty
`--var name=value`, or a non-empty interactive answer — or `compile`/`watch`/
`preview` fail with `missing required variable(s): <name>[, <name>...]` before
invoking typst, so no PDF is produced. On a TTY, the form refuses to submit a
blank answer for a required field that has no default (Huh's per-field
`Validate`, naming the field's prompt); a blank answer is still accepted when
a non-empty `default:` is set, since blank there keeps the default rather than
forcing an empty value. An explicit `--var name=` (an empty override) on a
required variable is always an error, in both interactive and non-interactive
runs — the author asked for it to be required, so an explicitly blank
override does not get to bypass that.

Values reach Typst as `--input var:<name>=<value>` and are substituted by the
generated driver, so **no case data is written to disk** — only the PDF. Note
that `--var` values do land in shell history; the interactive form is the
private path.

Substitution rules:

- **One regex pass.** A value containing `{{other}}` is inserted literally and
  never re-expanded, so flag order cannot change the output.
- **Body values are literal text.** Markdown metacharacters are escaped, so
  `Smith *v.* Jones` renders with visible asterisks.
- **Frontmatter placeholders must be DOUBLE-quoted** — `title: "{{case}}"`,
  never bare `title: {{case}}` and never single-quoted `title: '{{case}}'`.
  Values are escaped for a YAML double-quoted scalar, which is what makes a
  caption like `In re: Estate` safe; the same escaping is wrong inside a
  single-quoted scalar (see Known limitations).
- **A blank value** renders an underline rule in the body (fill it in by hand)
  and an empty string in frontmatter.
- **An undeclared `{{foo}}`** is left in the document untouched, with a warning.
- **A declared variable never referenced anywhere in the document** triggers a
  "declared but never used" warning — but "used" is not limited to a
  `{{name}}` placeholder. A document may consume a value another way, e.g.
  reading `sys.inputs` directly inside a raw-typst block, so a variable also
  counts as used when its bare name appears anywhere in the document body as
  a whole word (matched at `\b` word boundaries, so a variable named `rate`
  is not falsely "used" merely because the word `corporate` appears
  somewhere). This is a heuristic substring/word-boundary scan, not a Typst
  parser, and it deliberately excludes the frontmatter's own `vars:`
  declaration block from the scan — otherwise every variable's name would
  trivially match its own `- name: ...` line and the warning would never
  fire.

Known limitations:

- **Placeholders inside code spans and fenced code blocks are not supported.**
  Substitution happens before Markdown is parsed, so a value there is still
  Markdown-escaped and its backslashes become visible: `C:\Users\a*b` renders
  inside a fence as `C:\\Users\\a\*b`.
- **`|` and `&` are not escaped.** A value containing `|` inside a table row
  will split the cell; a value containing `&amp;` decodes to `&`.
- **List markers are not escaped.** A value beginning `- ` or `1. ` at the
  start of a line is consumed as a Markdown bullet or numbered-list item
  rather than rendered as literal text — same class of gap as `|` and `&`.
- **Single-quoted frontmatter scalars are not escaped correctly.** `yaml-escape`
  is correct only inside a DOUBLE-quoted YAML scalar; in a single-quoted
  scalar (`title: '{{case}}'`) the backslashes it introduces are literal text,
  not escapes, so a value containing a `"` or `\` renders corrupted with no
  error. `mdtypst` warns on plain scalars, single-quoted sequence entries
  (`- '...{{case}}...'`), and single-quoted scalars nested in a same-line flow
  mapping (`letterhead: { name: '...{{case}}...' }`), but it is a heuristic
  line scan, not a YAML parser: it does not detect folded or multi-line
  single-quoted scalars, and it does not block the compile — use double
  quotes.
- **A document that opens with a thematic break** (`---` followed by a blank
  line) is correctly treated as having no frontmatter. Real frontmatter always
  has a key on the line immediately after the opening fence.

#### Output-Path Placeholders

`compile` and `watch` also accept `{{name}}` placeholders in the output path
itself (`preview` has no output path, so this does not apply there):

```bash
mdtypst compile engagement-letter.md "~/Desktop/{{today-iso}}-{{case}}.pdf"
#   prompts: Re: (case caption) > In re: Estate of O'Doe, No. 00CV-0000
#   writes:  ~/Desktop/2026-07-21-In-re-Estate-of-ODoe-No-00CV-0000.pdf
```

`{{today-iso}}` is recommended over `{{today}}` for this specific purpose — an
ISO-prefixed filename sorts chronologically; a `{{today}}`-prefixed one does
not (see the `{{today-iso}}` note above).

This exists so a value collected only through the interactive form (never
passed as `--var`, which lands in shell history) can still name the output
file. Order of operations: the `.pdf` extension is checked FIRST against the
raw output-path argument, before the template is resolved, the driver is
written, or variables are collected — so an obviously-wrong extension
(`out.txt`) fails instantly instead of only after the interactive
variable-collection form. Only then are variables collected (prompting on a
TTY) and the output path built from those values, followed by a second,
redundant extension check against the final, substituted path — so
`out/{{case}}.pdf` is accepted (it does end in `.pdf`) while a bad final
extension is still rejected. The two checks always agree because `Slug`
never introduces a `.` or `/` into a substituted value, so the position of
the last `.` in the template is invariant under substitution. A leading `~`
in the output path is expanded by mdtypst itself (`templateref.ExpandHome`),
since quoting the whole path to protect the `{{`/`}}` from the shell also
prevents the shell's own `~` expansion.

Each substituted value is **slugged** before being spliced into the path
(`internal/vars.Slug`), which is a stricter, filesystem-safety-oriented
transform than the body/frontmatter substitution rules above:

- Every character that is not ASCII alphanumeric, a space, a hyphen, or an
  underscore is removed. This drops `'`, `,`, `:`, `.`, `/`, and `\` — so a
  value cannot introduce a path separator or a `..`/`.` traversal segment; a
  case caption of `../../etc/passwd` slugs to `etcpasswd`, not a directory
  escape.
- Runs of whitespace become a single hyphen.
- Runs of hyphens collapse to one, and leading/trailing hyphens are trimmed.
- **Case is preserved** — this is not a lowercasing slugify.
- Non-ASCII letters (`é`, `日本`, …) are removed rather than transliterated.

Worked example: `In re: Estate of O'Doe, No. 00CV-0000` becomes
`In-re-Estate-of-ODoe-No-00CV-0000`.

Two error cases are deliberately stricter here than in-document substitution:

- **An undeclared `{{foo}}` in the output path is always an error** (naming
  it and listing the declared names), unlike in the document body where it is
  left literal with a warning — a literal `{{foo}}` surviving into a filename
  is never intentional.
- **A value that is empty, or that slugs to empty** (e.g. `...`, which
  contains no character `Slug` keeps), fails the command with
  `cannot build output path: variable "case" is empty` rather than silently
  truncating the filename.

`{{today}}` and `{{today-iso}}` work in the output path exactly like any
other variable, subject to the same existing rule that governs them
everywhere else: each is only injected when the document declares at least
one `vars:` entry.

### First-Run Package Install

`main.go` calls `pkgcache.Ensure()` before any subcommand runs. It installs the files from `templates/` (embedded via `go:embed`) when the package is missing, and **refreshes them when the installed copy does not match the bundle byte for byte**. The target directory is:

```
# Linux ($XDG_DATA_HOME if set, else ~/.local/share):
~/.local/share/typst/packages/local/mdtypst/<templateref.Version>/
# macOS (Typst ignores XDG paths on macOS):
~/Library/Application Support/typst/packages/local/mdtypst/<templateref.Version>/
```

If `TYPST_PACKAGE_PATH` is set, it overrides the default on every platform (`$TYPST_PACKAGE_PATH/local/mdtypst/<version>/`), matching the typst CLI's own handling of that variable; tests use it to isolate the package directory.

The installed files are: `typst.toml`, `mdtypst.typ`, `template.typ`, `lib.typ`. Each is written through a sibling temp file and a rename, so a refresh never truncates a file a running `typst watch` is reading, and never writes through a symlink left in that directory. `typst.toml` is written last: a FIRST install interrupted partway therefore reads as missing, and a refresh interrupted partway reads as stale — either way the next run repairs it.

**The presence of the version directory is deliberately not the test.** Keying on it means the template refreshes only when someone remembers to bump the package version, and that discipline failed once already: `appendix()`'s keyword was renamed `subtitle` → `title` under an unchanged `0.1.0`, so upgrading the binary kept a template it could no longer compile against, with an error (`unexpected argument: title`) that names the generated driver and neither the template nor the version. `Ensure` now compares content.

API surface (`internal/pkgcache`):

- `Ensure() (Result, error)` — install or refresh; `Result.Wrote` says whether it actually wrote, so "installed" and "found current" are distinguishable. `main.go` prints `Result.Summary()` on stderr when it wrote, and stays quiet when it did not.
- `Inspect() (Result, error)` — the same determination with no writes; used by `mdtypst check`.
- `Result.State` is `StateCurrent` / `StateMissing` / `StateStale`.
- `Digest() (string, error)` — SHA-256 over the bundled package's names, lengths, and bytes in a fixed order.
- `Dir() string` — the version directory.

Two limits, both deliberate: the installed package is a managed mirror, so **hand edits to installed files are reverted on the next run** (customize by copying, per TEMPLATE_GUIDE.md); and files in that directory the bundle does not carry are left alone — the refresh replaces what it ships and deletes nothing else.

`pkgcache.TestVersionDrift` asserts that `typst.toml`'s `version` field matches `templateref.Version`. When bumping the version, update `templateref.Version` in `internal/templateref/templateref.go`.

### Bundled Template Package

`templates/` contains the embedded Typst package. Key files:

- **`template.typ`** — The parameterized show function. Must export `#let template(<named-params>, ..rest, body)`.
- **`lib.typ`** — Shared constants, font stacks, colors, helper functions (`signature-block`, `appendix`).
  The four `#let <role>-font = (…)` bindings here are what `internal/fonts` parses; they are the
  single declaration of the chains, and nothing in Go carries a second copy of them.
- **`mdtypst.typ`** — Package entrypoint; re-exports `template`, `signature-block`, `appendix`.
- **`typst.toml`** — Package manifest; version must match `templateref.Version`.

## Configuration

### Config File: `~/.config/mdtypst/config.toml`

```toml
# Default template (path or @package notation)
template = "~/templates/default.typ"
# OR
# template = "@local/mypackage:1.0.0"
```

### Markdown Frontmatter Schema

YAML frontmatter, **kebab-case** keys:

| Key | Type | Meaning |
|-----|------|---------|
| `template` | string | Path or `@pkg/...` to a custom template. Resolved by the CLI, not passed to the template. Omit → bundled default. |
| `title` | string | Document title (cover page + PDF metadata) |
| `author` | string / list | Author(s) (cover page + PDF metadata) |
| `date` | string | Report date |
| `show-cover` | bool | Show cover page (+ running header). Off → plain article. |
| `show-toc` | bool | Show table of contents |
| `toc-depth` | int / none | TOC depth |
| `confidentiality` | string / false | Footer notice text. Omitted or `false` → no footer |
| `letterhead` | map | `{ name, contact, address, logo, logo-width }` → cover-page letterhead column. `logo-width`: Typst length or percentage, default `100%`, applied by the driver (`logo-width()` in `lib.typ`) |
| `bibliography` | path | `.bib` file → `#bibliography(style: "chicago-notes")` |
| `signature` | map | `{ name, credentials: [...], closing, signature-space }` → appended signature block. `closing` defaults to `Sincerely,` |
| `appendix` | path | Text file → appended as an appendix |
| `show-author` | bool | Show the Author row on the cover. Default `true`. `false` hides it while `author` still sets PDF metadata and the running header |
| `section-page-breaks` | bool | Start every level-1 heading on a new page. Default `false`. Butterick recommends it for long documents; wrong for letters |
| `appendix-title` | string | Heading for the appendix. Default `Appendix` |
| `appendix-font` | string / list | Family, or fallback list, for the appendix file list. Default: the bundled `mono-font` chain |
| `fonts` | map | Per-document typefaces, by role: `body`, `heading`, `title`, `mono`. Each is a family or a list of families, put in front of the template's own chain (which stays as the fallback). Any other role is an error. The appendix file list follows `appendix-font`, not `fonts.mono` |
| `vars` | list | Fillable template variables. Each entry: `name` (required, `[A-Za-z0-9_-]+`), `prompt` (form label, defaults to `name`), `default` (pre-filled value), `required` (bool, default `false` — must resolve to a non-empty value). Consumed by the CLI, never passed to the template. |

Unknown keys are absorbed by the template's `..rest` sink and ignored.

## File Structure

```
mdtypst/
├── main.go              # Entry point
├── go.mod / go.sum      # Go module
├── cmd/                 # Cobra subcommands + resolveTemplate
├── internal/
│   ├── config/          # Config file reader
│   ├── driver/          # Driver file generator
│   ├── fonts/           # Font preflight
│   ├── frontmatter/     # YAML frontmatter parser (template key only)
│   ├── pkgcache/        # @local/mdtypst package installer
│   ├── scaffold/        # mdtypst init scaffold
│   ├── templateref/     # Template spec resolver (Ref, Version)
│   ├── typstcli/        # typst command wrappers
│   └── ui/              # Shared Lip Gloss / Huh / Fang styles
├── templates/           # Embedded Typst package (go:embed)
│   ├── typst.toml
│   ├── mdtypst.typ
│   ├── template.typ
│   └── lib.typ
├── examples/            # Example documents
├── docs/                # Specs and plans
├── config.toml.example  # Example configuration file
├── TEMPLATE_GUIDE.md    # Template customization guide
└── CLAUDE.md            # This file
```

## Dependencies

**Go module** (`github.com/phren0logy/mdtypst`):
- `charm.land/fang/v2` — CLI framework (help, version, completions, man pages, error rendering)
- `charm.land/huh/v2` — Interactive TUI forms (`mdtypst init`)
- `charm.land/lipgloss/v2` — Terminal styling
- `github.com/spf13/cobra` — Command/flag parsing

**Runtime (must be in PATH):**
- `typst` (targets 0.15, tested on 0.14+) — compilation and watch
- `tinymist` (optional) — required only for `mdtypst preview`

**Auto-fetched by typst on first compile:**
- `@preview/cmarker:0.1.8` — CommonMark Markdown parser for Typst (requires internet on first use)

## Build and Release

### Local build

```bash
go build ./...          # Build binary
go test ./...           # Run all tests
```

### Release (GoReleaser)

Releases are cut by pushing a `v*` tag. The GitHub Actions workflow runs `goreleaser release`:

- Builds binaries for macOS (universal amd64+arm64) and Linux (amd64, arm64) — Windows is not currently supported
- Publishes to the `phren0logy/homebrew-tap` Homebrew cask
- Publishes to the AUR as `mdtypst-bin`
- Embeds `version` via `-ldflags "-X main.version={{ .Version }}"`
- Shell completions are available at runtime via `mdtypst completion <bash|zsh|fish>` (Fang-provided); wiring them into the cask/AUR package is a release follow-up

Required secrets: `GITHUB_TOKEN`, `AUR_KEY`.

### Version bump checklist

The bundled package's version is independent of the binary's release tag. Bump it whenever `templates/` changes in a way a document or a custom template can observe — a renamed or removed parameter is a major/minor bump, not a patch. Installs no longer depend on the bump (content comparison catches the change either way), but anyone still running an older mdtypst does.

1. Update `templateref.Version` in `internal/templateref/templateref.go`
2. Update `version` field in `templates/typst.toml` to match
3. `go test ./...` — `TestVersionDrift` asserts they match
4. Tag: `git tag v<new-version> && git push --tags`

## Development Notes

### When Modifying Templates

1. Templates must export `#let template(<named-params>, ..rest, body)` — the `..rest` sink is required
2. All named params must have defaults (so documents that omit them still compile)
3. Kebab-case parameter names match YAML frontmatter keys exactly
4. File-path parameters (`bibliography`, `appendix`) are passed as strings; the driver resolves them
5. The template receives decoded YAML values (native Typst types), not raw strings
6. After changing `templates/`, run `go test ./internal/pkgcache/` to verify install integrity — and bump the package version if the change is observable from a document or a custom template (see Version bump checklist)

### When Modifying the CLI

1. Template resolution order matters — maintain priority: CLI > metadata > config > default
2. Subcommands (`compile`, `watch`, `preview`, `init`, `check`) are registered in `cmd/root.go`
3. Package notation `@namespace/package:version/file` is handled by `templateref.Resolve` — do not parse it in `cmd/`
4. Always expand `~` to `$HOME` for paths (handled in `templateref` via `expandTilde`)
5. Make relative paths relative to markdown file directory, not CWD (done in `cmd/resolve.go`)
6. `-t/--template` is consumed by the CLI; unknown flags after `--` pass to typst
7. The driver is always named `.<stem>.mdtypst.typ` (leading dot keeps it hidden and gitignored)
8. Font preflight (`fonts.Warn`) runs only on output-producing invocations (output path is present)
9. Font substitution is never swallowed. Typst warns per unresolvable family and still exits 0, so
   `typstcli.Compile` captures those lines and returns them in `CompileResult.UnresolvedFonts`;
   `compile` prints one deduplicated `fonts:` note. The stderr filter may only drop a line whose
   content it has preserved and re-emitted
10. **A chain that resolved to nothing and a chain whose fallback worked produce identical typst
    output** (MEASURED, 0.15.1). Never gate on the bare presence of unresolved families — that
    fires on every correct compile. The two answerable questions are `fonts.Missing` (did a ROLE
    resolve to nothing? bundled template only) behind `--strict-fonts`, and
    `fonts.RequireUnresolved` (was family X available? template-independent) behind
    `--require-font`. See `cmd/fontgate.go`
11. A font diagnostic that does not parse is recorded in `CompileResult.UnparsedFontDiagnostics`
    and makes **every** armed gate refuse, not just `--strict-fonts`. The recogniser is a
    positive string match on typst's wording, so it must fail closed when that wording changes
    — and `--require-font`, the gate custom-template users are sent to, reads the same list
13. **The role gate is the union of `fonts.Missing` and `fonts.UnsatisfiedRoles`, and both halves
    must be exact.** Missing reads `typst fonts` (wording-independent); UnsatisfiedRoles reads the
    parsed diagnostics (exact about what the compile did). `resolve` compares WHOLE family names —
    it used to substring-match, so "Equity A Caps" satisfied the chain entry "Equity A" while the
    PDF body rendered in typst's embedded face, and one noun rewording collapsed the union onto
    that hole (MEASURED)
14. **The roles come from the RESOLVED template, never from a table in `internal/fonts`.**
    `fonts.TemplateChains(ref, mdDir)` reads `#let <role>-font = (…)` out of the bundled package's
    embedded bytes, or out of a local `.typ` (following a sibling `lib.typ`), and warns rather than
    refusing for anything it cannot read. The predecessor was a hardcoded four-family table, which
    made `check` and `--strict-fonts` report on a template the user was not using — and could only
    come back clean, since a family the template never names is never looked for
15. **A gate with no wording-independent floor refuses an unmeasured typst series.** That is
    `--require-font`, and `--strict-fonts` against a template whose chains could not be read.
    Escape hatch: `--allow-unmeasured-typst`. Where the chains WERE read it only notes it,
    because Missing is underneath
12. A rejected PDF is never left at the caller's path: `compile` writes to a scratch file beside
    the destination (`cmd/fontgate.go`, `pendingOutput`) and renames only after the gates pass
16. **A user template that DEFINES `signature-block` or `appendix` has defined dead code**, because
    the driver imports both from `@local/mdtypst` whatever template is in play. `fonts.ShadowedHelpers`
    detects it and the preflight prints a note naming the frontmatter remedy (`signature.closing:`,
    `appendix-title:`). Silent otherwise — and `..rest` hides a dropped named parameter the same way,
    which is the same class and is NOT detected
17. **The bundled fonts are embedded and installed, not merely committed.** `internal/fontcache`
    writes them to `pkgcache.DataDir()/mdtypst/fonts` on startup and `typstcli` passes
    `--font-path` on compile, watch, preview AND `typst fonts`. Before this, two of four roles in
    the DEFAULT template resolved to nothing while the files sat in the binary. A `--font-path` flag
    REPLACES `TYPST_FONT_PATHS` in typst, so `typstcli.FontPathArgs` forwards every directory in that
    variable as its own flag, ahead of the bundled one (`TestAFontOnTypstFontPathsReachesTheCompile`)

### Testing Checklist

- [ ] Default template (no template specified) → installs `@local/mdtypst` and uses it
- [ ] Path template (`./template.typ`, `~/template.typ`, absolute path)
- [ ] Package template (`@local/package:1.0.0`, with/without version)
- [ ] Template from command-line flag
- [ ] Template from markdown metadata
- [ ] Template from config file
- [ ] `compile` without output (generates driver only)
- [ ] `compile` with output (generates driver and PDF)
- [ ] `watch` (generates driver, runs `typst watch`)
- [ ] `preview` (generates driver, runs `tinymist preview`; clear error when tinymist is missing)
- [ ] Driver compiles standalone without `--input` (basename `default:` in `sys.inputs.at`)
- [ ] `init` on TTY (interactive form) and non-TTY (uses defaults / `--no-input`); writes the driver beside the scaffold
- [ ] The bundled fonts are installed on startup and `--font-path` reaches every typst invocation
      (`TestABundledFontIsVisibleToTypst`, `TestFontPathReachesEveryInvocation`)
- [ ] A template defining `signature-block`/`appendix` is warned about, not silently ignored
- [ ] `check` (template-package state + font preflight table, exit 0 = all present, exit 1 = missing/stale package or missing fonts; note `main` refreshes the package before any subcommand, so a stale verdict here means the refresh could not be applied — e.g. an unwritable package directory)
- [ ] Pass-through flags to typst (`-- --open`)
- [ ] Non-.pdf output rejected with clear error
- [ ] Error handling (missing files, invalid subcommands)
- [ ] Driver never clobbers a hand-written `.typ` of the same stem
- [ ] `TestVersionDrift` — `templateref.Version` matches `typst.toml`
- [ ] A stale installed package (right version directory, different content) is refreshed, and a second run is a no-op

### Common Issues

**cmarker not found:**
- On first use, typst fetches `@preview/cmarker:0.1.8` automatically (requires internet access)
- If offline, pre-fetch: run `mdtypst compile` on any document once with internet access

**Template not found:**
- Check package installation: `ls ~/.local/share/typst/packages/local/mdtypst/` (Linux) or `ls ~/Library/Application\ Support/typst/packages/local/mdtypst/` (macOS)
- Verify path is relative to markdown file, not CWD
- For custom packages, ensure the version directory exists

**Font warnings:**
- `compile` prints `fonts: typst did not find ...` whenever typst failed to resolve a
  requested family. It is expected and harmless when it names only the Windows/macOS fallbacks;
  it is serious when it names a chain's PREFERRED face
- Run `mdtypst check` to see which *roles* are affected, and `mdtypst check -t <template>` for a
  template other than the bundled one
- The one family the bundled template needs that no OS installs is Source Sans 3. It is EMBEDDED in
  the binary (`fonts/`, OFL 1.1), written out by `internal/fontcache` on startup, and passed to
  every typst invocation as `--font-path`. **`typstcli.Fonts()` must carry the same flag as
  `CompileArgs`** — they are the preflight's and the compile's view of the same question, and a
  disagreement produces a wrong verdict about a correct document, or the reverse
- Documents compile fine with fallbacks — and a missing font NEVER fails a compile
  (`TestAMissingFontWarnsAndNeverFailsACompile`); the refusal is opt-in, via the two gates below
- `--strict-fonts` fails when a ROLE resolved to nothing, or when a font diagnostic could not be
  read; `--require-font NAME` fails when that exact family was unavailable. Neither fires merely
  because a fallback entry was missing, which is the normal case on every machine

**Preview not working:**
- `mdtypst preview` requires `tinymist` in PATH (`brew install tinymist` / `pacman -S tinymist`)
- For editor-integrated previews (Zed background preview, VS Code Tinymist), open the `.<stem>.mdtypst.typ` driver file to target it — the driver compiles without `--input` because the markdown basename is embedded as the `sys.inputs` default
- Preview re-renders on save of the `.md`; click-to-jump maps to cmarker's `lib.typ`, not the Markdown (cmarker renders with `eval`) — unless `--body-file` is used

**Watch mode not updating:**
- Verify `typst` is installed and in PATH
- The `.md` must be in the same directory as the driver (always true — mdtypst places them together)

**Asset not found (image, bib, logo):**
- Asset paths must be relative to the `.md` file
- Assets must live at or below the document directory (`--root` is set to that directory)

## Example Workflow

```bash
# Scaffold a new document
mdtypst init report.md

# Edit the document
$EDITOR report.md

# Compile to PDF
mdtypst compile report.md report.pdf

# Or watch and auto-compile (edit .md, PDF updates automatically)
mdtypst watch report.md report.pdf

# Check font availability
mdtypst check
```

## Technical Details

### Driver Generation

`driver.Write(mdPath, importPath)` writes `.<stem>.mdtypst.typ`:

```typst
// Generated by mdtypst — do not edit. Edit the .md instead.
#import "@preview/cmarker:0.1.8"
#import "<importPath>": template as doc
#import "@local/mdtypst:<version>": signature-block, appendix

#let (meta, body) = cmarker.render-with-metadata(
  read(sys.inputs.at("mdfile", default: "<stem>.md")),
  metadata-block: "frontmatter-yaml",
  scope: (image: (src, ..args) => image(src, ..args)),
)

// letterhead.logo → image() conversion omitted for brevity

#show: doc.with(..meta)
#body

#if "signature" in meta { signature-block(..meta.at("signature")) }
#if "appendix" in meta {
  appendix(
    read(meta.at("appendix")),
    source: meta.at("appendix"),
    ..if "appendix-title" in meta { (title: meta.at("appendix-title")) } else { (:) },
  )
}
#if "bibliography" in meta {
  bibliography(meta.at("bibliography"), style: "chicago-notes", title: none, full: false)
}
```

### Preview Body-File Mode

`preview --body-file <path.typ>` exists so a click in tinymist's preview resolves to a real file.
`eval` gives every element it creates one span (SOURCE: typst v0.15.1, `foundations/mod.rs`,
`SpanMode::Uniform`), so in the default driver every click resolves to cmarker's `lib.typ`.

- **Generation.** `driver.GeneratorSource()` is the driver's own `{{var}}`/frontmatter machinery
  plus `render-with-metadata(..., show-source: true)`, emitting the generated Typst in a
  `<mdtypst-body-source>` metadata element. `typstcli.BodySource` runs it with
  `typst eval --in -` (stdin; `mdfile` is root-absolute because a stdin document resolves
  `read()` against `--root`) and `driver.WriteBody` writes it atomically (temp + rename).
- **Why a function, not a bare `#include`.** cmarker evaluates its generated Typst with two
  names of its own in scope, `html` and `rule` (SOURCE: cmarker 0.1.8 `lib.typ`), which an
  included file cannot see (`unknown variable: html`, MEASURED). So the body file is
  `#let mdtypst-body(html: none, rule: none, image: none) = [<generated>]`, and the driver
  captures cmarker's `html`/`rule` with a raw-typst probe evaluated by cmarker and passes them,
  plus its own `image` closure so image paths still resolve against the driver.
- **Parity.** `TestBodyFileRenderMatchesEval` compiles each construct both ways and requires
  byte-identical SVG pages.
- **Refresh.** `previewbody.Watch` polls the `.md` (200 ms) and regenerates on any change; a
  failed regeneration keeps the previous body file and says so on stderr.
- The default driver is unchanged byte for byte when the flag is absent.

### Typst Invocation

```bash
# Compile:
typst compile --root <md-dir> --input mdfile=<stem>.md \
  --diagnostic-format short .<stem>.mdtypst.typ output.pdf

# Watch:
typst watch --root <md-dir> --input mdfile=<stem>.md \
  .<stem>.mdtypst.typ [output.pdf] [extra-args...]
```

`--diagnostic-format short` gives compact error output on compile. Watch mode omits it because typst's watch error display handles formatting differently.

### Typst Package Resolution

Custom templates specified as `@namespace/package:version` are resolved by Typst from its local package cache using the standard Typst package notation. The version is mandatory and there is no `/file.typ` subpath — Typst uses the entrypoint declared in the package's `typst.toml`:

```
~/.local/share/typst/packages/<namespace>/<package>/<version>/
```

A custom package template must export `template` from its entrypoint. Helper functions (`signature-block`, `appendix`) are always supplied by the bundled `@local/mdtypst` package — custom packages need not export them.
