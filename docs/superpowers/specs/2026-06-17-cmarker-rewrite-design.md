# mdtypst v2 — cmarker-based rewrite

**Date:** 2026-06-17
**Status:** Approved design, pending spec review

## Summary

Rewrite mdtypst to render Markdown to PDF using the [`cmarker`](https://typst.app/universe/package/cmarker/)
Typst package instead of Pandoc. cmarker renders CommonMark *natively inside Typst*, which:

- removes the **Pandoc** dependency entirely;
- collapses watch mode to a **single `typst watch`** process (Typst tracks the `read()`
  dependency on the `.md`, so editing the Markdown auto-recompiles);
- lets templates be **native Typst** (real functions, real `@preview` packages) instead of
  Pandoc-template syntax (`$if$`/`$for$`/`$var$`).

The default look is derived from the existing `../PDA-Typst` forensic-report template
(Matthew Butterick typography), **with all Park Dietz & Associates branding removed** (logo,
letterhead contacts, hard-coded confidentiality wording). The PDA typography and report
structure are split into a reusable **generic `base`** template and a **`report`** template
that extends it.

## Goals

- Markdown → PDF via `typst` + `cmarker`, no Pandoc.
- Preserve the Butterick typography and report components from the PDA template (generalized).
- Keep the familiar `mdtypst compile` / `mdtypst watch` CLI and template-resolution priority.
- Ship reusable Typst templates (usable both via the CLI and as an `@local` package).

## Non-goals

- Feature parity with Pandoc's extended Markdown (citations beyond the approach below,
  definition lists, etc.).
- First-class HTML export. PDF is the primary target; the templates are page-oriented.
  HTML stays best-effort passthrough.
- Math rendering (explicitly disabled in v1 — no `mitex` dependency).

## Architecture

### Pipeline

```
Markdown (.md)
   └─[mdtypst generates a tiny driver .typ]→ driver.typ
        #cmarker.render(read("doc.md")) + chosen template
        └─[typst compile|watch]→ PDF
```

- The generated `.typ` is a **driver**, not standalone converted content: it `read()`s the
  `.md` at compile time. Single source of truth; the `.md` is the only thing the user edits.
- **Watch mode = one `typst watch driver.typ output.pdf`.** No inotify, no polling, no second
  watcher. The whole file-watching layer in today's script is deleted.

### Repository / package layout

```
mdtypst/
├── mdtypst                     # bash CLI (compile, watch, init, check)
├── templates/
│   ├── typst.toml              # package manifest for @local install
│   ├── lib.typ                 # entry point: exports base, report, signature-block, appendix,
│   │                           #   confidentiality footer, typography constants
│   ├── base.typ                # generic Butterick typography show fn (exports `template`)
│   └── report.typ              # report layer: cover+TOC, signature, appendix, confidentiality
│   │                           #   (exports `template`; builds on base)
├── examples/
│   └── report.md               # showcase: cover, headings, quote, citation, signature, appendix
├── test/
│   └── smoke.sh                # compile examples, assert non-empty PDF
├── .github/workflows/ci.yml    # install typst, run smoke test
├── config.toml.example
├── README.md
├── TEMPLATE_GUIDE.md
└── CLAUDE.md
```

### Templates: base + report

- **`base`** — pure typography: Equity body (12pt), Concourse small-caps headings,
  Triplicate mono, 1.5″ side margins, ~130% leading, styled links (no underline) and
  blockquotes. No cover, no footer, no report scaffolding. The general-purpose default.
- **`report`** — extends `base`, adding: cover page with integrated TOC (title/author/date),
  per-page confidentiality footer (configurable text), running header (author/date/page X of Y),
  and the `signature-block` / `appendix` helpers wired via frontmatter.

All commercial Butterick fonts keep their existing fallbacks (Georgia / Arial / Courier New),
so documents render — degraded — without them.

### Template contract

- A template file **exports `#let template(..named-params, body)`** — a show-rule function
  applied via `#show: template.with(..meta)`.
- The bundled `lib.typ` package entry point additionally exports the built-ins under their
  names (`base`, `report`) plus the shared helpers (`signature-block`, `appendix`).
- Helpers (`signature-block`, `appendix`) are always imported from the bundled `lib.typ`,
  regardless of which template is selected.

### Generated driver (illustrative)

```typst
#import "@preview/cmarker:0.1.8"
#import "<resolved-template>": template as doc
#import "<bundled-lib>": signature-block, appendix

#let (meta, body) = cmarker.render-with-metadata(
  read("doc.md"),
  metadata-block: "frontmatter-yaml",
  scope: (image: (src, ..args) => image(src, ..args)),  // cmarker needs this for images
)

#show: doc.with(..meta)
#body

// Appended conditionally, based on frontmatter keys:
//   #if "signature" in meta { signature-block(..meta.signature) }
//   #if "appendix"  in meta { appendix(meta.appendix) }
//   #if "bibliography" in meta { bibliography(meta.bibliography, style: "chicago-notes", title: none, full: false) }
```

> Implementation detail to confirm during build: how `render-with-metadata` returns the parsed
> YAML (dict vs string), and that `..meta` cleanly spreads into the template's named params
> (kebab-case keys). The driver must strip keys the template doesn't accept (e.g. `bibliography`,
> `signature`, `appendix`, `template`) before spreading, or the template must accept `..rest`.

## Frontmatter schema

YAML frontmatter, **kebab-case** keys, decoded into the template call:

