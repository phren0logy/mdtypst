# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**mdtypst** is a Markdown-to-PDF converter built on Typst and `@preview/cmarker`. It generates a thin driver `.typ` file that uses cmarker to parse the Markdown at Typst compile time, applies a parameterized template, and compiles to PDF.

**Core workflow:**
```
Markdown (.md) → [mdtypst generates .<stem>.mdtypst.typ driver] → [typst compile/watch] → PDF
```

No intermediate conversion tool is involved. The Markdown is read directly by Typst via cmarker's `render-with-metadata` call in the generated driver.

## Key Commands

### Compile
```bash
./mdtypst compile document.md              # Generate driver only (.<stem>.mdtypst.typ)
./mdtypst compile document.md output.pdf   # Generate driver and compile to PDF
./mdtypst compile document.md output.pdf -t ./custom.typ   # Custom template
```

### Watch
```bash
./mdtypst watch document.md output.pdf           # Generate driver, run typst watch
./mdtypst watch document.md output.pdf -- --open # Pass flags through to typst
```

### Init and Check
```bash
./mdtypst init report.md    # Scaffold a starter document
./mdtypst check             # Report whether template fonts are installed
```

### Testing
```bash
# Run all unit tests
for t in test/test_*.sh; do echo "== $t"; bash "$t" || exit 1; done

# Run smoke test (compiles the full example to a real PDF)
bash test/smoke.sh
```

## Architecture

### Main Script: `mdtypst`

The `mdtypst` bash script is the single entry point. It orchestrates the pipeline:

**Key functions:**
- `extract_template_from_metadata()` — Reads YAML frontmatter to find `template:` field (needed before driver generation)
- `read_config()` — Reads `~/.config/mdtypst/config.toml` for the default template setting
- `resolve_template()` — Handles three template specification formats:
  1. **Package notation**: `@namespace/package:version/file.typ` (resolves to `~/.local/share/typst/packages/`)
  2. **Path notation**: `./file.typ`, `~/file.typ`, `/abs/path/file.typ` (expands relative to markdown file)
  3. **Default**: Uses `templates/template.typ` bundled alongside the script
- `generate_driver()` — Writes the `.typ` driver file beside the `.md` (named `.<stem>.mdtypst.typ`)
- `_missing_fonts()` / `font_warn()` / `check_fonts()` — Font preflight using `typst fonts`
- `do_compile()` — Generates driver then calls `typst compile --root /`
- `do_watch()` — Generates driver then `exec typst watch --root /` (single process)
- `init_doc()` — Copies `templates/starter.md` to the requested path
- `check_fonts()` — Driver for `mdtypst check` subcommand

**Template resolution priority** (highest to lowest):
1. Command-line flag: `-t/--template <value>`
2. Markdown metadata: `template: <value>` in YAML frontmatter
3. Config file: `~/.config/mdtypst/config.toml`
4. Bundled default: `templates/template.typ`

### Driver File

`generate_driver` writes `.<stem>.mdtypst.typ` beside the `.md`. It never overwrites a hand-written `<stem>.typ` (the driver name always starts with a dot). The driver:

1. Imports cmarker (`@preview/cmarker:0.1.8`) — auto-fetched on first use
2. Imports the resolved template and `templates/lib.typ` by absolute path
3. Calls `cmarker.render-with-metadata(read("<stem>.md"), ...)` — reads the `.md` by basename so the path is relative to the driver's own location (same directory)
4. Calls `#show: doc.with(..meta)` to apply the template with frontmatter as named args
5. Emits `signature-block`, `appendix`, and `bibliography` if those frontmatter keys are present

Because the driver references the `.md` by basename, `typst watch` tracks the `read()` dependency automatically. When you save the `.md`, Typst recompiles without any shell-level file watcher.

### Watch Mode

Watch mode is a single `typst watch --root / <driver> [output.pdf]` process. There is no separate Markdown-watching loop. Typst's dependency tracking on the `read("<stem>.md")` call in the driver handles live recompilation.

