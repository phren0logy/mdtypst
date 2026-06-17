# mdtypst v2 (cmarker rewrite) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace mdtypst's Pandoc pipeline with a cmarker-based one that renders Markdown to PDF via a generated Typst driver, using a single parameterized Butterick-typography template derived from the PDA report.

**Architecture:** The bash CLI resolves a template, writes a tiny driver `.typ` beside the `.md` that does `cmarker.render-with-metadata(read("doc.md"))` and applies the template show-rule, then runs `typst compile`/`typst watch`. Watch is a single `typst watch` (Typst tracks the `read()` dependency). The template is one Typst function whose report scaffolding (cover, footer, signature, appendix) is parameter-driven.

**Tech Stack:** Bash, Typst (target 0.15, verified on 0.14.2), `@preview/cmarker:0.1.8`. Tests are dependency-free bash scripts; `pdfinfo` (poppler) used opportunistically for page-count assertions.

## Global Constraints

- Target `typst` **0.15**; use no 0.15-only features (must also run on 0.14.2). Verify locally on 0.14.2.
- Pin `@preview/cmarker:0.1.8` in every generated driver.
- Driver file is **always** written beside the `.md`, named `.<stem>.mdtypst.typ`; never overwrite a hand-written `<stem>.typ`.
- All frontmatter file paths (`bibliography`, `appendix`, `image`) are relative to the `.md`.
- Frontmatter is **kebab-case**; the template signature uses kebab-case param names and a mandatory `..rest` sink.
- Templates export `#let template(<named-params>, ..rest, body)`.
- Helpers `signature-block` / `appendix` are always imported from the bundled `templates/lib.typ`.
- Fonts: primary Equity OT A / Concourse OT 3 / Triplicate OT B, with fallbacks Georgia/Arial/Courier New built in. Documents must render (degraded) without the commercial fonts.
- No `pandoc`, no `inotify-tools`, no math (`mitex`), no HTML output (reject non-`.pdf`).
- Commit messages end with the project's Co-Authored-By trailer.

---

## File Structure

- `templates/lib.typ` — **create.** Typography constants, font lists, default confidentiality text, helpers `signature-block`, `appendix`, `insert-break-hints`.
- `templates/template.typ` — **create.** The parameterized `template(...)` show function + private cover/header helpers. Imports `lib.typ`.
- `templates/starter.md` — **create.** Canonical starter scaffold copied by `mdtypst init`.
- `mdtypst` — **rewrite.** New command dispatch (compile/watch/init/check), driver generation, font preflight. Retains `resolve_template`, `read_config`, `extract_template_from_metadata`, `command_exists` from the current script.
- `examples/report.md`, `examples/references.bib`, `examples/sources.txt` — **create.** Showcase document + its referenced files.
- `test/helpers.sh` — **create.** Minimal bash assertion helpers + stub-typst builder.
- `test/test_compile.sh`, `test/test_output.sh`, `test/test_watch.sh`, `test/test_init.sh`, `test/test_check.sh` — **create.** CLI behavior tests.
- `test/smoke.sh` — **create.** Compiles `examples/report.md`, asserts exit 0 + multi-page PDF.
- `.github/workflows/ci.yml` — **create.** Installs typst, runs smoke test.
- `.gitignore` — **modify.** Add generated-driver pattern.
- `README.md`, `TEMPLATE_GUIDE.md`, `CLAUDE.md`, `config.toml.example` — **modify/replace.** Reflect cmarker pipeline.
- `template.typ` (old pandoc template at repo root), `example.md` — **delete** in the final task.

---

### Task 1: Typst typography library (`templates/lib.typ`)

**Files:**
- Create: `templates/lib.typ`
- Test: `templates/_t1_test.typ` (scratch, deleted at end of task)

**Interfaces:**
- Produces (consumed by Task 2 and the driver): `body-font`, `heading-font`, `title-font`, `mono-font` (arrays of font-name strings); `link-color`, `header-gray` (color); `margin-x`, `margin-top`, `margin-bottom`, `caps-tracking`, `footer-tracking`, `signature-line-thickness` (lengths); `default-confidentiality` (content); `signature-block(name: str, credentials: array) -> content`; `appendix(file-path: str, subtitle: str) -> content`; `insert-break-hints(text: str) -> str`.

- [ ] **Step 1: Write the failing test**

Create `templates/_t1_test.typ`:

```typst
#import "lib.typ": signature-block, appendix, body-font, default-confidentiality
#set text(font: body-font)
#default-confidentiality
#signature-block(name: "Dr. Test", credentials: ("Cred A", "Cred B"))
#appendix("sources.txt")
```

Create `templates/sources.txt` with two lines:

```
some_long_File_Name.pdf
AnotherPascalCaseFile.docx
```

- [ ] **Step 2: Run test to verify it fails**

Run: `typst compile templates/_t1_test.typ /tmp/t1.pdf`
Expected: FAIL — `templates/lib.typ` does not exist (`file not found`).

- [ ] **Step 3: Write the implementation**

Create `templates/lib.typ`:

```typst
// mdtypst shared library: typography constants, fonts, and report helpers.
// Typography follows Matthew Butterick's Practical Typography.

// ---- Colors ----
#let link-color = rgb("#0563C1")
#let header-gray = rgb("#808080")

// ---- Typography constants ----
#let margin-x = 1.5in
#let margin-top = 1in
#let margin-bottom = 1.25in
#let caps-tracking = 0.08em
#let footer-tracking = 0.03em
#let signature-line-thickness = 0.4pt

// ---- Fonts (primary first, then fallbacks) ----
#let body-font = ("Equity OT A", "Equity A", "Georgia", "Times New Roman")
#let heading-font = ("Concourse OT 3", "Concourse 3", "Arial")
#let title-font = ("Concourse OT 6", "Concourse 6", "Arial")
#let mono-font = ("Triplicate OT B", "Triplicate B", "Courier New")

// ---- Default confidentiality footer text (generic) ----
#let default-confidentiality = [
  CONFIDENTIAL: This document contains confidential information. Further disclosure
  is prohibited without specific consent or as otherwise legally permissible.
]

// ---- Signature block ----
#let signature-block(name: "", credentials: ()) = {
  block(breakable: false)[
    #v(2em)
    #line(length: 2.5in, stroke: signature-line-thickness)
    #name \
    #for credential in credentials {
      [#credential \ ]
    }
  ]
}

// ---- Filename break hints (underscores, hyphens, camelCase, acronyms) ----
#let insert-break-hints(text) = {
  let is-uppercase(char) = { char == upper(char) and char != lower(char) }
  let is-lowercase(char) = { char == lower(char) and char != upper(char) }

  let after-delimiters = text
    .replace("_", "_\u{200B}")
    .replace("-", "-\u{200B}")

  let chars = after-delimiters.codepoints()
  let result = ""
  for i in range(chars.len()) {
    let current = chars.at(i)
    result += current
    if i < chars.len() - 1 {
      let next = chars.at(i + 1)
      if is-lowercase(current) and is-uppercase(next) {
        result += "\u{200B}"
      }
      if is-uppercase(current) and is-uppercase(next) {
        if i < chars.len() - 2 {
          let char-after-next = chars.at(i + 2)
          if is-lowercase(char-after-next) { result += "\u{200B}" }
        }
      }
    }
  }
  result
}

// ---- Appendix: file list in three columns ----
#let appendix(file-path, subtitle: "Sources of Information") = {
  pagebreak()
  let file-content = none
  let read-error = false
  if type(file-path) != str { read-error = true } else { file-content = read(file-path) }

  if read-error or file-content == none or file-content.trim() == "" {
    heading(level: 1)[Appendix — #subtitle]
    text(fill: red)[Error: File is empty or could not be read: #file-path]
  } else {
    let file-lines = file-content.split("\n").filter(line => line.trim() != "")
    if file-lines.len() == 0 {
      heading(level: 1)[Appendix — #subtitle]
      text(fill: red)[Error: File contains no valid entries: #file-path]
    } else {
      heading(level: 1)[Appendix — #subtitle]
      columns(3, gutter: 1em)[
        #set text(font: mono-font, size: 8pt)
        #set list(indent: 1em)
        #for filename in file-lines {
          list[#insert-break-hints(filename)]
        }
      ]
    }
  }
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd templates && typst compile _t1_test.typ /tmp/t1.pdf && cd ..`
Expected: PASS (exit 0, `/tmp/t1.pdf` produced). Font-fallback warnings on stderr are expected and fine.

- [ ] **Step 5: Clean up scratch files and commit**

```bash
rm templates/_t1_test.typ templates/sources.txt /tmp/t1.pdf
git add templates/lib.typ
git commit -m "feat: add Typst typography library and report helpers

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 2: Parameterized template (`templates/template.typ`)

**Files:**
- Create: `templates/template.typ`
- Test: `templates/_t2_test.typ` (scratch, deleted at end of task)

**Interfaces:**
- Consumes: everything from `templates/lib.typ` (Task 1).
- Produces (consumed by the driver in Task 3): `template(title: none, author: none, date: none, show-cover: false, show-toc: false, toc-depth: none, confidentiality: none, letterhead: none, ..rest, body) -> content`. Used as `#show: template.with(..meta)`. `confidentiality`: `none` → default text, `false` → no footer, string/content → custom. `letterhead`: `none` or dict with optional keys `name`, `contact` (str/array), `address` (str/array), `services` (array), `logo` (path).

- [ ] **Step 1: Write the failing test**

Create `templates/_t2_test.typ`:

```typst
#import "template.typ": template
#show: template.with(
  title: "Sample Report",
  author: ("Alice", "Bob"),
  date: "2026-06-17",
  show-cover: true,
  show-toc: true,
  toc-depth: 2,
  letterhead: (name: "Acme Forensics", contact: ("555-1234",), services: ("Service A", "Service B")),
)

= First Heading
Some body text with a #link("https://example.com")[link].

== Subsection
#quote[A quoted passage.]

= Second Heading
More content to force multiple pages. #lorem(400)
```

- [ ] **Step 2: Run test to verify it fails**

Run: `typst compile templates/_t2_test.typ /tmp/t2.pdf`
Expected: FAIL — `templates/template.typ` does not exist.

- [ ] **Step 3: Write the implementation**

Create `templates/template.typ`:

```typst
#import "lib.typ": *

// Normalize an author value (string | array | none) to an array of strings.
#let _as-author-array(author) = {
  if author == none { () }
  else if type(author) == str { (author,) }
  else if type(author) == array { author.map(a => if type(a) == str { a } else { repr(a) }) }
  else { () }
}

#let _authors-inline(author) = _as-author-array(author).join(", ")
#let _first-author(author) = {
  let a = _as-author-array(author)
  if a.len() > 0 { a.first() } else { "" }
}

// A string (possibly multi-line) or array → array of lines.
#let _as-lines(v) = {
  if type(v) == array { v }
  else if type(v) == str { v.split("\n") }
  else { () }
}

#let _letterhead-column(lh) = [
  #if "logo" in lh and lh.at("logo") != none [
    #image(lh.at("logo"), width: 100%)
    #v(0.5em)
  ]
  #text(size: 8pt)[
    #if "name" in lh [#text(weight: "bold")[#lh.at("name")] \ ]
    #if "contact" in lh [#for line in _as-lines(lh.at("contact")) [#line \ ]]
    #if "address" in lh [#v(0.4em) #for line in _as-lines(lh.at("address")) [#line \ ]]
    #if "services" in lh and lh.at("services") != none [
      #v(0.4em)
      #text(size: 7.5pt)[#for s in lh.at("services") [• #s \ ]]
    ]
  ]
]

#let _title-column(title, author, date, show-toc, toc-depth) = [
  #text(font: title-font, size: 24pt, weight: "bold", tracking: 0.05em)[
    #smallcaps(if title == none { "" } else { title })
  ]
  #v(0.8em)
  #grid(
    columns: (auto, 1fr), column-gutter: 1em, row-gutter: 0.3em,
    ..if author != none { (text(weight: "bold")[Author], [#_authors-inline(author)]) } else { () },
    ..if date != none { (text(weight: "bold")[Date], [#date]) } else { () },
  )
  #v(0.8em)
  #if show-toc [
    #text(font: heading-font, size: 13pt, weight: "semibold", tracking: caps-tracking, features: ("smcp",))[Contents]
    #v(0.3em)
    #outline(title: none, indent: auto, depth: toc-depth)
  ]
]

#let template(
  title: none,
  author: none,
  date: none,
  show-cover: false,
  show-toc: false,
  toc-depth: none,
  confidentiality: none,
  letterhead: none,
  ..rest,
  body,
) = {
  set document(
    title: if title == none { "" } else { title },
    author: _as-author-array(author),
  )

  set text(font: body-font, size: 12pt, lang: "en", kerning: true, ligatures: true)
  set par(justify: false, leading: 0.6em, spacing: 1.0em)

  let conf-content = if confidentiality == false { none } else if confidentiality == none { default-confidentiality } else { [#confidentiality] }

  set page(
    paper: "us-letter",
    margin: (top: margin-top, bottom: margin-bottom, left: margin-x, right: margin-x),
    footer: if conf-content == none { none } else {
      place(center + horizon, text(size: 8pt, font: heading-font, tracking: footer-tracking, fill: header-gray, conf-content))
    },
    footer-descent: 0.5in,
  )

  set heading(numbering: none)
  show heading.where(level: 1): it => block(sticky: true)[
    #v(1em)
    #text(font: heading-font, size: 12.5pt, weight: "semibold", tracking: caps-tracking, features: ("smcp",), it.body)
    #v(0.3em)
  ]
  show heading.where(level: 2): it => block(sticky: true)[
    #v(0.8em)
    #text(font: heading-font, size: 12pt, weight: "regular", tracking: caps-tracking, features: ("smcp",), it.body)
    #v(0.15em)
  ]
  show heading.where(level: 3): it => block(sticky: true)[
    #v(0.5em)
    #text(font: heading-font, size: 11pt, weight: "regular", it.body)
    #v(0.1em)
  ]

  show link: it => text(fill: link-color, it)
  show quote: it => pad(left: 1.5em, right: 1.5em, block(
    stroke: (left: 0.5pt + black),
    inset: (left: 1em, rest: 0em),
    text(font: mono-font, size: 10pt, it.body),
  ))

  set bibliography(style: "chicago-notes")
  show bibliography: none

  if show-cover {
    if letterhead != none {
      grid(
        columns: (1.25in, 1fr), column-gutter: 0.4in,
        _letterhead-column(letterhead),
        _title-column(title, author, date, show-toc, toc-depth),
      )
    } else {
      _title-column(title, author, date, show-toc, toc-depth)
    }
    pagebreak()
  }

  set page(header: if not show-cover { none } else {
    context pad(right: -0.5in)[
      #align(right)[
        #text(font: heading-font, fill: header-gray, size: 8pt)[
          #_first-author(author) \
          #if date != none [#date \ ]
          Page #counter(page).display() of #counter(page).final().first()
        ]
      ]
    ]
  }, header-ascent: 0.25in)

  body
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd templates && typst compile _t2_test.typ /tmp/t2.pdf && cd ..`
Expected: PASS (exit 0). If `pdfinfo` is available, `pdfinfo /tmp/t2.pdf | grep -E '^Pages:'` should report ≥ 2 pages (cover + body).

- [ ] **Step 5: Verify article mode (no scaffolding) compiles**

Append nothing; instead run a one-off inline check:

```bash
printf '#import "templates/template.typ": template\n#show: template.with(confidentiality: false)\n= Hi\nBody.\n' > templates/_t2b_test.typ
cd templates && typst compile _t2b_test.typ /tmp/t2b.pdf && cd ..
```
Expected: PASS (plain article: no cover, no footer).

- [ ] **Step 6: Clean up and commit**

```bash
rm templates/_t2_test.typ templates/_t2b_test.typ /tmp/t2.pdf /tmp/t2b.pdf
git add templates/template.typ
git commit -m "feat: add parameterized mdtypst template

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 3: CLI rewrite — driver generation + `compile` (no output)

**Files:**
- Modify: `mdtypst` (full rewrite of dispatch; retain helper functions)
- Create: `test/helpers.sh`
- Create: `test/test_compile.sh`

**Interfaces:**
- Retains verbatim from the current `mdtypst`: `command_exists` (current lines 117-120), `read_config` (122-161), `resolve_template` (163-251 — but its empty-template branch now returns `<script_dir>/templates/template.typ`), `extract_template_from_metadata` (82-115).
- Produces: `generate_driver <md_file> <template_path> <lib_path> -> echoes driver path`. Driver path = `<md_dir>/.<stem>.mdtypst.typ`. CLI `mdtypst compile <doc.md>` with no output writes the driver only.

- [ ] **Step 1: Write the test helper**

Create `test/helpers.sh`:

```bash
#!/bin/bash
# Minimal assertion helpers for mdtypst tests.
set -u
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MDTYPST="$ROOT/mdtypst"
_pass=0; _fail=0