| Key | Type | Meaning |
|-----|------|---------|
| `template` | string | `base` \| `report` \| path \| `@pkg/...` (resolved by CLI, not passed to template) |
| `title` | string | Document title (cover + PDF metadata) |
| `author` | string / list | Author(s) (cover + PDF metadata) |
| `date` | string | Report date |
| `show-cover` | bool | Show cover page (report) |
| `show-toc` | bool | Show table of contents |
| `toc-depth` | int / none | TOC depth |
| `confidentiality` | string / false | Footer notice text; `false` disables it (report) |
| `bibliography` | path | `.bib` file → `#bibliography(style: "chicago-notes")` |
| `signature` | map | `{ name, credentials: [...] }` → appended `signature-block` |
| `appendix` | path | text file → appended file-list `appendix` |

Unknown keys are ignored.

## Citations

cmarker (CommonMark) has **no native `@key` syntax**; Typst 0.15 adds multi-bibliography but
nothing for Markdown. Chosen approach:

1. `bibliography:` frontmatter → template emits `#bibliography(..., style: "chicago-notes",
   title: none, full: false)` (footnote citations, matching PDA behavior).
2. Inline citations via cmarker **raw-typst** comments in the Markdown body:
   `... objectivity<!--raw-typst @greenberg2003-->.`

**Deferred stretch goal:** a nicer `<cite key="greenberg2003"/>` syntax via a custom cmarker
`html` element handler, once the raw-typst path is proven. Not in v1.

## Math

Disabled in v1. No `mitex` dependency. (Revisit later if needed; cmarker's `math` callback can
be wired to `mitex` or native Typst math then.)

## CLI

Commands:

- `mdtypst compile <doc.md> [output] [-t template] [-- typst-args]`
  - No output → generate the driver `.typ` only.
  - Output → generate driver, then `typst compile`.
- `mdtypst watch <doc.md> [output] [-t template] [-- typst-args]`
  - Generate driver, then a single `typst watch`. (Pass `-- --open` through to typst.)
- `mdtypst init <doc.md>` — scaffold starter Markdown with correct frontmatter + example body.
- `mdtypst check` — font/dependency preflight (see Improvements).

Template-resolution priority is unchanged: **CLI flag > frontmatter `template:` > config >
bundled default**. New: bare names `base` / `report` resolve to the bundled
`templates/*.typ` (absolute path — **no package install required to use the CLI**). Path and
`@namespace/pkg:ver/file.typ` notations resolve as today. Bundled default template: **`base`**
(general-purpose; forensic users set `template: report`).

Optional: `mdtypst install` symlinks `templates/` into
`~/.local/share/typst/packages/local/mdtypst/0.1.0/` (with `typst.toml`) so other Typst
projects can `#import "@local/mdtypst:0.1.0": report`.

## Improvements (approved for v1)

1. **Font preflight (`mdtypst check`, and a non-fatal warning on compile/watch).** Use
   `typst fonts` (or `fc-list`) to detect whether Equity / Concourse / Triplicate are installed;
   warn that the document will silently fall back to Georgia/Arial/Courier if not. Prevents
   shipping a report that rendered in the wrong fonts.
2. **PDF metadata.** Templates call `set document(title: title, author: author)` from
   frontmatter for proper PDF metadata + accessibility.
3. **`mdtypst init`.** Generates a starter `.md` with the documented frontmatter and a short
   example body, so the schema is discoverable.
4. **CI + smoke test.** `test/smoke.sh` compiles `examples/report.md` and asserts a non-empty
   PDF (exit 0). `.github/workflows/ci.yml` installs `typst` and runs it on push/PR.

## Removed

- `pandoc` dependency and all Pandoc invocation.
- The Pandoc-template `template.typ` (`$if$`/`$for$`/`$var$` syntax).
- Dual-watcher logic: `inotifywait`, polling loop, `stat`-based mtime checks, background
  `typst watch` PID juggling for the markdown side (Typst now handles the dependency).

## Dependencies

- **Required:** `typst` (>= the version cmarker 0.1.8 supports), `bash`.
- **Fetched automatically by typst:** `@preview/cmarker:0.1.8`.
- **Optional fonts:** Equity / Concourse / Triplicate (Butterick). Fallbacks built in.
- **Removed:** `pandoc`, `inotify-tools`.

## Testing checklist

- [ ] `compile` with no output → driver `.typ` produced, reads the `.md`.
- [ ] `compile` with `.pdf` output → non-empty PDF.
- [ ] `watch` → single `typst watch`; editing the `.md` triggers recompile.
- [ ] `template: base` and `template: report` both render.
- [ ] Custom `-t ./mytemplate.typ` (exports `template`) renders.
- [ ] `@local/...` package template resolves.
- [ ] Frontmatter wiring: cover/TOC, confidentiality footer, signature, appendix, bibliography.
- [ ] Inline raw-typst citation renders as a footnote.
- [ ] `init` scaffolds a compilable document.
- [ ] `check` reports missing Butterick fonts.
- [ ] Smoke test + CI green.
- [ ] Error handling: missing `.md`, bad template, invalid subcommand.

## Open questions / to confirm during implementation

- Exact return shape of `cmarker.render-with-metadata(metadata-block: "frontmatter-yaml")`
  (parsed dict vs raw string) and clean `..meta` spread into kebab-case template params.
- Whether to keep the generated driver beside the `.md` (gitignored) or in a temp/hidden dir.
  Default: beside the `.md`, gitignored, to mirror today's behavior.
- HTML export viability for page-oriented templates (likely degrade/skip page chrome).
```