Pass `-- <args>` to forward flags to typst (e.g., `-- --open` to open the PDF in a viewer).

### `--root /` flag

Both `do_compile` and `do_watch` invoke typst with `--root /`. This is required because the driver file imports the bundled template by absolute path (e.g., `/home/user/.local/share/...` or the script's own directory). Typst's default root is the directory of the input file; since the driver sits beside the `.md` and the template may be elsewhere on the filesystem, `--root /` widens Typst's file-read sandbox to the whole filesystem.

**Trade-off:** `--root /` means Typst can import any file on the system from within a template or document. This is acceptable for a local CLI tool operating on your own files, but be aware of it when using untrusted third-party templates.

### Template System

Templates live in `templates/`:

- **`templates/template.typ`** — The parameterized show function. Must export `#let template(<named-params>, ..rest, body)`. The `..rest` sink absorbs unknown frontmatter keys silently.
- **`templates/lib.typ`** — Shared constants, font stacks, colors, and helper functions (`signature-block`, `appendix`).
- **`templates/starter.md`** — Used by `mdtypst init`.

**Font stacks** (primary / fallbacks):
- Body: Equity OT A → Georgia / Times New Roman
- Headings: Concourse OT 3 → Arial
- Monospace: Triplicate OT B → Courier New

Run `mdtypst check` to see which primary fonts are missing on the current system.

## Configuration

### Config File: `~/.config/mdtypst/config.toml`

```toml
# Default template (path or @package notation)
template = "~/templates/default.typ"
# OR
# template = "@local/mypackage/template.typ"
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
| `confidentiality` | string / false | Footer notice text; `false` disables it |
| `letterhead` | map | `{ name, contact, address, services: [...], logo }` → cover-page letterhead column |
| `bibliography` | path | `.bib` file → `#bibliography(style: "chicago-notes")` |
| `signature` | map | `{ name, credentials: [...] }` → appended signature block |
| `appendix` | path | Text file → appended as an appendix |

Unknown keys are absorbed by the template's `..rest` sink and ignored.

## File Structure

```
mdtypst/
├── mdtypst              # Main bash script (executable)
├── templates/
│   ├── template.typ     # Bundled default template (show-function)
│   ├── lib.typ          # Shared constants, fonts, helpers
│   └── starter.md       # Used by mdtypst init
├── examples/
│   └── report.md        # Example document (used by smoke test)
├── test/
│   ├── helpers.sh       # Assertion helpers for tests
│   ├── smoke.sh         # End-to-end compile test
│   ├── test_compile.sh
│   ├── test_watch.sh
│   ├── test_init.sh
│   ├── test_check.sh
│   ├── test_output.sh
│   └── test_docs.sh
├── config.toml.example  # Example configuration file
├── TEMPLATE_GUIDE.md    # Template customization guide
└── CLAUDE.md            # This file
```

## Dependencies

**Required:**
- `typst` (targets 0.15, tested on 0.14.2) — compilation and watch
- `bash` — script runtime

**Auto-fetched by typst on first use:**
- `@preview/cmarker:0.1.8` — CommonMark Markdown parser for Typst

**No other dependencies.** No separate file-watcher tool is needed; typst's built-in `read()` dependency tracking handles live recompilation.

## Development Notes

### When Modifying Templates

1. Templates must export `#let template(<named-params>, ..rest, body)` — the `..rest` sink is required
2. All named params must have defaults (so documents that omit them still compile)
3. Kebab-case parameter names match YAML frontmatter keys exactly
4. File-path parameters (`bibliography`, `appendix`) are passed as strings; the driver resolves them
5. The template receives decoded YAML values (native Typst types), not raw strings

### When Modifying the Script

1. Template resolution order matters — maintain priority: CLI > metadata > config > default
2. Subcommands (`compile`, `watch`, `init`, `check`) are required — validate first
3. Package notation regex: `^@([^/]+)/([^/:]+)(:([^/]+))?/(.+)$`
4. Always expand `~` to `$HOME` for paths
5. Make relative paths relative to markdown file directory, not CWD
6. `-t/--template` is consumed by the script; unknown flags after `--` pass to typst
7. The driver is always named `.<stem>.mdtypst.typ` (leading dot keeps it hidden and gitignored)
8. `do_watch` uses `exec` so the typst process replaces the shell (clean signal handling)

### Testing Checklist

- [ ] Default template (no template specified)
- [ ] Path template (`./template.typ`, `~/template.typ`, absolute path)
- [ ] Package template (`@local/package/template.typ`, with/without version)
- [ ] Template from command-line flag
- [ ] Template from markdown metadata
- [ ] Template from config file
- [ ] `compile` without output (generates driver only)
- [ ] `compile` with output (generates driver and PDF)
- [ ] `watch` (generates driver, exec's typst watch)
- [ ] `init` (copies starter.md, refuses to overwrite)
- [ ] `check` (font preflight, exit 0 = all present, exit 1 = missing)
- [ ] Pass-through flags to typst (`-- --open`)
- [ ] Non-.pdf output rejected with clear error
- [ ] Error handling (missing files, invalid packages, invalid subcommands)
- [ ] Driver never clobbers a hand-written `.typ` of the same stem

### Common Issues

**cmarker not found:**
- On first use, typst fetches `@preview/cmarker:0.1.8` automatically (requires internet access)
- If offline, pre-fetch: `typst compile` any driver once with internet, then cmarker is cached

**Template not found:**
- Check package installation: `ls ~/.local/share/typst/packages/`
- Verify path is relative to markdown file, not CWD
- For packages, ensure the version directory exists

**Font warnings:**
- Run `mdtypst check` to see which fonts are missing
- Install Equity OT A, Concourse OT 3, Triplicate OT B (Matthew Butterick's fonts) for full fidelity
- Documents compile fine with fallbacks (Georgia / Arial / Courier New)

**Watch mode not updating:**
- Verify `typst` is installed and in PATH
- The `.md` must be in the same directory as the driver (always true — mdtypst places them together)

## Example Workflow

```bash
# Scaffold a new document
./mdtypst init report.md

# Edit the document
$EDITOR report.md

# Compile to PDF
./mdtypst compile report.md report.pdf

# Or watch and auto-compile (edit .md, PDF updates automatically)
./mdtypst watch report.md report.pdf

# Check font availability
./mdtypst check
```

## Technical Details

### Driver Generation

`generate_driver <md_file> <template_path> <lib_path>` writes:

```typst
// Generated by mdtypst — do not edit. Edit <stem>.md instead.
#import "@preview/cmarker:0.1.8"
#import "<template_path>": template as doc
#import "<lib_path>": signature-block, appendix

#let (meta, body) = cmarker.render-with-metadata(
  read("<stem>.md"),
  metadata-block: "frontmatter-yaml",
  scope: (image: (src, ..args) => image(src, ..args)),
)

#show: doc.with(..meta)
#body

#if "signature" in meta { signature-block(..meta.at("signature")) }
#if "appendix" in meta { appendix(read(meta.at("appendix"))) }
#if "bibliography" in meta {
  bibliography(meta.at("bibliography"), style: "chicago-notes", title: none, full: false)
}
```

The template and lib paths are embedded as absolute paths so `--root /` lets typst resolve them regardless of where the driver sits.

### Typst Invocation

```bash
# Compile:
typst compile --root / .<stem>.mdtypst.typ output.pdf

# Watch:
typst watch --root / .<stem>.mdtypst.typ [output.pdf] [extra-args...]
```

`--root /` widens Typst's file-read sandbox to the whole filesystem, which is required for absolute-path imports of the bundled template.

### Typst Package Resolution

Custom templates specified as `@namespace/package/file.typ` are resolved locally:

```
~/.local/share/typst/packages/<namespace>/<package>/<version>/<file.typ>
```

When no version is specified, mdtypst finds the latest with: `ls -1 <package_dir> | sort -V | tail -n1`
