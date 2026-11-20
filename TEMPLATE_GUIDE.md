# mdtypst Template Guide

How to use, customize, and create templates for mdtypst.

## How templates work

mdtypst generates a Typst *driver* file (`.{stem}.mdtypst.typ`) beside your `.md`. The driver:

1. Imports `@preview/cmarker:0.1.8` and calls `cmarker.render-with-metadata(read(sys.inputs.at("mdfile")))` to parse Markdown and decode YAML frontmatter into native Typst values.
2. Imports your template and calls `#show: template.with(..meta)` — passing all frontmatter keys as named arguments.
3. Emits optional tail sections based on frontmatter, in this order: `signature-block`, then `bibliography`, then `appendix`. A template that prints its bibliography therefore sets the references at the end of the report's own text, ahead of the materials an appendix lists.

The driver is regenerated each time you run `mdtypst compile` or `mdtypst watch`. **Do not edit it directly.** Edit your `.md` instead.

The Markdown file is passed to the driver via `--input mdfile=<basename>`, so Typst's dependency tracker sees the read and recompiles automatically when you save the `.md` during `typst watch`.

## Template resolution priority

| Priority | Source |
|----------|--------|
| 1 (highest) | `-t/--template` flag on the command line |
| 2 | `template:` key in YAML frontmatter |
| 3 | `template` in `~/.config/mdtypst/config.toml` |
| 4 (lowest) | Bundled `@local/mdtypst` package (installed on first run) |

## Specifying templates

### Command-line flag

```bash
mdtypst compile doc.md doc.pdf -t ./my-template.typ
mdtypst watch   doc.md doc.pdf -t @local/mypackage:1.0.0
```

### Frontmatter

```yaml
---
title: "My Document"
template: ./my-template.typ
---
```

### Config file

```toml
# ~/.config/mdtypst/config.toml
template = "~/templates/default.typ"
```

## Template formats

### Path notation

Paths are resolved relative to the `.md` file (not the current working directory):

```yaml
template: ./my-template.typ          # beside the .md
template: ../shared/template.typ     # parent directory
template: /abs/path/template.typ     # absolute path
```

⚠️ **A leading `~/` is NOT expanded in `template:`.** MEASURED 2026-09-20,
mdtypst at this commit: `template: "~/nope/template.typ"` generates a driver
reading `#import "~/nope/template.typ"`, which Typst resolves as a directory
literally named `~` beside the markdown — and a template placed there compiles
from it. `resolveTemplate` (`cmd/resolve.go`) joins a relative spec to the
markdown's directory before `templateref.Resolve` reaches `ExpandHome`, so the
`~/` test never matches. Write the path out, or use one relative to the `.md`.

(`~` does work where the shell cannot expand it for you: `ExpandHome` is
reached for the output path, which you have to quote to protect `{{`/`}}` from
the shell. It is the `template:` key specifically that does not.)

**Important:** Assets referenced in your document (images, bibliography files, logos) must live at or below the directory containing the `.md` file. mdtypst sets Typst's `--root` to the document directory (or the common ancestor of the document directory and the template directory for local file templates). Files above that root are not accessible.

### Package notation

Templates distributed as Typst packages (in `~/.local/share/typst/packages/`) are referenced using the standard Typst package notation (`@namespace/name:version`). The version is mandatory; there is no `/file.typ` subpath — the package's `entrypoint` in `typst.toml` determines which file is loaded:

```yaml
template: @local/mypackage:1.0.0
template: @preview/cool-template:2.1.0
```

A custom package template must export `template` from its entrypoint (helpers `signature-block` and `appendix` are always supplied by the bundled `@local/mdtypst` package).

**`appendix()` signature changed in package version 0.2.0.** It takes `title:` (the
whole heading) where it previously took `subtitle:` (a suffix after a hardcoded
`Appendix — `). A template calling it with `subtitle:` now silently gets the
default heading, because the argument lands in no parameter. The default is
`Appendix`; set `appendix-title` in frontmatter to change it. The heading also carries a slugified label, so a Markdown cross-reference such
as `[Appendix A: …](#appendix-a-…)` resolves to it.

