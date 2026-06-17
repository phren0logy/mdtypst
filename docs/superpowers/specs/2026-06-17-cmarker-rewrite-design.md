# mdtypst v2 — cmarker-based rewrite

**Date:** 2026-06-17
**Status:** Approved design; cmarker API verified by spike; pending final spec review

## Summary

Rewrite mdtypst to render Markdown to PDF using the [`cmarker`](https://typst.app/universe/package/cmarker/)
Typst package instead of Pandoc. cmarker renders CommonMark *natively inside Typst*, which:

- removes the **Pandoc** dependency entirely;
- collapses watch mode to a **single `typst watch`** process (Typst tracks the `read()`
  dependency on the `.md`, so editing the Markdown auto-recompiles);
- lets templates be **native Typst** (real functions, real `@preview` packages) instead of
  Pandoc-template syntax (`$if$`/`$for$`/`$var$`).

The default look is derived from the existing `../PDA-Typst` forensic-report template
(Matthew Butterick typography). The PDA typography and report structure become a **single
parameterized template**: a plain article is just the report with cover / confidentiality /
signature / appendix toggled off. (We deliberately do *not* split base/report — Typst has no
real template inheritance, and the PDA template is already one toggle-driven function.)

## Goals

- Markdown → PDF via `typst` + `cmarker`, no Pandoc.
- Preserve the Butterick typography and report components from the PDA template (generalized).
- Keep the familiar `mdtypst compile` / `mdtypst watch` CLI and template-resolution priority.
- Ship reusable Typst templates (usable both via the CLI and as an `@local` package).

## Non-goals

- Feature parity with Pandoc's extended Markdown (citations beyond the approach below,
  definition lists, etc.).
- HTML export. PDF is the only v1 target; the templates are page-oriented. Non-`.pdf` output
  is rejected with a clear message (see CLI).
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
│   ├── template.typ            # the parameterized show fn `template(..., body)` + page setup
│   └── lib.typ                 # helpers + constants: signature-block, appendix,
│                               #   confidentiality footer, typography constants, fonts
├── examples/
│   └── report.md               # showcase: cover, headings, quote, citation, signature, appendix
├── test/
│   └── smoke.sh                # compile example, assert exit 0 + multi-page PDF (fonts absent)
├── .github/workflows/ci.yml    # install typst, run smoke test
├── config.toml.example
├── README.md
├── TEMPLATE_GUIDE.md
└── CLAUDE.md
```

### The template

One parameterized show-rule function: pure Butterick typography (Equity body 12pt, Concourse
small-caps headings, Triplicate mono, 1.5″ side margins, ~130% leading, styled links/quotes)
plus optional report scaffolding driven by parameters:

- `show-cover` → cover page with integrated TOC (title / author / date / letterhead).
- `confidentiality` (string / false) → per-page confidentiality footer.
- running header (author / date / page X of Y) when the cover is shown.
- `letterhead` map → cover-page letterhead column (name, contact, address, services, logo).

A plain article = all of the above off. All commercial Butterick fonts keep their existing
fallbacks (Georgia / Arial / Courier New), so documents render — degraded — without them.

### Template contract

- A template file **exports `#let template(<named-params>, ..rest, body)`** — a show-rule
  function applied via `#show: template.with(..meta)`. **The `..rest` sink is mandatory** so
  unrecognized frontmatter keys (e.g. `bibliography`, `signature`, `appendix`) spread in
  without raising "unexpected argument". *(Verified by spike: a `..rest` sink accepts the full
  decoded frontmatter dict.)*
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

#show: doc.with(..meta)   // ..rest sink in `template` absorbs non-param keys
#body