assert_file()     { if [ -f "$1" ]; then _pass=$((_pass+1)); else echo "  FAIL: missing file $1 ($2)"; _fail=$((_fail+1)); fi; }
assert_no_file()  { if [ ! -e "$1" ]; then _pass=$((_pass+1)); else echo "  FAIL: file should not exist $1 ($2)"; _fail=$((_fail+1)); fi; }
assert_contains() { if grep -qF -- "$2" "$1"; then _pass=$((_pass+1)); else echo "  FAIL: $1 missing [$2] ($3)"; _fail=$((_fail+1)); fi; }
assert_success()  { if "$@" >/dev/null 2>&1; then _pass=$((_pass+1)); else echo "  FAIL: command failed: $*"; _fail=$((_fail+1)); fi; }
assert_failure()  { if "$@" >/dev/null 2>&1; then echo "  FAIL: command unexpectedly succeeded: $*"; _fail=$((_fail+1)); else _pass=$((_pass+1)); fi; }
finish()          { echo "  passed=$_pass failed=$_fail"; [ "$_fail" -eq 0 ]; }

# Create a stub `typst` (and `pdfinfo`) on PATH that logs args to $STUB_LOG.
# Usage: make_stub_typst <dir>; export PATH="<dir>:$PATH"
make_stub_typst() {
  local dir="$1"
  mkdir -p "$dir"
  cat > "$dir/typst" <<'STUB'
#!/bin/bash
echo "$@" >> "${STUB_LOG:-/dev/null}"
case "$1" in
  fonts) printf '%s\n' ${STUB_FONTS:-} ;;
  *) : ;;
esac
exit 0
STUB
  chmod +x "$dir/typst"
}
```

- [ ] **Step 2: Write the failing test**

Create `test/test_compile.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$work"

cat > doc.md <<'MD'
---
title: "T"
show-cover: true
---
# Hi
Body.
MD
echo "HANDWRITTEN" > doc.typ   # must never be clobbered

assert_success "$MDTYPST" compile doc.md
assert_file    ".doc.mdtypst.typ" "driver generated beside md"
assert_contains ".doc.mdtypst.typ" '@preview/cmarker:0.1.8' "driver pins cmarker"
assert_contains ".doc.mdtypst.typ" 'read("doc.md")' "driver reads the md by basename"
assert_contains ".doc.mdtypst.typ" 'template as doc' "driver imports template"
assert_contains "doc.typ" "HANDWRITTEN" "hand-written .typ untouched"
finish
```

- [ ] **Step 3: Run test to verify it fails**

Run: `bash test/test_compile.sh`
Expected: FAIL (old `mdtypst` produces `doc.typ` via pandoc / has no `.doc.mdtypst.typ`).

- [ ] **Step 4: Rewrite `mdtypst`**

Replace the entire file with the structure below. Copy the four retained functions verbatim from the current script (cited line ranges in Interfaces), changing only `resolve_template`'s empty-template branch to point at `templates/template.typ`:

```bash
#!/bin/bash
# mdtypst — Markdown → Typst (via cmarker) → PDF, with compile/watch/init/check.
set -e

RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; BLUE='\033[0;34m'; NC='\033[0m'
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LIB_TYP="$SCRIPT_DIR/templates/lib.typ"
DEFAULT_TEMPLATE="$SCRIPT_DIR/templates/template.typ"
CMARKER_VERSION="0.1.8"

command_exists() { command -v "$1" >/dev/null 2>&1; }

# --- RETAINED verbatim from previous script (adjust default branch only) ---
# read_config()                  (previous lines 122-161)
# extract_template_from_metadata (previous lines 82-115)
# resolve_template()             (previous lines 163-251); in the
#   "no template specified" branch, echo "$DEFAULT_TEMPLATE" instead of
#   "${script_dir}/template.typ".
# [paste those three functions here]

usage() {
  cat <<EOF
Usage: mdtypst <command> <input.md> [output.pdf] [options]

Commands:
  compile   Generate a Typst driver and optionally compile to PDF
  watch     Generate a driver and run a single 'typst watch'
  init      Scaffold a starter Markdown file
  check     Report whether the template's fonts are installed

Options:
  -t, --template FILE   Custom template (path or @package notation)
  -h, --help            Show this help
EOF
  exit 1
}

# Generate the driver .typ beside the markdown file. Echoes its path.
generate_driver() {
  local md_file="$1" template_path="$2" lib_path="$3"
  local md_dir md_base stem driver
  md_dir="$(cd "$(dirname "$md_file")" && pwd)"
  md_base="$(basename "$md_file")"
  stem="${md_base%.md}"
  driver="$md_dir/.${stem}.mdtypst.typ"
  cat > "$driver" <<EOF
// Generated by mdtypst — do not edit. Edit ${md_base} instead.
#import "@preview/cmarker:${CMARKER_VERSION}"
#import "${template_path}": template as doc
#import "${lib_path}": signature-block, appendix

#let (meta, body) = cmarker.render-with-metadata(
  read("${md_base}"),
  metadata-block: "frontmatter-yaml",
  scope: (image: (src, ..args) => image(src, ..args)),
)

#show: doc.with(..meta)
#body

#if "signature" in meta { signature-block(..meta.at("signature")) }
#if "appendix" in meta { appendix(meta.at("appendix")) }
#if "bibliography" in meta {
  bibliography(meta.at("bibliography"), style: "chicago-notes", title: none, full: false)
}
EOF
  echo "$driver"
}

# --- argument parsing ---
[ -z "${1:-}" ] && usage
case "$1" in -h|--help) usage;; esac
COMMAND="$1"; shift
case "$COMMAND" in compile|watch|init|check) ;; *) echo -e "${RED}Error: invalid command '$COMMAND'${NC}"; usage;; esac

# `check` takes no input file.
if [ "$COMMAND" = "check" ]; then
  check_fonts; exit $?
fi

INPUT_FILE=""; OUTPUT_FILE=""; TEMPLATE_FILE=""; TYPST_ARGS=()
while [ $# -gt 0 ]; do
  case "$1" in
    -t|--template) TEMPLATE_FILE="$2"; shift 2;;
    -h|--help) usage;;
    --) shift; TYPST_ARGS+=("$@"); break;;
    -*) TYPST_ARGS+=("$1"); shift;;
    *) if [ -z "$INPUT_FILE" ]; then INPUT_FILE="$1"; elif [ -z "$OUTPUT_FILE" ]; then OUTPUT_FILE="$1"; else echo -e "${RED}Error: unexpected argument '$1'${NC}"; usage; fi; shift;;
  esac