This rename originally shipped under an unchanged `0.1.0`, which is how it went
unnoticed: the installer keyed on the version directory's existence, so an
upgraded binary kept the old template and emitted `unexpected argument: title`
against the generated driver — an error naming neither the template nor the
version. The installer now compares content, so the same mistake would repair
itself on the next run.

**Package version 0.3.0 is the generic template.** The four font chains no
longer lead with a commercial family; `subject` and `letterhead.services` are
gone from the cover; `default-confidentiality` is no longer exported and the
footer is silent unless a document asks for one; `signature-block`'s closing
defaults to `Sincerely,` and `appendix`'s title to `Appendix`. A document or a
custom template can observe every one of those.

**Package version 0.4.0 is the font cascade.** Every chain now runs
system/stock-OS first and the open-source floor last, where 0.3.0 led with the
floor. A document renders in a different typeface on any machine that has a
stock OS serif or sans, which is what makes it a minor bump. See the Fonts
section of the README for the per-family provenance.

## The bundled package on disk

The bundled default template is installed as `@local/mdtypst:<version>` on first
run, and refreshed on any later run whose bundled files differ from the installed
ones. That makes the installed directory a managed mirror of the binary:

- **Do not customize by editing the installed files** — the next run reverts them.
  Copy the package (or just `template.typ`) somewhere of your own and point
  `template:` at the copy, as described above.
- Files you add to that directory that mdtypst does not ship are left alone.
- `mdtypst check` reports where the package lives, its version, and whether the
  installed copy matches the running binary. The refresh has already run by then,
  so a `stale` verdict means it could not be applied — check the directory's
  permissions.

## Writing a custom template

A custom template must be a `.typ` file that exports a function named `template`. The signature must accept named parameters for every frontmatter key you want to use, plus a `..rest` sink for unknown keys and a final positional `body` parameter:

```typst
#let template(
  title: none,
  author: none,
  date: none,
  show-author: true,
  show-cover: false,
  section-page-breaks: false,
  show-toc: false,
  toc-depth: none,
  confidentiality: none,
  ..rest,   // absorbs any unknown frontmatter keys
  body,
) = {
  // Page setup
  set page(paper: "us-letter", margin: 1.25in, numbering: "1")
  set text(font: "Georgia", size: 11pt)

  // Optional cover
  if show-cover {
    if title != none { align(center, text(size: 22pt, weight: "bold")[#title]) }
    pagebreak()
  }

  // Optional TOC
  if show-toc {
    outline(depth: if toc-depth != none { toc-depth } else { 3 }, indent: true)
    pagebreak()
  }

  // Body
  body
}
```

**The template ABI — a stable contract.** A template you supply need export
only `template`. The generated driver imports `signature-block` and `appendix`
separately, from the bundled `@local/mdtypst` package, so a document compiled
against your template can still declare `signature:` and `appendix:` in its
frontmatter and get those sections. You do not have to provide them, and you do
not have to import them.

⚠️ **The flip side: defining either helper in your template does nothing.** The
driver never imports them from you, so a `signature-block` of your own with a
different closing, or an `appendix` with a different heading, is code that is
never called — and the document renders with the bundled wording at exit 0.
`mdtypst compile` prints a note when it sees this, and the remedy is
frontmatter, which reaches the bundled helper:

```yaml
appendix-title: "Appendix A: Records Reviewed"
signature:
  name: "..."
  closing: "Respectfully Submitted,"
```

Note also that `..rest` absorbs any named parameter you stop declaring, so a
dropped `subject:` or `confidentiality:` is silent in the same way — the sink
that makes unknown frontmatter keys harmless also makes a removed one
invisible. If your template carries conventions a document depends on, pin them
with a test against the rendered PDF rather than trusting the signature.

