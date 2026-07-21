# Markdown template variables

**Date:** 2026-07-20
**Status:** Approved design, revised after adversarial review; pending spec review

## Summary

Add fillable variables to mdtypst documents. A Markdown file declares a `vars:` block in its
YAML frontmatter and uses `{{name}}` placeholders in its body; `mdtypst compile` (and `watch`
/ `preview`) collect the values interactively and produce a filled PDF.

The motivating case is a forensic-psychiatry engagement letter: 33 numbered terms of static
boilerplate around a handful of per-case values (case caption, date, hourly rate, advance,
engagement fee). Filling it by hand-editing the Markdown means either mutating the canonical
document or keeping a pile of near-identical copies. Neither is good.

The feature is generic. The engagement letter is one user of it; the letter itself lives in
the gitignored `letters/` directory and is not part of the shipped tool.

## Goals

- Any `.md` can declare variables and be filled from the CLI.
- Values are collected interactively on a TTY, or supplied non-interactively via flags.
- **The interactive path writes no case data to disk** except the output PDF.
- Documents without a `vars:` block behave exactly as they do today.

## Non-goals

- Types, validation, or select-from-list inputs. Every value is a string.
- Conditional sections, loops, or nested variable structures. This is not a template language.
- Saved per-case profiles or answer files. The user fills each letter once; persistence would
  be a filing-cabinet feature nobody asked for.

## Verified assumptions

Checked empirically against `typst 0.15.1` and `@preview/cmarker:0.1.8` during review. These
are load-bearing; re-check if either dependency is upgraded.

| Assumption | Result |
|------------|--------|
| `typst --input` accepts keys containing `:` (`var:case=…`) | Confirmed. Legal, quoted in dict repr. |
| cmarker renders `<!--raw-typst … -->` **inline, mid-paragraph** | Confirmed. Rule renders inline. |
| `sys.inputs.pairs()`, `.starts-with()`, `.slice()`, `.fold()` exist | Confirmed. |
| `str.replace` with a string pattern is literal, not regex; `$` in replacement is literal | Confirmed. |
| `typst` splits `--input k=v` on the first `=`; duplicate keys are last-wins | Confirmed. |
| `tinymist preview --input` accepts colon-bearing keys | Confirmed on tinymist build 2026-06-22. Both `tinymist compile` and `tinymist preview` accept them and surface them in `sys.inputs`; preview starts its servers without complaint. |
| A `#let` method chain broken across lines continues the expression | **False.** In markup mode the expression ends at the newline and the `.filter(…)` lines render as literal text — silently, no error. The chain must be wrapped in parentheses (see below). |

## Design

### Declaration

Variables are declared as a list under `vars:` in the existing YAML frontmatter:

```yaml
---
title: "Engagement Letter — {{case}}"
vars:
  - name: case
    prompt: "Re: (case caption)"
  - name: rate
    prompt: "Hourly rate"
    default: "750"
  - name: advance
    prompt: "Initial advance"
    default: "10,000"
---

Date: {{today}}

Re: {{case}}

My rate is ${{rate}} per hour for all work on the case.
```

| Field | Required | Meaning |
|-------|----------|---------|
| `name` | yes | Identifier matching `{{name}}` in the document. Must match `^[A-Za-z0-9_-]+$`; `Declared` rejects anything else. |
| `prompt` | no | Form label. Defaults to `name`. |
| `default` | no | Pre-filled form value. Defaults to empty. |

`vars:` is consumed by the CLI and by the driver's substitution pass. The template never sees
it — like any unrecognized key it is absorbed by the template's `..rest` sink.

### Substitution happens in Typst, not Go

The generated driver performs the replacement on the source string *before* handing it to
cmarker. The alternative — substituting in Go and writing a filled `.md` — was rejected: it
forks the source file, and `watch` / `preview` would then track the copy, so the user would
edit the original and see nothing happen.

**Substitution is a single regex pass, not a fold of `.replace()` calls.** This is a
correctness requirement, not a style preference. A fold re-scans the whole accumulated string
on each iteration, so an inserted value gets re-expanded by later iterations:

```
--input "var:aa={{zz}}" --input "var:zz=BOOM"    # fold, sorted order → "BOOM"
```

A user who types `{{zz}}` into a form field would have another variable injected into their
document, and the result would depend on argv order. In an engagement letter that is wrong
numbers in a contract. One regex pass with a replacement function is order-independent, never
re-expands, and makes "undeclared placeholder left literal" fall out for free:

The outer parentheses below are **required**, not cosmetic. Without them the `#let` expression
terminates at the first newline and the chained calls render as literal text in the PDF with
no error raised — the failure mode is a document that silently contains its own source code.

```typst
#let vars = (
  sys.inputs.pairs()
    .filter(kv => kv.at(0).starts-with("var:"))
    .map(kv => (kv.at(0).slice(4), kv.at(1)))
    .to-dict()
)

#let fill(text, blank, escape) = text.replace(
  regex("\{\{([A-Za-z0-9_-]+)\}\}"),
  m => {
    let n = m.captures.at(0)
    if n not in vars { m.text }            // undeclared → left literal
    else if vars.at(n) == "" { blank }
    else { escape(vars.at(n)) }
  },
)
```

