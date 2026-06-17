# mdtypst

**Markdown → PDF** via [Typst](https://typst.app/) and [cmarker](https://typst.app/universe/package/cmarker/).

Write documents in Markdown with YAML frontmatter. mdtypst generates a thin Typst driver that uses cmarker to parse your Markdown at compile time, applies a parameterized template, and produces a polished PDF.

```
Markdown (.md)  →  [mdtypst generates driver .typ]  →  [typst compile/watch]  →  PDF
```

## Quick start

```bash
# Scaffold a starter document
mdtypst init report.md

# Edit it, then compile
mdtypst compile report.md report.pdf

# Or watch and auto-recompile on save
mdtypst watch report.md report.pdf
```

## Installation

Clone the repo and put `mdtypst` on your PATH (or invoke it directly):

```bash
git clone https://github.com/yourusername/mdtypst
export PATH="$PWD/mdtypst:$PATH"
```

**Dependencies:**
- `typst` 0.14+ (targets 0.15) — [install](https://github.com/typst/typst/releases)
- `@preview/cmarker:0.1.8` — auto-fetched by typst on first use (requires internet)

No other tools required.

## Commands

```
mdtypst compile <input.md> [output.pdf] [-t template] [-- typst-args]
mdtypst watch   <input.md> [output.pdf] [-t template] [-- typst-args]
mdtypst init    <output.md>
mdtypst check
```

| Command | What it does |
|---------|-------------|
| `compile` | Generate a driver `.typ` and, if an output path is given, compile it to PDF |
| `watch` | Generate a driver and run `typst watch` (edit the `.md`; PDF updates automatically) |
| `init` | Copy the starter document template to the given path |
| `check` | Report whether the preferred fonts are installed |

**Options:**
- `-t, --template FILE` — custom template (path or `@namespace/package:version/file.typ`)
- `-- <args>` — pass remaining arguments to typst (e.g., `-- --open` to open the PDF)

Only `.pdf` output is supported. HTML output is out of scope.

## Frontmatter

Documents use YAML frontmatter with **kebab-case** keys:

```yaml
---
title: "Quarterly Report"
author: "Your Name"
date: "June 2026"
show-cover: true
show-toc: true
toc-depth: 2
confidentiality: "CONFIDENTIAL — Do not distribute"
letterhead:
  name: "Acme Corp"
  contact: "hello@acme.example"
  address: "123 Main St\nSpringfield, USA"
  services:
    - "Consulting"
    - "Research"
  logo: /abs/path/to/logo.png
bibliography: references.bib
signature:
  name: "Jane Smith"
  credentials:
    - "Ph.D."
    - "Principal Analyst"
appendix: sources.txt
---

Your Markdown content here…
```

**Frontmatter schema:**

| Key | Type | Meaning |
|-----|------|---------|
| `template` | string | Path or `@pkg/...` to a custom template. Omit → bundled default. |
| `title` | string | Document title (cover page + PDF metadata) |
| `author` | string / list | Author(s) (cover page + PDF metadata) |
| `date` | string | Report date |
| `show-cover` | bool | Show cover page (+ running header). Off → plain article. |
| `show-toc` | bool | Show table of contents |
| `toc-depth` | int / none | TOC depth |
| `confidentiality` | string / false | Footer notice text; `false` disables it |
| `letterhead` | map | `{ name, contact, address, services: [...], logo }` → cover letterhead column |
| `bibliography` | path | `.bib` file → footnote citations (chicago-notes style) |
| `signature` | map | `{ name, credentials: [...] }` → signature block at end |
| `appendix` | path | Text file → appended as an appendix |

Path values (`bibliography`, `appendix`) are relative to the `.md` file. **Note:** `letterhead.logo` currently resolves relative to the template directory (a known v1 limitation) — use an absolute path.

## Citations

Use `bibliography:` frontmatter to point at a `.bib` file, then inline citations in the Markdown body with raw-typst comments:

```markdown
As Greenberg argues<!--raw-typst @greenberg2003-->, the evidence is clear.
```

An unknown citation key is a hard compile error (surfaced by typst).

## Template resolution

mdtypst looks for a template in this order:

1. `-t/--template` command-line flag
2. `template:` field in YAML frontmatter
3. `template` key in `~/.config/mdtypst/config.toml`
4. Bundled `templates/template.typ`

## Custom templates

A custom template must export:

```typst
#let template(
  title: none,
  author: none,
  date: none,
  // ... any frontmatter keys you want to consume ...
  ..rest,   // absorbs unknown keys
  body,
) = {
  // your layout
  body
}
```

Specify it in frontmatter or via `-t`:

```bash
mdtypst compile report.md report.pdf -t ./my-template.typ
```

See [TEMPLATE_GUIDE.md](TEMPLATE_GUIDE.md) for full details.

## Fonts

The bundled template is designed for Matthew Butterick's fonts:

| Role | Primary | Fallback |
|------|---------|---------|
| Body | Equity OT A | Georgia / Times New Roman |
| Headings | Concourse OT 3 | Arial |
| Monospace | Triplicate OT B | Courier New |

Documents compile correctly with fallbacks. Run `mdtypst check` to see which fonts are missing.

## Limitations

- **Math is not supported in v1.** cmarker does not render inline (`$...$`) or display (`$$...$$`) math — such text passes through literally as plain text. No MathJax, MiTeX, or Typst math integration is wired. If your document needs math, use a raw Typst file instead.
- **Relative `letterhead.logo` paths** resolve relative to the template directory, not the `.md` file (a known v1 limitation). Use an **absolute path** for reliable results.

## Configuration

Create `~/.config/mdtypst/config.toml` to set a default template:

```toml
template = "~/templates/default.typ"
```

See `config.toml.example` for all options.
