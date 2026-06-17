# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**mdtypst** is a Markdown-to-Typst converter that uses Pandoc as an intermediate step. It converts Markdown files to Typst format with template support, and provides watch mode with live PDF and HTML preview.

**Core workflow:**
```
Markdown (.md) → [Pandoc] → Typst (.typ) → [Typst compiler] → PDF/HTML
```

## Key Commands

### Compile Mode
```bash
./mdtypst compile document.md                    # Convert to .typ file only
./mdtypst compile document.md output.pdf         # Convert and compile to PDF
./mdtypst compile document.md output.html        # Convert and compile to HTML
```

### Watch Mode
```bash
./mdtypst watch document.md                      # Watch .md, convert to .typ
./mdtypst watch document.md output.pdf           # Watch and auto-compile to PDF
./mdtypst watch document.md output.pdf -- --open # Pass --open flag to typst
```

### With Templates
```bash
./mdtypst compile doc.md output.pdf -t ./custom.typ                  # Local template file
./mdtypst watch doc.md output.pdf -t @local/mypackage/template.typ   # Typst package template
./mdtypst compile doc.md output.pdf -t ~/templates/academic.typ      # Template from home dir
```

### Testing
```bash
# Test compile mode
./mdtypst compile example.md
./mdtypst compile example.md output.pdf

# Test watch mode
./mdtypst watch example.md output.pdf

# Test template resolution
./mdtypst compile example.md output.pdf -t ./template.typ
```

## Architecture

### Main Script: `mdtypst`

The `mdtypst` bash script is the single entry point. It orchestrates the entire conversion pipeline:

**Key functions:**
- `extract_template_from_metadata()` - Parses YAML frontmatter to find `template:` field
- `read_config()` - Reads `~/.config/mdtypst/config.toml` for default settings
- `resolve_template()` - Handles three template specification formats:
  1. **Package notation**: `@namespace/package:version/file.typ` (resolves to `~/.local/share/typst/packages/`)
  2. **Path notation**: `./file.typ`, `~/file.typ`, `/abs/path/file.typ` (expands relative to markdown file)
  3. **Default**: Uses bundled `template.typ` when empty
- `convert_md_to_typst()` - Calls Pandoc with appropriate template
- Watch mode uses either `inotifywait` (efficient) or polling (fallback)

**Template resolution priority** (highest to lowest):
1. Command-line flag: `--template <value>`
2. Markdown metadata: `template: <value>` in YAML frontmatter
3. Config file: `~/.config/mdtypst/config.toml`
4. Bundled default: `template.typ`

### Template System: `template.typ`

The default Typst template is a Pandoc-compatible template that:
- Defines a `conf()` function that accepts document parameters
- Uses Pandoc template variables (`$title$`, `$author$`, `$body$`, etc.)
- Provides helper definitions (`blockquote`, `horizontalrule`, `endnote`) that Pandoc's Typst output expects
- Applies styling via `#show` rules

**Important:** Template variable substitution happens in Pandoc, not in mdtypst. The template must use:
- `$if(var)$...$endif$` for conditionals
- `$for(var)$...$endfor$` for loops
- `$var$` for variable insertion
- **Kebab-case** for YAML variables (e.g., `section-numbering`, not `sectionnumbering`)

**Template structure:**
```typst
// 1. Define conf() function with parameters
#let conf(title: none, authors: none, ..., doc) = { ... }

// 2. Define helper functions that Pandoc expects
#let blockquote(body) = { ... }
#let horizontalrule = { ... }

// 3. Apply conf() with Pandoc variable substitution
#show: doc => conf(
  $if(title)$title: [$title$],$endif$
  ...
  doc,
)

// 4. Document body insertion point
$body$
```

### Watch Mode Implementation

Watch mode runs two parallel processes:
1. **Markdown file watcher** (mdtypst): Detects changes to `.md` file, triggers Pandoc conversion to `.typ`
2. **Typst watcher** (`typst watch`): Monitors `.typ` file and compiles to output format

**How it works:**
- mdtypst watches the markdown file (using inotifywait or polling)
- When `.md` changes, mdtypst converts it to `.typ`
- `typst watch` detects the `.typ` change and recompiles
- Typst handles all preview, live reload, and port management

**Process cleanup:** Traps INT/TERM signals to kill background typst watch process cleanly.

## Configuration

### Config File: `~/.config/mdtypst/config.toml`

Example:
```toml
# Default template (any format)
template = "@local/mypackage/template.typ"
# OR
template = "~/templates/default.typ"
```

### Markdown Frontmatter

