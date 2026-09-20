# mdtypst

**Markdown → PDF** via [Typst](https://typst.app/) and [cmarker](https://typst.app/universe/package/cmarker/).

Write documents in Markdown with YAML frontmatter. mdtypst generates a thin Typst driver that uses cmarker to parse your Markdown at compile time, applies a parameterized template, and produces a polished PDF.

```
Markdown (.md)  →  [mdtypst generates .<stem>.mdtypst.typ driver]  →  [typst compile/watch]  →  PDF
```

## Quick start

```bash
# Scaffold a starter document
mdtypst init report.md

# Edit it, then compile
mdtypst compile report.md report.pdf

# Or watch and auto-recompile on save
mdtypst watch report.md report.pdf

# Or live-preview in the browser (requires tinymist)
mdtypst preview report.md
```

## Installation

### macOS (Homebrew)

```bash
brew install --cask phren0logy/tap/mdtypst
```

### Arch Linux (AUR)

```bash
yay -S mdtypst-bin
# or: paru -S mdtypst-bin
```

### Go toolchain

```bash
go install github.com/phren0logy/mdtypst@latest
```

### Runtime dependency

All installation methods require **typst** to be installed separately and on your `PATH`:

```bash
# macOS
brew install typst

# Arch Linux
sudo pacman -S typst

# Other: see https://github.com/typst/typst/releases
```

Optionally, install [tinymist](https://github.com/Myriad-Dreamin/tinymist) for `mdtypst preview` (live browser preview):

```bash
# macOS
brew install tinymist

# Arch Linux
sudo pacman -S tinymist
```

## First run

On first use, mdtypst installs its bundled template package into Typst's local package directory — `~/.local/share/typst/packages/local/mdtypst/<version>/` on Linux (or `$XDG_DATA_HOME` if set), `~/Library/Application Support/typst/packages/local/mdtypst/<version>/` on macOS, or `$TYPST_PACKAGE_PATH/local/mdtypst/<version>/` if that variable is set.

Every later run compares the installed files against the ones the binary carries and rewrites them only when they differ, so upgrading mdtypst always leaves a template the binary can actually compile against. The comparison is on content, not on the version directory's existence: a template change that ships without a version bump would otherwise be kept silently, and the resulting error names the generated driver rather than the template (this happened — see `appendix()` in TEMPLATE_GUIDE.md). When it does rewrite, it says so on stderr; when it finds the package current it writes nothing and stays quiet. `mdtypst check` reports the package's location, version, and whether it is current — as of after that automatic refresh, so a `stale` verdict there means the refresh itself could not be applied (an unwritable package directory, most likely).

Two consequences worth knowing:

- **The installed package is a managed mirror of the binary, not a customization surface.** Hand edits to the installed files are reverted on the next run. To customize, copy the package (or just the template) somewhere of your own and point `template:` at the copy — see TEMPLATE_GUIDE.md.
- Files you add to that directory that the bundle does not carry are left alone; the refresh replaces what it ships and deletes nothing else.

The driver Typst files import `@preview/cmarker:0.1.8`. Typst fetches this package from Typst Universe automatically on first compile (internet required). Subsequent runs work offline once the package is cached.

## Commands

```
mdtypst compile <input.md> [output.pdf] [-t template] [-- typst-args]
mdtypst watch   <input.md> [output.pdf] [-t template] [-- typst-args]
mdtypst preview <input.md> [-t template] [-- tinymist-args]
mdtypst init    [output.md]
mdtypst check
```

| Command | What it does |
|---------|-------------|
| `compile` | Generate a driver `.typ` and, if an output path is given, compile it to PDF |
| `watch` | Generate a driver and run `typst watch` (edit the `.md`; PDF updates automatically) |
| `preview` | Generate a driver and run `tinymist preview` — a live browser preview that re-renders on every save of the `.md` |
| `init` | Scaffold a starter document and generate its driver (interactive on a TTY, non-interactive otherwise) |
| `check` | Report the bundled template package's state (installed, current, where) and whether the preferred fonts are installed |

**Options (compile, watch, and preview):**
- `-t, --template FILE` — custom template (path or `@namespace/package:version`)
- `-- <args>` — pass remaining arguments to typst (e.g., `-- --open` to open the PDF), or to tinymist for `preview` (e.g., `-- --open` to open the browser)

`preview` requires [tinymist](https://github.com/Myriad-Dreamin/tinymist) on your `PATH` (`brew install tinymist` / `pacman -S tinymist`).

**Note on `--root`:** Assets referenced in your document (images, bibliography files, etc.) must live at or below the directory containing the `.md` file. mdtypst sets `--root` to the document directory automatically. You cannot reference files above the document root.

Only `.pdf` output is supported. HTML output is out of scope.

## Live preview and editor integration

There are two ways to see changes as you write.

### Watch → PDF viewer

`mdtypst watch report.md report.pdf` recompiles the PDF on every save. Open the PDF in a viewer that reloads on change (zathura, Evince, Okular, Preview.app, sioyek) and tile it next to your editor. `-- --open` opens your default viewer once at startup.

### Browser preview via tinymist

`mdtypst preview report.md -- --open` runs [tinymist](https://github.com/Myriad-Dreamin/tinymist)'s incremental preview: a browser page that re-renders on every save — faster feedback than a full PDF compile, no PDF file needed.

This works because the generated driver is self-contained: the markdown basename is baked in as a `sys.inputs` default, so any tool that can compile a `.typ` file (plain `typst compile`, `tinymist preview`, editor-integrated previews) can compile the driver with no `--input` configuration. An explicit `--input mdfile=...` still overrides it.

#### Zed

Install the **Typst** extension (which runs tinymist as its language server) and enable tinymist's background preview in `settings.json`:

```jsonc
"lsp": {
  "tinymist": {
    "initialization_options": {
      "preview": { "background": { "enabled": true } }
    }
  }
}
```

Workflow:

1. Make sure the driver exists: `mdtypst init` writes it alongside new documents; for a pre-existing `.md`, run `mdtypst compile report.md` once.
2. Open `.report.mdtypst.typ` in Zed so the preview targets it (the driver is dot-hidden — open it by name).
3. Open `http://127.0.0.1:23635` in your browser and tile it beside Zed.
4. Edit the `.md`; every save re-renders the preview. Zed autosave (`"autosave": "on_focus_change"`) makes this feel live.

**Alternative: a Zed task (no extension config needed).** Add to `~/.config/zed/tasks.json` (global) or `.zed/tasks.json` (per-project):

```json
[
  {
    "label": "mdtypst preview",
    "command": "mdtypst preview \"$ZED_FILE\" -- --open",
    "reveal": "never",
    "allow_concurrent_runs": false
  }
]
```

With the `.md` focused, run it via `task: spawn` from the command palette — it generates the driver and opens the browser preview in one step, for any document. To bind it to a key, add to `keymap.json`:

```json
[
  {
    "context": "Editor",
    "bindings": {
      "ctrl-shift-r": ["task::Spawn", { "task_name": "mdtypst preview" }]
    }
  }
]
```

The same pattern works for the PDF flow with `mdtypst watch \"$ZED_FILE\" \"$ZED_DIRNAME/$ZED_STEM.pdf\"`.

#### VS Code

The [Tinymist Typst extension](https://marketplace.visualstudio.com/items?itemName=myriad-dreamin.tinymist) previews `.typ` files in an editor panel. Open the `.<stem>.mdtypst.typ` driver and run **Typst Preview** — edits to the `.md` are picked up on save via the driver's `read()` dependency.

**Caveat (all editors):** click-to-jump between preview and source maps to the *driver*, not your Markdown — cmarker renders the Markdown at compile time, so there are no Markdown source positions to jump to.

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
  logo: logo.png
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
| `template` | string | Path or `@namespace/pkg:version` to a custom template. Omit → bundled default. |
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
| `subject` | string | Person the document is about. Shown on the cover and in the running header, in place of the author. Omit → the author is used |
| `show-author` | bool | Show the Author row on the cover. Default `true`. `false` hides it while `author` still sets PDF metadata and the running header |
| `section-page-breaks` | bool | Start every level-1 heading on a new page. Default `false`. Butterick recommends it for long documents; wrong for letters |
| `appendix-title` | string | Heading for the appendix. Default `Appendix: Sources of Information` |
| `vars` | list | Fillable template variables (see [Template variables](#template-variables) below) |

Path values (`bibliography`, `appendix`, `letterhead.logo`) are relative to the `.md` file.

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
  - name: attorney
    prompt: "Retaining attorney"
    required: true
---

Re: {{case}}

My rate is ${{rate}} per hour, retained by {{attorney}}.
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
| `--strict-fonts` | Exit non-zero if a typographic role resolved to no installed font, or a font diagnostic could not be read. See [Fonts](#fonts). |
| `--require-font NAME` | Exit non-zero if that exact family was unavailable (repeatable). See [Fonts](#fonts). |

`{{today}}` is always available (`July 20, 2026`) without being declared, but
only in documents that declare at least one `vars:` entry — a document with no
`vars:` block leaves a literal `{{today}}` untouched.

`{{today-iso}}` is a second always-available variable, rendered `2026-07-21`
instead of `{{today}}`'s `July 20, 2026`, following the exact same rules.
Prefer it for output-path prefixes: `{{today}}` slugs to `July-21-2026`,
which doesn't sort chronologically in a file listing, while `{{today-iso}}`
slugs to `2026-07-21`, which does.

Leaving a form field empty keeps the declared default rather than blanking it;
the only way to force a blank value for a variable with a `default:` is
`--var name=`.

Add `required: true` to a `vars:` entry (also accepts `"true"`, `yes`, `on`,
and the false-y equivalents `false`/`no`/`off`, case-insensitively) to demand
a non-empty value: from a non-empty `default:`, a non-empty `--var
name=value`, or a non-empty interactive answer. On a TTY, the form refuses to
submit a blank answer for a required field that has no default (a blank
answer is still fine when a non-empty default is set — it just keeps the
default). Without a TTY (`--no-input`, or piped input/output), a required
variable left empty fails the command with `missing required variable(s):
attorney, case` before typst ever runs, so no PDF is produced. An explicit
`--var name=` (an empty override) on a required variable is always an error —
asking for it to be required means an explicitly blank value doesn't get to
slide through either.

A few rules worth knowing:

- **Blank values become a fill-in-by-hand underline** in the PDF, so you can
  generate a letter and pen in the last details.
- **Values are literal text.** `Smith *v.* Jones` renders with visible
  asterisks rather than italics.
- **Double-quote frontmatter placeholders** — `title: "{{case}}"`, not
  `title: {{case}}` and not single-quoted `title: '{{case}}'`. This is what
  keeps a caption like `In re: Estate` from breaking the YAML; single quotes
  look like they'd work but corrupt the value instead (see Known limitations).
- **An undeclared `{{foo}}`** is left in the document as-is, with a warning.
- **A declared variable never referenced anywhere in the document** triggers a
  "declared but never used" warning — but "used" means more than a `{{name}}`
  placeholder. A document can consume a value another way, e.g. reading
  `sys.inputs` directly in a raw-typst block, so the bare variable name
  appearing anywhere in the document body as a whole word (word-boundary
  matched, so a variable named `rate` isn't falsely "used" just because
  `corporate` appears somewhere) also counts. The frontmatter's own `vars:`
  declaration is excluded from this scan, so a variable's name doesn't
  trivially match its own declaration line.

Known limitations:

- **Placeholders inside code spans and fenced code blocks are not supported.**
  Substitution happens before Markdown is parsed, so a value there is still
  Markdown-escaped and its backslashes become visible.
- **`|` and `&` are not escaped.** A value containing `|` inside a table row
  will split the cell; a value containing `&amp;` decodes to `&`.
- **List markers are not escaped.** A value beginning `- ` or `1. ` at the
  start of a line becomes a Markdown bullet or numbered-list item instead of
  literal text.
- **Single-quoted frontmatter scalars are not escaped correctly.** Values are
  escaped for a *double*-quoted YAML scalar; inside single quotes
  (`title: '{{case}}'`) that escaping is wrong and can silently corrupt a
  value containing `"` or `\`. `mdtypst` warns on this for plain scalars,
  single-quoted list items (`- '...{{case}}...'`), and single-quoted scalars
  nested in a same-line flow mapping (`{ name: '...{{case}}...' }`) — but the
  detector is a heuristic line scan, not a YAML parser, so it cannot see a
  folded or multi-line single-quoted scalar. Always prefer double quotes.

### Placeholders in the output path

`compile` and `watch` also accept `{{name}}` placeholders in the output path
(`preview` has no output path, so this doesn't apply there):

```bash
mdtypst compile engagement-letter.md "~/Desktop/{{today-iso}}-{{case}}.pdf"
#   prompts: Re: (case caption) > In re: Estate of O'Brien, No. 24CV-1138
#   writes:  ~/Desktop/2026-07-21-In-re-Estate-of-OBrien-No-24CV-1138.pdf
```

Use `{{today-iso}}` rather than `{{today}}` for a date prefix like this one —
it sorts chronologically in a file listing; `{{today}}` (`July-21-2026` once
slugged) does not.

This is what lets a value you only typed into the interactive form — never
passed as `--var`, which lands in shell history — name the output file. A
leading `~` is expanded for you (quoting the path to protect the `{{`/`}}`
from your shell also stops the shell from expanding `~` itself).

Each value is **slugged** before it lands in the path — stricter than the
body/frontmatter rules above, because this one has to be filesystem-safe:

- Anything that isn't an ASCII letter, digit, space, hyphen, or underscore is
  removed. That drops `'`, `,`, `:`, `.`, `/`, and `\`, so a value can't
  introduce a path separator or a `..` traversal segment — a case caption of
  `../../etc/passwd` slugs to `etcpasswd`, not a directory escape.
- Runs of whitespace collapse to a single hyphen; runs of hyphens collapse to
  one; leading/trailing hyphens are trimmed.
- Case is preserved (not a lowercasing slugify). Non-ASCII letters (`é`,
  `日本`, …) are removed rather than transliterated.

Worked example: `In re: Estate of O'Brien, No. 24CV-1138` becomes
`In-re-Estate-of-OBrien-No-24CV-1138`.

Two things fail loudly here that don't in the document body:

- **An undeclared `{{foo}}`** in the output path is always an error (it names
  the placeholder and lists the declared variables) — unlike in the body,
  where it's left as-is with a warning.
- **An empty value, or one that slugs to empty** (e.g. `...`), fails with
  `cannot build output path: variable "case" is empty` instead of silently
  truncating the filename.

`{{today}}` and `{{today-iso}}` work in the output path like any other
variable, subject to the same rule as everywhere else: each is only injected
when the document declares at least one `vars:` entry.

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
4. Bundled `@local/mdtypst` package (installed on first run)

## Custom templates

A custom template must export a `template` function:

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
| Headings | Concourse OT 3 | Source Sans 3 / Arial |
| Cover title | Concourse 6 Caps | Source Sans 3 / Arial |
| Monospace | Triplicate OT B | Courier New |

Documents compile correctly with fallbacks. Run `mdtypst check` to see which fonts are missing.

Source Sans 3 sits ahead of Arial in both sans chains because typst embeds no
proportional sans of its own, and because it is the only entry in either sans
chain with real small caps. Typst does not synthesize small caps: a face without
`smcp` renders `smallcaps()` as ordinary tracked-out lowercase, silently, and
neither Arial nor `Concourse 6 Caps` has the feature. It is not installed by any
operating system — a host that wants this tier supplies the family itself, for
instance on typst's `--font-path` or `TYPST_FONT_PATHS`.

### Emphasis inside a heading loses its small caps on the Source Sans 3 tier

Source Sans 3's Italic and Semibold Italic carry no `smcp` at all; the tag is
absent from GSUB. So when the sans chain has fallen through to Source Sans 3, a
markdown heading containing `*emphasis*` renders that one word as ordinary
italic lowercase in the middle of a line of small caps. Nothing else in the
bundled template uses sans italic, and no other tier is affected. Avoid emphasis
inside headings if the document may be produced on a machine without Concourse.

### Font substitution is reported, never silent

Typst does not fail when a font is missing. It walks the chain, uses the first
family it can find — or one of its own embedded faces if it finds none — and
exits 0. The only trace is a warning per unresolvable family on stderr.

`mdtypst compile` collects those warnings and prints one deduplicated line:

```
fonts: typst did not find "courier new", "georgia", "times new roman", "arial" — each font list falls through to its next entry; run `mdtypst check` to see which roles resolved
```

This line is normal. The template's chains name Windows and macOS faces on
purpose, so some entry is unavailable on every machine. It is an observation,
not an alarm — and deliberately not a verdict, because typst's output cannot
support one: **a chain where nothing resolved produces exactly the same
warnings as a chain whose fallback worked.** Neither the number of lines nor
the names in them tell you whether the document came out right.

Two questions *can* be answered exactly, and each has a flag.

#### `--strict-fonts` — did a typographic role resolve to nothing?

```bash
mdtypst compile report.md report.pdf --strict-fonts
```

Exits non-zero if any role (Body, Headings, Cover title, Monospace) has no
installed font, which is the question a pipeline compiling a document someone
signs actually asks. It is answered from `typst fonts`, not from the warning
text, so the normal line above never trips it: on a machine with the MBType
faces installed, `--strict-fonts` passes.

It also refuses if a font-related diagnostic could not be parsed. The family
list is built by matching typst's wording; if a release rephrases it the list
silently empties, and a gate that read that as "nothing wrong" would fail open
into the exact defect this reporting exists to prevent. Unreadable lines are
quoted in the error so the parser can be fixed.

The role table describes the *bundled* template's chains, so with `-t` it does
not apply. `--strict-fonts` says so and checks only the readability rule — this
is a question mdtypst does not answer today, not one that cannot be answered
([#8](https://github.com/phren0logy/mdtypst/issues/8) sketches how).

#### `--require-font NAME` — was this exact family available?

```bash
mdtypst compile report.md report.pdf --require-font "Equity OT A" --require-font "Concourse OT 3"
```

Repeatable. Exits non-zero if typst could not find that family. It needs no
knowledge of the template, so it is the gate for a custom one. Like
`--strict-fonts`, it refuses outright if a font diagnostic could not be parsed,
rather than reading an empty family list as "the family was there".

#### `--allow-unmeasured-typst`

`--require-font`, and `--strict-fonts` under `-t`, read only what mdtypst could
parse out of typst's diagnostics. There is no second source underneath them, so
if a typst release rephrases one noun those gates go *silent* rather than
degrading — measured: `unknown font family:` → `unknown face:` and both lists
come back empty. No vocabulary list wins that race.

So those two gates refuse outright on a typst release whose diagnostic wording
mdtypst has not measured. Pin typst to the measured series, or pass
`--allow-unmeasured-typst` to accept the risk explicitly — which, unlike a
constant quietly bumped in this repo, shows up in a CI log.

`--strict-fonts` on the bundled template only *notes* an unmeasured version,
because there it has the installed-font check underneath it: a rewording
degrades that gate to a sound check rather than to silence.

A rejected document is never left at the output path: typst compiles to a
scratch file beside the destination and it is moved into place only once the
compile and the gates have passed.

## Limitations

- **Math is not supported in v1.** cmarker does not render inline (`$...$`) or display (`$$...$$`) math — such text passes through literally as plain text. No MathJax, MiTeX, or Typst math integration is wired. If your document needs math, use a raw Typst file instead.

## Configuration

Create `~/.config/mdtypst/config.toml` to set a default template:

```toml
template = "~/templates/default.typ"
```

See `config.toml.example` for all options.

## License

MIT — see [LICENSE](LICENSE).

The bundled Typst template (`templates/`) is MIT under the same terms; no font
files are distributed with mdtypst. The MBType faces named by the default
template (Equity, Concourse, Triplicate) are Matthew Butterick's commercial
fonts and must be licensed and installed separately — mdtypst only asks Typst
for them by name.

Every module in the dependency tree is MIT, BSD-2/3-Clause, or Apache-2.0
(`github.com/spf13/cobra`, `gopkg.in/yaml.v3`, and — on Windows builds —
`github.com/inconshreveable/mousetrap`). Nothing is copyleft.
