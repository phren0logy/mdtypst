# Markdown template variables

**Date:** 2026-07-20
**Status:** Approved design; pending spec review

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
- **No case data written to disk** except the output PDF.
- Documents without a `vars:` block behave exactly as they do today.

## Non-goals

- Types, validation, or select-from-list inputs. Every value is a string.
- Conditional sections, loops, or nested variable structures. This is not a template language.
- Saved per-case profiles or answer files. The user fills each letter once; persistence would
  be a filing-cabinet feature nobody asked for.

## Design

### Declaration

Variables are declared as a list under `vars:` in the existing YAML frontmatter:

```yaml
---
title: "Engagement Letter and Terms of Engagement"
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
| `name` | yes | Identifier matching `{{name}}` in the document. `[A-Za-z0-9_-]+`. |
| `prompt` | no | Form label. Defaults to `name`. |
| `default` | no | Pre-filled form value. Defaults to empty. |

`vars:` is consumed by the CLI and by the driver's substitution pass. The template never sees
it — like any unrecognized key it is absorbed by the template's `..rest` sink.

### Substitution happens in Typst, not Go

The generated driver performs the replacement on the source string *before* handing it to
cmarker:

```typst
#let mdvars = sys.inputs.pairs().filter(kv => kv.at(0).starts-with("var:"))
#let src = mdvars.fold(
  read(sys.inputs.at("mdfile", default: "engagement-letter.md")),
  (s, kv) => s.replace("{{" + kv.at(0).slice(4) + "}}", kv.at(1)),
)
#let (meta, body) = cmarker.render-with-metadata(src, ...)
```

The alternative — substituting in Go and writing a filled `.md` — was rejected. It forks the
source file, and `watch` / `preview` would then track the copy: the user would edit the
original and see nothing happen.

Substituting on the whole source string means frontmatter is covered too, so
`title: "Engagement Letter — {{case}}"` works.

Substitution is a **single pass with no recursion**: a value that itself contains `{{other}}`
is inserted literally and not re-expanded. Fold order is therefore unobservable, and a value
can never expand into something the author did not type.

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

Accepted tradeoffs:

1. **`ps` exposure.** Values are visible in the process argument list for the life of the run.
   On a single-user workstation this is acceptable, and strictly better than a file that
   persists until cleaned up. Avoiding it entirely would require a temp file, which
   reintroduces the disk footprint and fights `watch`.
2. **The driver is no longer self-contained for this document.** Editor-integrated tinymist
   preview (Zed, VS Code) opens the driver directly and passes no `--input var:*`, so a vars
   document previewed that way shows blanks. `mdtypst preview` is unaffected. Filling a form
   is a CLI operation; live preview is for iterating on prose. Non-issue for this use.

Because no shell is involved (Go `exec` passes argv directly) and `sys.inputs` values are
already strings, values need no escaping on our side. This is a further point in favor of
`--input` over embedding values in a Typst string literal.

### Blank values render an underline rule

An empty answer substitutes an inline raw-typst box rather than an empty string:

```
<!--raw-typst #box(width: 1.5in, height: 0.75em, stroke: (bottom: 0.6pt)) -->
```

This produces a fill-in-by-hand rule in the PDF, matching the signature lines the engagement
letter already uses, and lets the user generate a mostly-complete letter and pen in the rest.
Substituting an empty string was rejected: a forgotten rate would silently produce "My rate is
$ per hour."

**Risk:** the engagement letter currently uses `raw-typst` comments only as block elements.
Inline mid-paragraph support in cmarker is unverified and must be tested first. If it does not
work, the fallback is a run of underscores; nothing else in the design changes.

### Reserved variable: `{{today}}`

Always available without declaration, rendered by Typst as `July 20, 2026` via
`datetime.today().display(...)`. Letters are dated; making the user type it is silly. An
explicit `today` declaration overrides the reserved value.

### CLI surface

`compile`, `watch`, and `preview` each gain:

- `--var name=value` — repeatable; pre-fills or skips that prompt.
- `--no-input` — skip the form, use declared defaults, leave the rest blank.

On a TTY with any value still unanswered, a Huh form appears (reusing `ui.HuhTheme`, as
`init` does). Prompt order follows declaration order.

| Situation | Behavior |
|-----------|----------|
| `--var` names an undeclared variable | Hard error, listing valid names. Typos must not silently no-op. |
| `{{foo}}` in body, `foo` undeclared | Left literal; warning to stderr. May be prose about templating. |
| Non-TTY (CI, piped) | No prompt; defaults used, remainder blank. Matches `init`. |
| No `vars:` block | Zero behavior change. |

## Components

### `internal/vars` (new)

```go
type Var struct{ Name, Prompt, Default string }

// Declared parses the frontmatter vars: block.
func Declared(mdPath string) ([]Var, error)

// Collect returns name→value, prompting for anything not in overrides.
func Collect(decls []Var, overrides map[string]string, interactive bool) (map[string]string, error)
```

`Declared` reports an error for a `vars:` entry missing `name` and for malformed YAML. An
absent block yields `nil, nil`.

### `internal/frontmatter` (extended)

Gains `Block(mdPath) (string, error)`, returning the raw YAML between the `---` fences, so
`vars` can decode it properly with `gopkg.in/yaml.v3` (already in `go.sum` as an indirect
dependency; becomes direct).

The existing hand-rolled `Template()` scanner is left untouched. Converting it to YAML would
be a defensible cleanup but risks regressing tested behavior for no benefit to this feature.

### `internal/driver` (modified)

The driver template gains the `sys.inputs`-driven substitution fold described above. The
rendered driver is *identical for every case* — no signature change to `Write`, because no
values are embedded.

### `internal/typstcli` (modified)

`CompileArgs` / `WatchArgs` / `PreviewArgs` accept a `map[string]string` of values and emit
`--input var:<k>=<v>` pairs in sorted key order for deterministic, testable output.

### `cmd/` (modified)

`compile`, `watch`, `preview` register the two new flags, call `vars.Declared` →
`vars.Collect` → pass the result to the typstcli arg builders. TTY detection matches `init`.

## Testing

Ordered by what actually de-risks the design:

1. **First, the cmarker inline `raw-typst` spike.** Compile a document with an inline blank
   mid-paragraph and confirm the underline rule renders. This gates the blank-value design;
   everything else is ordinary plumbing.
2. **End-to-end on the real letter.** Compile `letters/engagement-letter.md` twice — once with
   all values supplied, once with several blank — and confirm both PDFs.
3. `internal/vars` — declaration parsing (absent block, missing `name`, malformed YAML);
   `Collect` honoring overrides and `--no-input`.
4. `internal/driver` — golden test on the rendered driver; assert it contains no case data.
5. `internal/typstcli` — `--input var:k=v` emitted in stable sorted order.
6. Regression: a document with no `vars:` block produces a byte-identical driver to today's.

## Follow-on work (not in this spec)

Add the `vars:` block to `letters/engagement-letter.md` for `case`, `rate`, `advance`, and
`engagement-fee`, and replace the literal values in the Fees and Advance sections with
placeholders. That is a private-repo edit, tracked separately from the tool change.