The same three template spellings are fed from `-t`, from the `template:`
frontmatter key, and from `~/.config/mdtypst/config.toml`, and all three resolve
identically: a local `.typ` path, an `@`-prefixed package spec, or the bundled
default. `TestAUserTemplateNeedOnlyExportTemplate` and
`TestTemplateSpecResolvesFromFrontmatterAsWellAsTheFlag` in `cmd/` pin both
halves; treat them as the contract's tests, not as incidental coverage.

**Rules:**
- All named parameters must have defaults (so documents that omit them still compile).
- Include `..rest` to silently absorb unknown frontmatter keys.
- Parameter names must be **kebab-case** to match YAML frontmatter keys (e.g., `show-cover`, not `showCover`).
- YAML values arrive as native Typst types: strings, booleans, integers, arrays, dictionaries.

## Bundled template features

The bundled `@local/mdtypst` template supports:

- Cover page with optional letterhead column (`letterhead:` frontmatter)
- Running header naming the first author, with page numbers (after the cover)
- Without a cover, "Page N of M" in the footer of any document longer than one page
- Hyphenation only in justified text (`hyphenate: auto`); ragged-right text is not hyphenated
- Email (`mailto:`) links in the text color; other external links in the accent color
- Table of contents (`show-toc: true`)
- Confidentiality footer (`confidentiality:` frontmatter; absent by default)
- Signature block (`signature:` frontmatter)
- Appendix section (`appendix:`, titled by `appendix-title:`)
- Bibliography with chicago-notes footnotes (`bibliography:` frontmatter)
- PDF metadata (`set document` with title and author)
- Page-breaking rules, below

### Page breaking

The template applies Butterick's page-break rules, so a document does not need
manual breaks or blank-line padding.

| Rule | How | Note |
|---|---|---|
| Widow and orphan control | `text(costs: (widow: 100%, orphan: 100%))` | Typst's default, stated explicitly. Butterick is undogmatic here: suppressing a widow leaves a gap at the foot of the page that can be worse than the widow |
| Keep with next paragraph | `block(sticky: true)` on H1 and H2 | Butterick: *always* use this with headings, so one never sits alone at a page foot |
| Keep lines together | `block(breakable: false)` on H1 and H2 | A heading that wraps to two lines cannot split. Applied to headings only — Butterick warns it is a blunt tool that opens gaps in long text |
| Page break before | `section-page-breaks: true` | Off by default. `pagebreak(weak: true)`, so it collapses against the cover break rather than emitting a blank page |

**A paragraph ending in a colon is bound to whatever follows it**, so an
introducing line stays with its block quote, table, or list. Typst's `sticky`
binds a block only to the one *after* it, and a show rule cannot look ahead, so a
quotation can never bind itself to its own introduction — the introducing
paragraph has to be the sticky one. The colon is the heuristic for finding it.
This is an extension in the spirit of Butterick's rules, not one of his rules; a
paragraph ending in a colon that introduces nothing is also made sticky, and the
only consequence is that it cannot be the last block on a page.

## Frontmatter schema

All frontmatter keys use **kebab-case**:

| Key | Type | Meaning |
|-----|------|---------|
| `template` | string | Template path or `@namespace/pkg:version`. Omit → bundled default. |
| `title` | string | Document title |
| `author` | string / list | Author(s) |
| `date` | string | Report date |
| `show-cover` | bool | Show cover page |
| `show-toc` | bool | Show table of contents |
| `toc-depth` | int / none | TOC depth |
| `confidentiality` | string / false | Footer notice. Omitted or `false` → no footer |
| `letterhead` | map | Cover letterhead: `{ name, contact, address, logo, logo-width }` |
| `bibliography` | path | `.bib` file → chicago-notes footnote citations |
| `signature` | map | `{ name, credentials: [...], closing, signature-space }` → signature block. `closing` defaults to `Sincerely,` |
| `appendix` | path | Text file → appendix section |
| `show-author` | bool | Show the Author row on the cover. Default `true`. `false` hides it while `author` still sets PDF metadata and the running header |
| `section-page-breaks` | bool | Start every level-1 heading on a new page. Default `false`. Butterick recommends it for long documents; wrong for letters |
| `appendix-title` | string | Heading for the appendix. Default `Appendix` |
| `appendix-font` | string / list | Family, or fallback list, for the appendix file list. Default: the bundled `mono-font` chain |
| `fonts` | map | Per-document typefaces, by role: `body`, `heading`, `title`, `mono`. Each is a family or a list of families, put in front of the template's own chain (which stays as the fallback). Any other role is an error. The appendix file list follows `appendix-font`, not `fonts.mono` |