done

[ -z "$INPUT_FILE" ] && { echo -e "${RED}Error: no input file${NC}"; usage; }

if [ "$COMMAND" = "init" ]; then
  init_doc "$INPUT_FILE"; exit $?
fi

[ ! -f "$INPUT_FILE" ] && { echo -e "${RED}Error: input file '$INPUT_FILE' not found${NC}"; exit 1; }

# Resolve template: CLI flag > frontmatter > config > default.
TEMPLATE_TO_RESOLVE=""
if [ -n "$TEMPLATE_FILE" ]; then
  TEMPLATE_TO_RESOLVE="$TEMPLATE_FILE"
else
  M="$(extract_template_from_metadata "$INPUT_FILE")"
  if [ -n "$M" ]; then TEMPLATE_TO_RESOLVE="$M"; else TEMPLATE_TO_RESOLVE="$(read_config)"; fi
fi
RESOLVED_TEMPLATE="$(resolve_template "$TEMPLATE_TO_RESOLVE" "$INPUT_FILE")" || exit 1

case "$COMMAND" in
  compile) do_compile ;;
  watch)   do_watch ;;
esac
```

For this task, implement only `do_compile` for the no-output path (output path comes in Task 4) and stub the others so the script parses:

```bash
do_compile() {
  local driver
  driver="$(generate_driver "$INPUT_FILE" "$RESOLVED_TEMPLATE" "$LIB_TYP")"
  echo -e "${GREEN}Generated driver: $driver${NC}"
  if [ -n "$OUTPUT_FILE" ]; then
    echo "TODO: compile (Task 4)"   # replaced in Task 4
  fi
}
do_watch()    { echo "TODO: watch (Task 5)"; }
init_doc()    { echo "TODO: init (Task 6)"; }
check_fonts() { echo "TODO: check (Task 7)"; return 0; }
```

Make it executable: `chmod +x mdtypst`.

- [ ] **Step 5: Run test to verify it passes**

Run: `bash test/test_compile.sh`
Expected: PASS (`passed=5 failed=0`).

- [ ] **Step 6: Commit**

```bash
git add mdtypst test/helpers.sh test/test_compile.sh
git commit -m "feat: cmarker driver generation + compile (driver-only)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 4: `compile` with PDF output + HTML rejection

**Files:**
- Modify: `mdtypst` (`do_compile`)
- Create: `test/test_output.sh`

**Interfaces:**
- Consumes: `generate_driver`, `RESOLVED_TEMPLATE`, `LIB_TYP`, `OUTPUT_FILE`, `TYPST_ARGS` (Task 3).
- Produces: `mdtypst compile <md> <out.pdf>` → runs `typst compile <driver> <out.pdf>`. Non-`.pdf` output → exit 1 with a clear message before any typst call.

- [ ] **Step 1: Write the failing test**

Create `test/test_output.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$work"
cat > doc.md <<'MD'
---
title: "T"
show-cover: true
---
# Hi
#lorem(400)
MD

# Real compile (uses installed typst; downloads cmarker on first run).
assert_success "$MDTYPST" compile doc.md out.pdf
assert_file out.pdf "pdf produced"
# HTML output is rejected before invoking typst.
assert_failure "$MDTYPST" compile doc.md out.html
finish
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bash test/test_output.sh`
Expected: FAIL — `do_compile` only prints `TODO: compile`, so `out.pdf` is absent and `.html` is not rejected.

- [ ] **Step 3: Implement output compilation + HTML rejection**

Replace `do_compile` in `mdtypst`:

```bash
do_compile() {
  if [ -n "$OUTPUT_FILE" ]; then
    local ext="${OUTPUT_FILE##*.}"
    if [ "$ext" != "pdf" ]; then
      echo -e "${RED}Error: only .pdf output is supported (got .$ext). HTML/other formats are out of scope.${NC}" >&2
      exit 1
    fi
  fi
  command_exists typst || { echo -e "${RED}Error: typst is not installed${NC}"; exit 1; }
  font_warn
  local driver
  driver="$(generate_driver "$INPUT_FILE" "$RESOLVED_TEMPLATE" "$LIB_TYP")"
  echo -e "${GREEN}Generated driver: $driver${NC}"
  if [ -n "$OUTPUT_FILE" ]; then
    echo -e "${GREEN}Compiling $driver → $OUTPUT_FILE...${NC}"
    if typst compile "$driver" "$OUTPUT_FILE" "${TYPST_ARGS[@]}"; then
      echo -e "${GREEN}✓ $OUTPUT_FILE${NC}"
    else
      echo -e "${RED}✗ Compilation failed${NC}"; exit 1
    fi
  fi
}
```

Add a temporary no-op `font_warn` (real version in Task 7) just above `do_compile`:

```bash
font_warn() { :; }   # replaced in Task 7
```

- [ ] **Step 4: Run test to verify it passes**

Run: `bash test/test_output.sh`
Expected: PASS (`passed=3 failed=0`). First run downloads cmarker; allow network.

- [ ] **Step 5: Commit**

```bash
git add mdtypst test/test_output.sh
git commit -m "feat: compile driver to PDF; reject non-pdf output

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 5: `watch` (single `typst watch`)

**Files:**
- Modify: `mdtypst` (`do_watch`)
- Create: `test/test_watch.sh`

**Interfaces:**
- Consumes: `generate_driver`, resolved template, `OUTPUT_FILE`, `TYPST_ARGS`.
- Produces: `mdtypst watch <md> [out.pdf]` → generates the driver, then `exec`s a single `typst watch <driver> [out.pdf] <typst-args>`. No file watcher of our own. Non-`.pdf` output rejected as in compile.

- [ ] **Step 1: Write the failing test**

Uses a stub `typst` so nothing actually watches.

Create `test/test_watch.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
make_stub_typst "$work/bin"
export PATH="$work/bin:$PATH"
export STUB_LOG="$work/typst.log"
cd "$work"
cat > doc.md <<'MD'
---
title: "T"
---
# Hi
MD