// Appended conditionally, based on frontmatter keys:
//   #if "signature" in meta { signature-block(..meta.signature) }
//   #if "appendix"  in meta { appendix(meta.appendix) }
//   #if "bibliography" in meta { bibliography(meta.bibliography, style: "chicago-notes", title: none, full: false) }
```

**Verified by spike (cmarker 0.1.8 + typst 0.14.2; target runtime is 0.15):**
- `render-with-metadata(metadata-block: "frontmatter-yaml")` returns `(dict, content)`.
- YAML decodes to **native Typst types** — `show-cover: true`→bool, `toc-depth: 2`→int,
  `author: [..]`→array, `signature: {..}`→dict. No string-coercion needed.
- `..meta` spread into a `(named, ..rest, body)` function compiles with extra keys present.
- `<!--raw-typst …-->` injects Typst into the body.

**Path semantics (pinned).** The driver is **always written beside the `.md`** and named
`.<stem>.mdtypst.typ` (leading dot + suffix) so it never clobbers a hand-written `<stem>.typ`.
Because Typst resolves `read()` / `bibliography()` / `image()` paths relative to the driver's
location, and the driver sits next to the `.md`, **all frontmatter file paths
(`bibliography`, `appendix`, images) are interpreted relative to the `.md`** — matching author
expectations. The generated driver is gitignored.

## Frontmatter schema

YAML frontmatter, **kebab-case** keys, decoded into the template call:

| Key | Type | Meaning |
|-----|------|---------|
| `template` | string | path or `@pkg/...` to a custom template file (resolved by CLI, not passed to template). Omit → bundled default. |
| `title` | string | Document title (cover + PDF metadata) |
| `author` | string / list | Author(s) (cover + PDF metadata) |
| `date` | string | Report date |
| `show-cover` | bool | Show cover page (+ running header). Off → plain article. |
| `show-toc` | bool | Show table of contents |
| `toc-depth` | int / none | TOC depth |
| `confidentiality` | string / false | Footer notice text; `false` disables it |
| `letterhead` | map | `{ name, contact, address, services: [...], logo }` → cover-page letterhead column |
| `bibliography` | path | `.bib` file → `#bibliography(style: "chicago-notes")` |
| `signature` | map | `{ name, credentials: [...] }` → appended `signature-block` |
| `appendix` | path | text file → appended file-list `appendix` |

YAML decodes to native Typst types (verified). Unknown keys are absorbed by the template's
`..rest` sink and ignored. File-path keys are relative to the `.md` (see Path semantics).

## Citations

cmarker (CommonMark) has **no native `@key` syntax**; Typst 0.15 adds multi-bibliography but
nothing for Markdown. Chosen approach:

1. `bibliography:` frontmatter → template emits `#bibliography(..., style: "chicago-notes",
   title: none, full: false)` (footnote citations, matching PDA behavior).
2. Inline citations via cmarker **raw-typst** comments in the Markdown body:
   `... objectivity<!--raw-typst @greenberg2003-->.` (raw-typst injection verified by spike.)

Notes: the `#bibliography(...)` is emitted *after* `#body`; Typst resolves `@key` references
document-wide, so footnote citations in the body still bind to it. An **unknown citation key is
a hard compile error** (Typst behavior) — surfaced to the user as a failed compile, not silently
dropped.

**Deferred stretch goal:** a nicer `<cite key="greenberg2003"/>` syntax via a custom cmarker
`html` element handler, once the raw-typst path is proven. Not in v1.

## Math

Disabled in v1. No `mitex` dependency. (Revisit later if needed; cmarker's `math` callback can
be wired to `mitex` or native Typst math then.)

## CLI

Commands:

- `mdtypst compile <doc.md> [output.pdf] [-t template] [-- typst-args]`
  - No output → generate the driver `.typ` only.
  - Output → generate driver, then `typst compile`.
- `mdtypst watch <doc.md> [output.pdf] [-t template] [-- typst-args]`
  - Generate driver, then a single `typst watch`. (Pass `-- --open` through to typst.)
- `mdtypst init <doc.md>` — scaffold starter Markdown with correct frontmatter + example body.
- `mdtypst check` — font/dependency preflight (see Improvements).

Template-resolution priority is unchanged: **CLI flag > frontmatter `template:` > config >
bundled default**. The bash CLI still reads `template:` from the frontmatter itself (a retained,
lightly-extended `extract_template_from_metadata`) because it must know the template *before*
generating the driver — this reader is **not** removed. A bare/empty value → the bundled
`templates/template.typ`; path and `@namespace/pkg:ver/file.typ` notations resolve as today.

**HTML output is out of scope for v1.** The template is page-oriented (footers, `page()`,
columns, counters); a non-`.pdf` output extension is rejected with a clear message rather than
producing a half-working HTML path.

`mdtypst install` (symlinking into `@local/mdtypst`) is **deferred** — the CLI resolves the
bundled template by absolute path, so no install is needed for the primary workflow.

## Improvements (approved for v1)