Path values are relative to the `.md` file.

### Letterhead

```yaml
letterhead:
  name: "Acme Corp"
  contact: "hello@acme.example"
  address: |
    123 Main St
    Springfield, USA
  logo: logo.png
  logo-width: "80%"   # optional; default 100% of the column
```

**Note:** Like `bibliography` and `appendix`, the `logo` path is resolved relative to the `.md` file. The logo image must live at or below the document directory.

`logo-width` sets how wide the logo is drawn: a percentage of the letterhead column (e.g. `"80%"`) or a Typst length (`"2.5in"`, `"60mm"`, `"144pt"`, `"10em"`). It defaults to `100%`, the full column, which is the width the logo always had, so a document that does not set it renders as before. Anything else (`"big"`, a bare `80`) stops the compile with an error naming `letterhead.logo-width`, rather than drawing the logo at some other size.

**The driver applies the width, not the template.** The generated driver turns `letterhead.logo` into a finished `image(...)` before calling your template's `template()`, so a custom template that places `letterhead.logo` gets the configured width without doing anything — and a width set inside the template would have no effect on it. The `logo-width(lh)` helper is exported by `@local/mdtypst` if a template wants the same parsing for something else.

### Citations

Set `bibliography:` to a `.bib` file path, then use raw-typst comments for inline citations:

```markdown
As Greenberg argues<!--raw-typst @greenberg2003-->, the framing is clear.
```

The `#bibliography(...)` call is emitted after the document body; Typst resolves `@key` references document-wide. An unknown key is a hard compile error.

### Internal cross-references (link to another section)

Link to a heading in the same document with a Markdown anchor link, using the heading's
**GitHub-style slug** (lowercase, spaces → hyphens, punctuation dropped):

```markdown
For the relevant history, see the [Substance Use](#substance-use-and-treatment-history) section.
```

The heading `# Substance Use and Treatment History` produces the slug
`substance-use-and-treatment-history`. The reference renders in **the heading face's small caps +
the accent color, with the target's page number auto-appended** — e.g. "see SUBSTANCE USE (p. 7)".
The page number updates automatically if the document reflows. An anchor with no matching heading
is a hard compile error (so broken cross-references are caught).

External links (`[text](https://…)`) keep the accent color but no small caps or page number. The
table of contents and footnotes are unaffected.

## Fonts in one document

To set a typeface for one document without copying the template, name it in
the frontmatter. Your families go in front of the template's chain, so the
document still renders, in the template's faces, on a machine without them:

```yaml
fonts:
  body: "Iowan Old Style"
  heading: ["Avenir Next", "Avenir"]
```

Roles are `body`, `heading`, `title` and `mono`; any other key stops the
compile with an error naming it. This is the way to use a commercial face you
own: the bundled template names only stock-OS and open-source families, since
most readers of a shared template do not own the commercial ones. A family that
is not installed is reported by the usual `fonts: typst did not find …` line.
`mdtypst check` reads the template's chains, not a document's `fonts:` key.

## Fonts in your own template

`mdtypst check` and `--strict-fonts` read the per-role font chains out of the
template that will actually be used, not out of a table inside mdtypst. Declare
them the ordinary Typst way and they are picked up:

```typst
#let body-font = ("Palatino", "Georgia")
#let heading-font = ("Futura", "Arial")
```

The rules:

- The binding name is `<role>-font`. The role is whatever you call it, so a
  template may declare three roles or six; `mdtypst check` reports each one it
  finds. A role the bundled template has and yours does not is simply not
  reported.
- Leading indentation, a trailing `// comment`, a bare string in place of a
  one-element tuple, and a tuple broken across lines are all read.
- If your `template.typ` declares no chain but a `lib.typ` sits beside it, that
  file is read instead — which is what a copy of the bundled package looks like.
- A template that sets its fonts some other way is **not a fault**. mdtypst says
  the typefaces were not checked and carries on. It never refuses a document
  because it could not read the template, and it never reports "nothing missing"
  when what it means is "nothing checked".
- A `@namespace/package` template's chain is not on disk where mdtypst can read
  it, so it is reported as not checked. `--require-font "Family"` is the gate
  that still works there, because it needs no knowledge of the template at all.

## Distributing templates as packages

To share a template via package notation:

1. Create the package directory structure:

```
~/.local/share/typst/packages/local/mypackage/1.0.0/
├── typst.toml
└── template.typ
```

2. Write `typst.toml`:

```toml
[package]
name = "mypackage"
version = "1.0.0"
entrypoint = "template.typ"
authors = ["Your Name"]
description = "My custom template"
```

3. Reference it from any document using the `@namespace/name:version` notation (no `/file.typ` subpath — Typst uses the entrypoint from `typst.toml`):

```yaml
template: @local/mypackage:1.0.0
```

The package entrypoint must export `template`. Helper functions (`signature-block`, `appendix`) are always supplied by the bundled `@local/mdtypst` package, so custom packages need only export `template`.

## Complete example

**report.md:**
```markdown
---
title: "Quarterly Analysis"
author: "Jane Smith"
date: "June 2026"
show-cover: true
show-toc: true
confidentiality: "CONFIDENTIAL"
letterhead:
  name: "Acme Corp"
  contact: "hello@acme.example"
  address: "123 Main St\nSpringfield"
bibliography: references.bib
signature:
  name: "Jane Smith"
  credentials:
    - "Ph.D."
    - "Principal Analyst"
---

# Introduction

This report examines<!--raw-typst @smith2024--> the key trends.

# Findings

...
```

**Compile:**
```bash
mdtypst compile report.md report.pdf
# Or watch and auto-recompile:
mdtypst watch report.md report.pdf
```

## Limitations (v1)

- **Math is not supported.** cmarker does not render inline (`$...$`) or display (`$$...$$`) math — such text passes through as literal characters in the PDF. No MathJax, MiTeX, or Typst math integration is wired in v1. Use a raw `.typ` file if your document requires math.

## Troubleshooting

### Template not found

- Check the path is correct and relative to the `.md` file.
- For package templates, verify installation: `ls ~/.local/share/typst/packages/`
- Try an absolute path to isolate the issue.

### Unknown parameter error

- The template function is missing a parameter the frontmatter provides.
- Add the parameter (with a default) or ensure `..rest` is in the signature.

### Fonts falling back

- Run `mdtypst check` to see which fonts are missing, or `mdtypst check -t <your-template>` to
  ask the same question about your own template — the chains are read out of whichever template
  you name, so a house template is checked against its own.
- The bundled template's chains cascade system/stock-OS first, then open source. The serif and
  monospace chains END in a face typst embeds, so they resolve everywhere; the sans chains end in
  Source Sans 3, which ships in `fonts/source-sans-3/` (OFL 1.1) and which mdtypst installs where
  typst looks. Point `TYPST_FONT_PATHS` at that directory if you want it elsewhere.
- Falling through to a lower tier is automatic and normal, and **a missing font never fails a
  compile.**

### cmarker not available

- On first use, typst fetches `@preview/cmarker:0.1.8` from the Typst Universe (internet required).
- Once cached, compilation works offline.