assert_success "$MDTYPST" watch doc.md out.pdf
assert_file ".doc.mdtypst.typ" "driver generated for watch"
assert_contains "$STUB_LOG" "watch .doc.mdtypst.typ out.pdf" "single typst watch invoked"
assert_failure "$MDTYPST" watch doc.md out.html
finish
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bash test/test_watch.sh`
Expected: FAIL — `do_watch` prints `TODO: watch`.

- [ ] **Step 3: Implement `do_watch`**

Replace `do_watch` in `mdtypst`:

```bash
do_watch() {
  if [ -n "$OUTPUT_FILE" ]; then
    local ext="${OUTPUT_FILE##*.}"
    if [ "$ext" != "pdf" ]; then
      echo -e "${RED}Error: only .pdf output is supported (got .$ext).${NC}" >&2
      exit 1
    fi
  fi
  command_exists typst || { echo -e "${RED}Error: typst is not installed${NC}"; exit 1; }
  font_warn
  local driver
  driver="$(generate_driver "$INPUT_FILE" "$RESOLVED_TEMPLATE" "$LIB_TYP")"
  echo -e "${GREEN}Generated driver: $driver${NC}"
  local cmd=(typst watch "$driver")
  [ -n "$OUTPUT_FILE" ] && cmd+=("$OUTPUT_FILE")
  cmd+=("${TYPST_ARGS[@]}")
  echo -e "${BLUE}Watching $INPUT_FILE (edit the .md; typst recompiles on save). Ctrl+C to stop.${NC}"
  exec "${cmd[@]}"
}
```

(Note: `exec` replaces the process, so cleanup of a background watcher is unnecessary. Editing the `.md` triggers recompile because Typst tracks the `read()` dependency.)

- [ ] **Step 4: Run test to verify it passes**

Run: `bash test/test_watch.sh`
Expected: PASS (`passed=4 failed=0`).

- [ ] **Step 5: Commit**

```bash
git add mdtypst test/test_watch.sh
git commit -m "feat: watch mode as a single typst watch

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 6: `init` scaffold

**Files:**
- Modify: `mdtypst` (`init_doc`)
- Create: `templates/starter.md`
- Create: `test/test_init.sh`

**Interfaces:**
- Produces: `mdtypst init <doc.md>` copies `templates/starter.md` to `<doc.md>` (refuses to overwrite an existing file). The starter is the canonical minimal scaffold and must compile via `mdtypst compile`.

- [ ] **Step 1: Write the failing test**

Create `test/test_init.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
cd "$work"

assert_success "$MDTYPST" init new.md
assert_file new.md "scaffold created"
assert_contains new.md "title:" "scaffold has frontmatter"
# Refuses to overwrite.
assert_failure "$MDTYPST" init new.md
# Scaffold compiles end-to-end.
assert_success "$MDTYPST" compile new.md new.pdf
assert_file new.pdf "scaffold compiles to pdf"
finish
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bash test/test_init.sh`
Expected: FAIL — `init_doc` prints `TODO: init`.

- [ ] **Step 3: Create the starter and implement `init_doc`**

Create `templates/starter.md`:

```markdown
---
title: "Document Title"
author: "Your Name"
date: "2026-01-01"
show-cover: true
show-toc: true
toc-depth: 2
# confidentiality: false   # uncomment to disable the footer notice
---

# Introduction

Write your content in Markdown. Headings become sections; `> quotes`,
**bold**, *italic*, lists, and tables all work.

## A Subsection

More content.
```

Implement `init_doc` in `mdtypst`:

```bash
init_doc() {
  local out="$1"
  [ -e "$out" ] && { echo -e "${RED}Error: '$out' already exists${NC}" >&2; exit 1; }
  cp "$SCRIPT_DIR/templates/starter.md" "$out"
  echo -e "${GREEN}Created $out${NC} — edit it, then: mdtypst compile $out ${out%.md}.pdf"
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `bash test/test_init.sh`
Expected: PASS (`passed=5 failed=0`).

- [ ] **Step 5: Commit**

```bash
git add mdtypst templates/starter.md test/test_init.sh
git commit -m "feat: mdtypst init scaffolds a starter document

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 7: `check` + non-fatal font preflight

**Files:**
- Modify: `mdtypst` (`check_fonts`, `font_warn`)
- Create: `test/test_check.sh`

**Interfaces:**
- Produces: `check_fonts` inspects `typst fonts` for the primary families `Equity OT A`, `Concourse OT 3`, `Triplicate OT B`; prints which are missing and returns non-zero if any missing (used by `mdtypst check`). `font_warn` is the non-fatal variant called by compile/watch — it warns but never exits non-zero.

- [ ] **Step 1: Write the failing test**

Create `test/test_check.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
make_stub_typst "$work/bin"
export PATH="$work/bin:$PATH"

# All three present → check succeeds.
export STUB_FONTS="Equity_OT_A Concourse_OT_3 Triplicate_OT_B"   # see note below
# (The stub prints each token on its own line; use real spaces in family names.)
cat > "$work/bin/typst" <<'STUB'
#!/bin/bash
case "$1" in
  fonts) printf '%s\n' "$STUB_FONTS_LINES" ;;
esac
exit 0
STUB
chmod +x "$work/bin/typst"

export STUB_FONTS_LINES=$'Equity OT A\nConcourse OT 3\nTriplicate OT B\nArial'
assert_success "$MDTYPST" check

export STUB_FONTS_LINES=$'Arial\nGeorgia'
assert_failure "$MDTYPST" check
finish
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bash test/test_check.sh`
Expected: FAIL — `check_fonts` is the stub returning 0 in both cases.