### Escaping: the substitution target is three languages at once

A value is spliced into a string that is simultaneously YAML (frontmatter), Markdown (body),
and eventually Typst. Treating this as "substitute a string into a string" produces three
distinct bugs, all observed during review:

- Blank sentinel injected into `title:` put a literal `<!--raw-typst … -->` in the PDF metadata.
- A caption containing `: ` (`In re: Estate of …` — the common form, not an edge case) hard-failed
  YAML parsing with a stack trace pointing into cmarker's internals.
- `Smith *v.* Jones` rendered with the asterisks consumed as emphasis. Underscores in
  `Smith_v_Jones` survived by accident of CommonMark's intraword rule — intermittent breakage
  users would mistake for safety.

So the driver **splits the source at the closing frontmatter fence and runs two passes with
different policies**:

| | Frontmatter half | Body half |
|---|---|---|
| Value escaping | YAML double-quoted string: escape `\` then `"` | Markdown metacharacters escaped: `` \ * _ ` [ ] < > # `` |
| Blank value | Empty string | `<!--raw-typst #box(width: 1.5in, height: 0.75em, stroke: (bottom: 0.6pt)) -->` |

**Frontmatter placeholders must be quoted** — `title: "{{case}}"` or
`title: "Letter — {{case}}"`, never bare `title: {{case}}`. Escaping is only sound inside a
quoted scalar. This is a documented authoring rule; the naive unquoted form is what produced
the YAML crash above.

Body values are literal text. `Smith *v.* Jones` renders with asterisks visible. A case
caption is not a place for intentional formatting, and predictability wins in a contract.

Split the fence with a match on `(?s)^---\r?\n.*?\r?\n---[ \t]*\r?\n`; a document with no
frontmatter is entirely "body half". Verify the Typst regex behavior during implementation.

### Blank values render an underline rule

An empty body answer substitutes an inline raw-typst box producing a fill-in-by-hand rule,
matching the signature lines the engagement letter already uses. This lets the user generate a
mostly-complete letter and pen in the rest. Substituting an empty string was rejected: a
forgotten rate would silently produce "My rate is $ per hour."

Inline `raw-typst` support was the original design's flagged risk. It has been **confirmed
working** in cmarker 0.1.8, both mid-paragraph and at end-of-paragraph. The underscore-run
fallback is dropped.

### Values travel by `--input`, never to disk

Answers are passed on the typst command line, prefixed `var:`:

```bash
typst compile --root . --input mdfile=engagement-letter.md \
  --input var:case="Smith v. Jones" --input var:rate=750 \
  --diagnostic-format short .engagement-letter.mdtypst.typ letter.pdf
```

The driver never names the variables — it scoops up every `var:`-prefixed input — so the
driver written to disk is **generic and contains no case data**. The on-disk footprint of
filling a letter is the unchanged `.md` (placeholders only), a generic driver, and the PDF.

Accepted exposures, all documented rather than papered over:

1. **`ps`.** Values appear in the process argument list for the life of the run — seconds for
   `compile`, but the entire editing session for `watch` / `preview`. On a single-user
   workstation this is acceptable, and better than a file persisting until cleaned up.
   Avoiding it entirely requires a temp file, which reintroduces the disk footprint and fights
   `watch`.
2. **Shell history.** `--var case="Smith v. Jones"` lands verbatim in `~/.zsh_history`, which
   *persists* — arguably worse than the `ps` exposure. This is why the goal above is scoped to
   the interactive path. `--var` is an automation escape hatch; its flag help says so.

The self-contained driver survives. Editor-integrated tinymist preview (Zed, VS Code) opens
the driver directly and passes no `--input var:*`; every placeholder then takes the
"undeclared" branch and is left **literal**, so the preview shows `Re: {{case}}` rather than
blanks or an error. This is the desirable behavior — editor preview is for iterating on the
boilerplate prose, and literal placeholders show exactly where the fillable fields sit. The
`mdfile` default that makes the driver standalone is unaffected.

No escaping is needed at the argv layer: Go's `exec` passes argv directly with no shell, and
`sys.inputs` values are already strings. (This is separate from, and does not substitute for,
the language-level escaping above.)

### Reserved variable: `{{today}}`

`{{today}}` is available without declaration, rendered as `July 20, 2026`. Letters are dated;
making the user type it is silly.

It is injected **by Go, not the driver** — `--input var:today=<formatted>` is added only when
`today` is neither declared in `vars:` nor supplied via `--var`. A generic driver cannot know
whether the document declared `today`, so computing it there with `datetime.today()` would
make precedence depend on substitution order. Go knows, so Go decides. `today` is also
accepted as a valid `--var` name so an explicit override does not trip the undeclared-name
error.

### CLI surface

`compile`, `watch`, and `preview` each gain:

- `--var name=value` — repeatable; pre-fills or skips that prompt.
- `--no-input` — skip the form, use declared defaults, leave the rest blank.