Templates and Typst settings are specified in YAML frontmatter:
```yaml
---
title: "Document Title"
author:
  - name: "Author Name"
    affiliation: "Institution"
    email: "email@example.com"
date: "December 2025"
abstract: |
  Multi-line abstract
template: ./custom.typ        # Template specification
toc: true                     # Table of contents
section-numbering: "1."       # Section numbering
papersize: "us-letter"
fontsize: 12pt
mainfont: "Georgia"
columns: 1
---
```

**Critical:** Use kebab-case for all variable names (e.g., `section-numbering`, not `sectionnumbering`) to match Typst conventions.

## File Structure

```
mdtypst/
├── mdtypst              # Main bash script (executable)
├── template.typ         # Bundled default Pandoc template
├── example.md           # Example markdown document
├── config.toml.example  # Example configuration file
├── TEMPLATE_GUIDE.md    # Comprehensive template documentation
└── CLAUDE.md            # This file
```

## Dependencies

**Required:**
- `pandoc` - Markdown to Typst conversion
- `bash` - Script runtime

**Required for watch mode:**
- `typst` - Typst compilation to PDF/HTML
- `inotify-tools` (optional) - File watching (falls back to polling)

**System commands used:**
- `stat` - File modification time checking (polling mode)
- `realpath` or `readlink` - Path resolution
- Standard utilities: `ls`, `sort`, `cut`, `echo`, `grep`

## Development Notes

### When Modifying Templates

1. Templates must be Pandoc-compatible (use `$var$` syntax, not Typst variables)
2. Test with both simple and complex frontmatter
3. Verify `blockquote`, `horizontalrule`, and `endnote` functions are defined before `#show` rule
4. Use `#let conf(...)` pattern with all parameters having defaults
5. Remember that `$body$` is where Pandoc inserts converted content

### When Modifying the Script

1. Template resolution order matters - maintain priority: CLI > metadata > config > default
2. Subcommands (`compile`, `watch`) are required - validate first
3. Package notation regex: `^@([^/]+)/([^/:]+)(:([^/]+))?/(.+)$`
4. Always expand `~` to `$HOME` for paths
5. Make relative paths relative to markdown file directory, not CWD
6. Unknown flags should pass through to typst (except `-t/--template`)
7. Cleanup function must kill background typst watch process

### Testing Checklist

- [ ] Default template (no template specified)
- [ ] Path template (`./template.typ`, `~/template.typ`, absolute path)
- [ ] Package template (`@local/package/template.typ`, with/without version)
- [ ] Template from command-line flag
- [ ] Template from markdown metadata
- [ ] Template from config file
- [ ] Compile mode without output (produces .typ only)
- [ ] Compile mode with output (produces .typ and compiled file)
- [ ] Watch mode without output (watches .md, converts to .typ)
- [ ] Watch mode with output (watches .md, auto-compiles)
- [ ] Pass-through flags to typst (e.g., `-- --open`)
- [ ] Error handling (missing files, invalid packages, invalid subcommands)

### Common Issues

**Template not found:**
- Check package installation: `ls ~/.local/share/typst/packages/`
- Verify path is relative to markdown file, not CWD
- For packages, ensure version directory exists

**Variables not substituting:**
- Verify YAML frontmatter syntax (proper indentation, colons, quotes)
- Check template has `$if(var)$...$endif$` blocks
- Use kebab-case for variable names

**Watch mode not working:**
- Verify `typst` is installed and in PATH
- Ensure file permissions allow watching
- Check inotify-tools is installed (or polling will be used)

## Example Workflow

```bash
# Create a new document
cat > report.md << 'EOF'
---
title: "My Report"
author: "Your Name"
date: "2025-12-11"
toc: true
section-numbering: "1."
---

# Introduction
Content here...
EOF

# Compile to PDF
./mdtypst compile report.md report.pdf

# Or watch and auto-compile
./mdtypst watch report.md report.pdf

# Edit report.md in your editor
# Typst automatically recompiles when .typ file changes
# mdtypst converts .md to .typ when .md changes
```

## Technical Details

### Pandoc Conversion Command

```bash
pandoc input.md \
  --from markdown+raw_attribute \
  --to typst \
  --output output.typ \
  --template template.typ \
  --standalone
```

**Flags:**
- `--from markdown+raw_attribute`: Enables `{=typst}` raw blocks for native Typst code
- `--to typst`: Target format
- `--standalone`: Generate complete document (not a fragment)
- `--template`: Pandoc template file (optional)

### Typst Package Resolution

Packages are stored in: `~/.local/share/typst/packages/namespace/package/version/`

For `@local/mypackage:1.0.0/template.typ`:
- Resolves to: `~/.local/share/typst/packages/local/mypackage/1.0.0/template.typ`

When no version specified, finds latest with: `ls -1 package_dir | sort -V | tail -n1`