- [ ] **Step 3: Implement `check_fonts` and `font_warn`**

Replace the stub `check_fonts` and `font_warn` in `mdtypst`:

```bash
REQUIRED_FONTS=("Equity OT A" "Concourse OT 3" "Triplicate OT B")

_missing_fonts() {
  command_exists typst || return 0
  local installed missing=() fam
  installed="$(typst fonts 2>/dev/null)"
  for fam in "${REQUIRED_FONTS[@]}"; do
    grep -qiF -- "$fam" <<<"$installed" || missing+=("$fam")
  done
  printf '%s\n' "${missing[@]}"
}

check_fonts() {
  command_exists typst || { echo -e "${RED}Error: typst is not installed${NC}"; return 1; }
  local missing; mapfile -t missing < <(_missing_fonts)
  # mapfile yields one empty element when there is no output; normalize.
  [ "${#missing[@]}" -eq 1 ] && [ -z "${missing[0]}" ] && missing=()
  if [ "${#missing[@]}" -eq 0 ]; then
    echo -e "${GREEN}✓ All template fonts are installed.${NC}"; return 0
  fi
  echo -e "${YELLOW}Missing fonts (documents will fall back to Georgia/Arial/Courier):${NC}" >&2
  printf '  - %s\n' "${missing[@]}" >&2
  return 1
}

font_warn() {
  local missing; mapfile -t missing < <(_missing_fonts)
  [ "${#missing[@]}" -eq 1 ] && [ -z "${missing[0]}" ] && missing=()
  if [ "${#missing[@]}" -gt 0 ]; then
    echo -e "${YELLOW}Note: missing fonts, falling back: ${missing[*]}${NC}" >&2
  fi
  return 0
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `bash test/test_check.sh`
Expected: PASS (`passed=2 failed=0`).

- [ ] **Step 5: Run the full CLI test suite**

Run: `for t in test/test_*.sh; do echo "== $t"; bash "$t" || exit 1; done`
Expected: every file reports `failed=0`.

- [ ] **Step 6: Commit**

```bash
git add mdtypst test/test_check.sh
git commit -m "feat: font preflight (mdtypst check + non-fatal warning)

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 8: Showcase example + smoke test + CI

**Files:**
- Create: `examples/report.md`, `examples/references.bib`, `examples/sources.txt`
- Create: `test/smoke.sh`
- Create: `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: the full CLI + template.
- Produces: `test/smoke.sh` exits 0 and asserts a multi-page PDF from `examples/report.md`. CI runs it on a runner without Butterick fonts (proves fallback).

- [ ] **Step 1: Write the failing smoke test**

Create `test/smoke.sh`:

```bash
#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
out="$(mktemp -d)/report.pdf"
"$ROOT/mdtypst" compile "$ROOT/examples/report.md" "$out"
[ -s "$out" ] || { echo "FAIL: empty/no PDF"; exit 1; }
if command -v pdfinfo >/dev/null 2>&1; then
  pages="$(pdfinfo "$out" | awk '/^Pages:/ {print $2}')"
  echo "pages=$pages"
  [ "${pages:-0}" -ge 2 ] || { echo "FAIL: expected multi-page (cover + body), got $pages"; exit 1; }
fi
echo "SMOKE OK: $out"
```

- [ ] **Step 2: Run smoke to verify it fails**

Run: `bash test/smoke.sh`
Expected: FAIL — `examples/report.md` does not exist yet.

- [ ] **Step 3: Create the example and its data files**

Create `examples/references.bib`:

```bibtex
@book{butterick2019,
  author = {Butterick, Matthew},
  title  = {Practical Typography},
  year   = {2019},
  publisher = {Matthew Butterick},
}
```

Create `examples/sources.txt`:

```
caseFile_Intake_2026.pdf
MedicalRecords-Batch01.pdf
DepositionTranscript_Volume_II.docx
```

Create `examples/report.md`:

```markdown
---
title: "Example Report"
author: "Dr. Example Author"
date: "2026-06-17"
show-cover: true
show-toc: true
toc-depth: 2
letterhead:
  name: "Example Forensic Group"
  contact:
    - "555-555-5555"
    - "expert@example.com"
  address:
    - "123 Example St."
    - "Somewhere, CA 90000"
  services:
    - "Forensic Psychiatry"
    - "Forensic Psychology"
bibliography: references.bib
signature:
  name: "Dr. Example Author"
  credentials:
    - "Board Certified, Example Board"
    - "Forensic Psychiatry"
appendix: sources.txt
---

# Introduction

This document showcases the mdtypst template: a cover page, table of contents,
styled headings, a blockquote, an inline citation, a signature block, and a
file-list appendix.

Typography follows Butterick's recommendations<!--raw-typst @butterick2019-->.

## Background

> A blockquote is rendered with a thin left rule in the monospace face.

# Discussion

#lorem(300)

# Opinion

#lorem(120)
```

- [ ] **Step 4: Run smoke to verify it passes**

Run: `bash test/smoke.sh`
Expected: PASS — `SMOKE OK`, and (if `pdfinfo` present) `pages` ≥ 2.

- [ ] **Step 5: Add CI**

Create `.github/workflows/ci.yml`:

```yaml
name: CI
on: [push, pull_request]
jobs:
  smoke:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: typst-community/setup-typst@v4
        with:
          typst-version: "0.15.0"
      - name: Install pdfinfo (poppler)
        run: sudo apt-get update && sudo apt-get install -y poppler-utils
      - name: Smoke test (no Butterick fonts → fallback path)
        run: bash test/smoke.sh
```

- [ ] **Step 6: Commit**

```bash
git add examples/ test/smoke.sh .github/workflows/ci.yml
git commit -m "test: showcase example, smoke test, and CI

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 9: Migration cleanup + documentation

**Files:**
- Delete: `template.typ` (old root pandoc template), `example.md`
- Modify: `.gitignore`, `README.md`, `TEMPLATE_GUIDE.md`, `CLAUDE.md`, `config.toml.example`