1. **Font preflight (`mdtypst check`, and a non-fatal warning on compile/watch).** Parse
   `typst fonts` output and check the specific families the template selects — at minimum the
   primary names `Equity OT A`, `Concourse OT 3`, `Triplicate OT B` (the body, heading, and mono
   roles). Warn (best-effort) that the document will silently fall back to Georgia / Arial /
   Courier if any are missing. Explicitly best-effort: a partial install may still fall back for
   some weights/variants we don't enumerate.
2. **PDF metadata.** The template calls `set document(title: title, author: author)` from
   frontmatter for proper PDF metadata + accessibility.
3. **`mdtypst init`.** Generates a starter `.md` with the documented frontmatter and a short
   example body. To avoid schema drift, `init`'s output and `examples/report.md` share one
   source (the example is the canonical schema; `init` emits a trimmed copy).
4. **CI + smoke test.** `test/smoke.sh` compiles `examples/report.md` and asserts **exit 0 and a
   multi-page PDF** (cover + body), not merely non-empty. CI (`.github/workflows/ci.yml`) installs
   `typst` and runs the test **without the Butterick fonts installed**, so it proves graceful
   fallback rather than masking missing fonts.

## Removed

- `pandoc` dependency and all Pandoc invocation.
- The Pandoc-template `template.typ` (`$if$`/`$for$`/`$var$` syntax).
- Dual-watcher logic: `inotifywait`, polling loop, `stat`-based mtime checks, background
  `typst watch` PID juggling for the markdown side (Typst now handles the dependency).

**Retained** (do not drop): the bash frontmatter reader (`extract_template_from_metadata`),
`read_config`, and the path/`@package` resolution in `resolve_template` — reused nearly verbatim.

## Dependencies

- **Required:** `typst` — **targets 0.15** (latest). Uses no 0.15-only features, so it also runs
  on 0.14.2. Verified empirically on 0.14.2 (the version currently available via the Omarchy
  stable mirror; 0.15 is in upstream Arch and will arrive once the mirror promotes it).
- **Fetched automatically by typst:** `@preview/cmarker:0.1.8` (downloaded on first compile).
- **Optional fonts:** Equity / Concourse / Triplicate (Butterick). Fallbacks built in.
- **Removed:** `pandoc`, `inotify-tools`.

## Testing checklist

- [ ] `compile` with no output → driver `.<stem>.mdtypst.typ` produced beside the `.md`.
- [ ] `compile` with `.pdf` output → multi-page PDF.
- [ ] A hand-written `<stem>.typ` is never overwritten by the generated driver.
- [ ] `watch` → single `typst watch`; editing the `.md` triggers recompile.
- [ ] Default template renders; article mode (`show-cover: false`, no scaffolding) renders.
- [ ] Custom `-t ./mytemplate.typ` (exports `template` with `..rest` sink) renders.
- [ ] `@namespace/pkg:ver/file.typ` template resolves.
- [ ] Frontmatter wiring: cover/TOC, letterhead, confidentiality footer, signature, appendix, bibliography.
- [ ] Frontmatter paths (`bibliography`, `appendix`, images) resolve relative to the `.md`.
- [ ] Inline raw-typst citation renders as a footnote; unknown key fails the compile clearly.
- [ ] Non-`.pdf` output (e.g. `.html`) is rejected with a clear message.
- [ ] `init` scaffolds a document that compiles.
- [ ] `check` reports missing Butterick fonts.
- [ ] Smoke test passes with Butterick fonts absent (fallback path); CI green.
- [ ] Error handling: missing `.md`, bad template, invalid subcommand.

## Resolved (was: open questions)

- **cmarker API / YAML types / `..rest` spread** — verified empirically by spike (see Generated
  driver). No longer open.
- **Driver location & path semantics** — pinned: driver beside the `.md` as `.<stem>.mdtypst.typ`,
  gitignored; frontmatter paths relative to the `.md`.
- **HTML export** — cut from v1; non-`.pdf` output rejected.
- **base/report split** — collapsed to one parameterized template.

## Remaining to confirm during implementation

- Exact document ordering with the show-rule-wraps-rest model — produce a concrete worked
  example yielding cover → TOC → body → signature → appendix → bibliography with correct
  headers/footers (the PDA cover uses its own `page()` + `pagebreak()`; confirm composition).
- Whether the generated driver should be cleaned up on `compile`-with-output, or always left
  beside the `.md` (default: leave it, gitignored).
```