On a TTY with any value still unanswered, a Huh form appears (reusing `ui.HuhTheme`, as
`init` does). Prompt order follows declaration order.

| Situation | Behavior |
|-----------|----------|
| `--var` names an undeclared variable | Hard error listing valid names (declared names plus `today`). Typos must not silently no-op. |
| `{{foo}}` in body, `foo` undeclared | Left literal by the regex pass; warning to stderr from a Go-side scan. May be prose about templating. |
| Declared var never used in the document | Warning to stderr. This is the more common typo. |
| Non-TTY (CI, piped) | No prompt; defaults used, remainder blank. Matches `init`. |
| `compile` with no output path | **No collection at all.** Driver-only mode never invokes typst (`cmd/compile.go:58`), so prompting would discard the answers. Mirrors the existing font-check guard at `cmd/compile.go:28`. |
| No `vars:` block | Zero behavior change; no `--input var:*` passed. |

## Components

### `internal/vars` (new)

```go
type Var struct{ Name, Prompt, Default string }

// Declared parses the frontmatter vars: block.
func Declared(mdPath string) ([]Var, error)

// Collect returns name→value, prompting for anything not in overrides.
func Collect(decls []Var, overrides map[string]string, interactive bool) (map[string]string, error)

// Unresolved scans the document for {{name}} usages, returning placeholders
// used but not declared, and names declared but never used.
func Unresolved(mdPath string, decls []Var) (undeclared, unused []string, err error)
```

`Declared` errors on a `vars:` entry missing `name`, a name failing `^[A-Za-z0-9_-]+$`, and
malformed YAML. An absent block yields `nil, nil`.

### `internal/frontmatter` (extended)

Gains `Block(mdPath) (string, error)`, returning the raw YAML between the `---` fences, so
`vars` can decode it with `gopkg.in/yaml.v3` (already in `go.sum` as an indirect dependency;
becomes direct).

The existing hand-rolled `Template()` scanner is left untouched. Converting it to YAML would
be a defensible cleanup but risks regressing tested behavior for no benefit here.

Two constraints on `Block`:

- Do not use a default `bufio.Scanner` — its 64 KB token limit turns a long single-line YAML
  value into a silent `ErrTooLong`. Use `bufio.Reader` or raise the buffer explicitly.
- `Block` and cmarker must agree on what counts as frontmatter, or `vars` and the template see
  different documents. Contract: the block opens with `---` as the **first bytes of the file**
  (no BOM, no leading blank line) and closes with a `---` line. Anything else is "no
  frontmatter". Same rule governs the driver's fence split.

### `internal/driver` (modified)

The driver template gains the fence split and the two regex substitution passes described
above. The fold is **emitted unconditionally** — `Write`'s signature is unchanged, and the
rendered driver is identical for every document and every case. A document with no variables
simply has no `var:`-prefixed inputs to apply.

This does mean every driver changes once, including for documents with no `vars:` block. That
is the accepted cost of keeping `Write` generic; see Testing item 5.

### `internal/typstcli` (modified)

`CompileArgs` / `WatchArgs` / `PreviewArgs` accept a `map[string]string` of values and emit
`--input var:<k>=<v>` pairs in sorted key order for deterministic, testable output. (With the
regex pass, order no longer affects correctness — sorting is purely for stable test golden
files.)

### `cmd/` (modified)

`compile`, `watch`, `preview` register the two new flags and run
`vars.Declared` → `vars.Unresolved` (warn) → `vars.Collect` → pass values to the typstcli arg
builders. TTY detection matches `init`. `compile` skips all of it when no output path is given.

## Testing

1. **End-to-end on the real letter.** Compile `letters/engagement-letter.md` twice — all values
   supplied, and several left blank — and confirm both PDFs.
2. **Escaping regression suite**, one case per bug found in review: a caption containing `: `;
   a caption containing `*v.*`; a blank value referenced from `title:`; a value containing
   `{{othervar}}` (must appear literally, must not re-expand); a value containing `"` and `\`
   inside a quoted frontmatter scalar.
3. **Order independence.** Same values supplied in two different argv orders produce
   byte-identical PDFs.
4. `internal/vars` — declaration parsing (absent block, missing `name`, invalid name,
   malformed YAML); `Collect` honoring overrides and `--no-input`; `Unresolved` finding both
   directions.
5. `internal/driver` — golden test on the rendered driver; assert it contains no case data and
   is byte-identical across two documents with different `vars:` blocks.
6. `internal/typstcli` — `--input var:k=v` emitted in stable sorted order; no `var:` inputs
   emitted when the value map is empty.
7. `cmd` — `--var` naming an undeclared variable errors; `compile` with no output path does not
   prompt.

## Follow-on work (not in this spec)

- Add the `vars:` block to `letters/engagement-letter.md` for `case`, `rate`, `advance`, and
  `engagement-fee`, replacing the literal values in the Fees and Advance sections with
  placeholders, and `Date:` with `{{today}}`. Private-repo edit, tracked separately.