**Interfaces:** none (docs/cleanup). Final deliverable: repo reflects the cmarker pipeline with no stale Pandoc references.

- [ ] **Step 1: Write the failing doc/cleanup checks**

Create `test/test_docs.sh`:

```bash
#!/bin/bash
source "$(dirname "$0")/helpers.sh"
assert_no_file "$ROOT/template.typ" "old pandoc template removed"
assert_no_file "$ROOT/example.md"   "old example removed"
assert_contains "$ROOT/.gitignore" ".mdtypst.typ" "driver pattern ignored"
if grep -riqE 'pandoc' "$ROOT/README.md" "$ROOT/CLAUDE.md" "$ROOT/TEMPLATE_GUIDE.md"; then
  echo "  FAIL: stale pandoc reference in docs"; _fail=$((_fail+1))
else _pass=$((_pass+1)); fi
assert_contains "$ROOT/CLAUDE.md" "cmarker" "CLAUDE.md mentions cmarker"
finish
```

- [ ] **Step 2: Run to verify it fails**

Run: `bash test/test_docs.sh`
Expected: FAIL (old files present, docs still mention pandoc).

- [ ] **Step 3: Update `.gitignore`**

Replace `.gitignore` contents with:

```gitignore
# Generated mdtypst driver files
.*.mdtypst.typ

# Compiled output
*.pdf

# Local config
config.toml
```

- [ ] **Step 4: Delete stale files**

```bash
git rm template.typ example.md
```

(If `example.typ`/`example.pdf` are present as untracked artifacts, remove them too: `rm -f example.typ example.pdf`.)

- [ ] **Step 5: Rewrite the docs**

Rewrite `README.md`, `CLAUDE.md`, `TEMPLATE_GUIDE.md`, and `config.toml.example` so that:
- The pipeline is described as `Markdown → [cmarker inside Typst] → PDF` (no Pandoc).
- Commands documented: `compile`, `watch`, `init`, `check`; `-t/--template`; `-- typst-args`.
- Template resolution priority: CLI flag > frontmatter `template:` > config > bundled `templates/template.typ`.
- The frontmatter schema table is copied from the spec (`docs/superpowers/specs/2026-06-17-cmarker-rewrite-design.md`, "Frontmatter schema").
- Citations documented: `bibliography:` frontmatter + inline `<!--raw-typst @key-->`.
- Fonts: Equity/Concourse/Triplicate with fallbacks; mention `mdtypst check`.
- Dependencies: `typst` (target 0.15), `@preview/cmarker:0.1.8` (auto-fetched); no pandoc/inotify.
- `config.toml.example`: a single `template = "..."` line with a comment, unchanged in spirit.
- `CLAUDE.md`: replace the Pandoc-era "Architecture", "Dependencies", and "Technical Details" sections with the cmarker model (driver `.typ` beside the `.md`, single `typst watch`, the `template.typ`/`lib.typ` split, `generate_driver`). Keep the file's existing structure/headings where they still apply.

Ensure no remaining occurrence of the word "pandoc" (any case) in those four files.

- [ ] **Step 6: Run to verify it passes**

Run: `bash test/test_docs.sh`
Expected: PASS.

- [ ] **Step 7: Full suite + final commit**

```bash
for t in test/test_*.sh; do echo "== $t"; bash "$t" || exit 1; done
bash test/smoke.sh
git add -A
git commit -m "docs: migrate documentation to cmarker pipeline; remove pandoc artifacts

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Self-Review

**Spec coverage:**
- Pipeline / driver / single watch → Tasks 3–5. ✅
- Single parameterized template + typography + scaffolding → Tasks 1–2. ✅
- `..rest` sink contract → Task 2 signature + Task 3 driver spread. ✅
- Frontmatter schema incl. `letterhead` → Task 2 (`letterhead`, all params) + Task 8 example exercises every key. ✅
- Path semantics (driver beside `.md`, `read()` by basename, no clobber) → Task 3 (`generate_driver`) + test. ✅
- Citations (`bibliography:` + raw-typst) → driver (Task 3), example (Task 8), docs (Task 9). ✅
- Math disabled → no `math:` arg in `generate_driver`. ✅
- CLI compile/watch/init/check + HTML rejection + template priority → Tasks 3–7. ✅
- Improvements: font preflight (Task 7), PDF metadata (`set document` in Task 2), init single-source (Task 6 starter.md), CI+smoke without fonts (Task 8). ✅
- Removed: pandoc/inotify/dual-watcher → Tasks 3/5 (no such code) + Task 9 (docs/artifacts). Retained helpers reused in Task 3. ✅
- Target typst 0.15, run on 0.14.2 → Global Constraints; CI pins 0.15.0; local steps use installed 0.14.2. ✅

**Placeholder scan:** The `TODO:` strings in Task 3 are intentional, named stubs each explicitly replaced in a cited later task (compile→4, watch→5, init→6, check→7); no other placeholders. Retained-function "paste here" references cite exact source line ranges — concrete, not vague.

**Type/name consistency:** `template(...)` param names match between Task 2 and the driver spread (Task 3). `generate_driver <md> <template_path> <lib_path>` signature matches its call sites. `_missing_fonts`/`check_fonts`/`font_warn` names consistent across Tasks 4 (no-op `font_warn`) and 7 (real). Driver filename `.<stem>.mdtypst.typ` consistent across Tasks 3, 5, 9 and `.gitignore`. `assert_*`/`make_stub_typst` helper names consistent across all test files.

## Remaining implementation notes (from spec)

- Confirm the document ordering (cover → TOC → body → signature → appendix → bibliography) renders with correct headers/footers when the example compiles in Task 8; if the running-header `set page` interacts badly with the cover, move the header set rule to apply only after the cover `pagebreak()` (the Task 2 code already sets it post-cover at function scope).
- The generated driver is left beside the `.md` (gitignored), not cleaned up — matches the spec default.
