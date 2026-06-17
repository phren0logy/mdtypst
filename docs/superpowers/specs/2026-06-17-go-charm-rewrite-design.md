# mdtypst v3 — Go + Charmbracelet rewrite

**Date:** 2026-06-17
**Status:** Approved design; revised after dependency-utilization review; pending final spec review

## Summary

Rewrite the `mdtypst` CLI from bash to a single distributable **Go binary** that keeps the
current cmarker-based pipeline (Markdown → generated Typst driver → `typst` → PDF) but ships as
one artifact installable via Homebrew, the AUR, and GitHub Releases. The rewrite also removes the
`--root /` security hack by distributing the template as a Typst package the driver imports **by
name**, and adds an interactive `init` form. Dependencies are kept deliberately small: a coherent
Charm/Cobra stack and nothing else (no file-watcher, no TOML/YAML libraries, no embedded engine).

## Goals

- One self-contained binary, distributable via Homebrew tap + AUR + GitHub Releases.
- Feature parity with the bash tool: `compile`, `watch`, `check`, plus a better `init`.
- Remove `--root /`: scope Typst's file access to the document's directory.
- Polished, cohesive CLI UX (styled help/errors, shell completions, interactive `init`).
- A tight dependency budget — each dependency must earn its place.

## Non-goals

- Embedding the Typst engine. Go cannot link typst (a Rust crate); the CLI shells out to the
  `typst` binary, declared as a package dependency. (A future Rust port could embed it.)
- A `watch` TUI. `watch` stays a thin pass-through to `typst watch`.
- Embedding cmarker for offline first-run (network on first compile is acceptable).
- Windows-first support (Go cross-compiles for it, but it isn't a v1 target).
- Math rendering (unchanged from v2).

## Architecture

### Pipeline

```
Markdown (.md)
  └─[mdtypst writes .<stem>.mdtypst.typ driver beside the .md]
       #import "@preview/cmarker:0.1.8"
       #import "@local/mdtypst:<ver>": template as doc
       └─[typst compile|watch --root <md-dir>]→ PDF
```

A thin driver `.typ` is generated beside the `.md`, reads the markdown via cmarker, applies the
template, and conditionally appends signature/appendix/bibliography. The binary shells out to
`typst`.

**Driver parameters via `--input` (no string interpolation of user data).** The only
user-controlled string the v2 driver baked into Typst text was the `.md` basename (hand-escaped
for `"`/`\`). v3 passes it instead through `typst --input mdfile=<basename>` and the driver reads
`sys.inputs.at("mdfile")` — eliminating that escaping/injection class entirely. The driver text is
then **static except our own safe version constant** templated into the `@local/mdtypst:<ver>`
import (Typst `#import` needs a literal path; the version is ours, not user input). Frontmatter
paths (`bibliography`/`appendix`/`logo`) are never interpolated by Go — cmarker decodes them into
`meta` inside Typst, and the driver reads `meta.at(...)`.

**Cleaner diagnostics.** `compile` invokes typst with `--diagnostic-format short` so errors are
easy to relay through the styled output; `watch` keeps the default `human` format.

### The `--root /` removal

The v2 driver imported the template by **absolute path**, which forced `typst --root /` (Typst
treats `/`-prefixed source paths as project-root-relative), widening file-read access to the whole
filesystem. v3 imports the template **by package name** (`@local/mdtypst:<ver>`), so we invoke:

```
typst compile --root <md-dir> <driver> <out.pdf>
```

`--root` is the document's own directory: frontmatter file paths (`bibliography`, `appendix`,
`letterhead.logo`) still resolve relative to the `.md` (the driver sits there), and Typst can no
longer read outside that tree. The v2 driver-side fixes (logo/appendix read in the driver) carry
over unchanged.

**Behavior change to document:** because `--root` is now the `.md`'s directory (not `/`), a
frontmatter path that points *outside* that directory (e.g. a shared `~/refs.bib`) no longer
resolves. Referenced assets must live at or below the document's directory. This is a deliberate
security tightening over v2's `--root /`.

### Template distribution — two tracks, one source

`templates/*.typ` in the repo is the single source of truth.

- **CLI track (v1):** the binary **embeds** the templates via `go:embed`. On each run it
  idempotently ensures they are installed at
  `~/.local/share/typst/packages/local/mdtypst/<ver>/` (writing the files + a generated
  `typst.toml` only when missing/outdated). The driver imports `@local/mdtypst:<ver>`. This keeps
  the CLI **decoupled from Typst Universe**: version-locked to the binary, no dependency on
  Universe review latency, and offline for the template (only cmarker fetches on first run).
  - **`go:embed` placement (technical):** `go:embed` cannot escape the embedding file's directory,
    so `internal/pkgcache` cannot embed repo-root `templates/`. The embed lives in
    **`templates/embed.go`** (`package templates`, `//go:embed *.typ typst.toml`, exporting
    `var FS embed.FS`), which `internal/pkgcache` imports. `templates/` thus stays the single
    source for both the embed and the future Universe submission.
  - **Namespace-collision mitigation (optional):** rather than the shared `local/` namespace, the
    binary may install under an app-private dir and set `TYPST_PACKAGE_PATH` on the typst
    invocation, so `@local/mdtypst` resolves without touching the user's own `@local` packages.
    Default to the conventional shared location; keep this as the documented escape hatch.
- **Universe track (deferred, post-v1):** publish the same source to Typst Universe as
  `@preview/mdtypst` for pure-Typst users. Independent submission workflow; the CLI does not
  depend on it. Documented as future work.

`<ver>` is a single constant in the binary (e.g. `0.1.0`), matched by the embedded `typst.toml`.

## Dependency budget

Each dependency must buy something material. **Pin a single coherent v2 Charm stack** — Fang v2
and Huh v2 both depend on Lip Gloss **v2**, so the directly-imported Lip Gloss must also be v2
(importing v1 alongside yields two incompatible `Style`/`Color` types and breaks theme sharing).
Exact module paths/versions are confirmed at project setup; the binding constraint is *one* Lip
Gloss major across the whole tree.

| Dependency | Buys | Justification |
|---|---|---|
| `cobra` (+ `pflag`) | subcommand dispatch, arg validators, dynamic completions | core CLI structure |
| `fang` (v2) | styled help/errors, `--version`, **man pages**, **completions**, signals | reuses the v2 Lip Gloss theme; owns completions+manpages |
| `huh` (v2) | interactive `init` form (FilePicker, validation, conditional groups) | high-value onboarding; brings Bubble Tea + Lip Gloss v2 transitively |
| `lipgloss` (v2, incl. `lipgloss/table`) | styled output + `check` font table | transitive via Huh/Fang; used directly |
| `golang.org/x/term` | reliable non-TTY detection for the `init` fallback | tiny; pulled transitively anyway |

**One shared color scheme/theme**, defined once and reused by (a) Fang (its color-scheme option),
(b) Huh (form theme), and (c) direct `compile`/`check` output — this is what makes the cohesive
look real rather than aspirational.

**Deliberately excluded:**

- **fsnotify** — `watch` delegates to `typst watch`; no file-watching in Go.
- **TOML library** — the config file has one key (`template`); hand-parse it.
- **YAML library** — Go only needs the `template:` key from frontmatter (to resolve the template
  before generating the driver); cmarker parses the full YAML inside Typst. Hand-scan the
  frontmatter block for that one key.
- **embedded cmarker** — accepted network-on-first-run.
- **Bubble Tea for watch** — no watch TUI.

The standard library covers the rest: `os/exec` (typst), `embed` (templates), `text/template`
(driver + scaffold generation), `os`/`io`/`bufio`.

## Commands

Resolution priority (unchanged): `-t/--template` flag > frontmatter `template:` > config file >
bundled `@local/mdtypst`.

**Cobra usage (exploited, not just present):** every command uses `RunE` (so errors reach Fang's
styled handler); declarative `Args` validators (`cobra.RangeArgs(1,2)` for compile/watch,
`cobra.NoArgs` for check); `MarkFlagFilename("template","typ")` and positional `ValidArgsFunction`
returning file-extension filters (`.md`, `.pdf`) for smart tab-completion; and a
`PersistentPreRunE` on compile/watch that runs the non-fatal font preflight once.

- **`compile <doc.md> [out.pdf]`** — ensure template installed → generate driver →
  no output: stop after the driver; with output: `typst compile --root <md-dir>
  --input mdfile=<basename> --diagnostic-format short <driver> <out.pdf>`.
  Non-`.pdf` output rejected with a clear styled error. `-t` and `--` passthrough preserved.
- **`watch <doc.md> [out.pdf]`** — ensure template installed → generate driver →
  `exec typst watch --root <md-dir> --input mdfile=<basename> <driver> [out.pdf] [-- passthrough]`.
  Thin; no Go-side watcher.
- **`init [doc.md]`** — interactive **Huh** form (v2). Field choices matter:
  - `title`/`author`/`date` → `Input` with `.Validate` (title required);
  - cover / TOC (+ depth) / confidentiality (default / custom / off) → `Confirm`/`Select`;
  - `letterhead`, `signature`, `appendix` clusters → each in its own `Group` gated by a
    `WithHideFunc` toggle, so sub-fields appear only when enabled;
  - `bibliography`, `appendix`, `letterhead.logo` **paths** → `huh.FilePicker` (existence +
    extension filtering), validated relative to the target `.md` directory.
  Writes the `.md` (refuses to overwrite). **Fallback:** detect non-interactive (`--no-input`, or
  `!term.IsTerminal`) *before* building the form → write the static starter scaffold instead.
  Flags can pre-fill fields. Reuses the shared Huh theme.
- **`check`** — parse `typst fonts`, report presence of `Equity OT A` / `Concourse OT 3` /
  `Triplicate OT B` rendered with **`lipgloss/table`** (✓/✗, shared theme); non-zero exit if any
  missing. Non-fatal warning variant runs via `PersistentPreRunE` before `compile`/`watch`.

**No bespoke `completion` or `man` command.** `fang.Execute` provides shell completions and man
pages automatically; the release pulls those from Fang rather than a hand-written command.

## Repository & Go layout

Same repo (`github.com/phren0logy/mdtypst`).

```
mdtypst/
├── go.mod / go.sum
├── main.go                      # wires cobra root through fang
├── cmd/                         # cobra command definitions (compile, watch, init, check)
├── internal/
│   ├── driver/                  # driver .typ generation (text/template), filename, escaping
│   ├── pkgcache/                # go:embed templates → install @local/mdtypst/<ver>
│   ├── typstcli/                # exec wrapper (compile/watch/fonts), --root handling
│   ├── frontmatter/             # scan the `template:` key from YAML frontmatter
│   ├── config/                  # parse the single `template` key from config.toml
│   ├── scaffold/                # init form (huh) + static fallback + .md writer
│   └── fonts/                   # required-font preflight
├── templates/                   # template.typ, lib.typ, typst.toml + embed.go (package templates,
│                                 #   //go:embed → exported embed.FS; imported by internal/pkgcache)
├── examples/                    # report.md, references.bib, sources.txt (reused)
└── .github/workflows/           # CI + release (goreleaser)
```

`internal/*` packages are small and independently testable. The bash `mdtypst` and `test/*.sh`
are **removed** once the Go binary reaches parity (templates/examples stay).

## Config & frontmatter handling

- **Config** (`~/.config/mdtypst/config.toml`): only `template = "..."` is read. Hand-parse:
  skip comments/blank lines, match the `template` key, strip quotes, expand `~`. No TOML lib.
- **Frontmatter**: to choose the template before generating the driver, scan the leading
  `---`…`---` block for a `template:` line (mirroring the bash `extract_template_from_metadata`).
  No YAML lib — cmarker decodes the full frontmatter inside Typst at compile time.

## Testing

- **Unit (Go):** driver generation (correct imports, `--input mdfile` wiring, conditional append
  blocks), template resolution priority, config parsing, frontmatter `template:` scan, scaffold
  output (valid frontmatter), font preflight (with a stubbed `typst fonts`). With the basename now
  passed via `--input`, the driver text carries no user string — the prior `"`-escaping test is
  replaced by a test asserting `sys.inputs` is read, not interpolated.
- **Integration:** shell out to `typst` to compile `examples/report.md` and assert a multi-page
  PDF (the v2 smoke test, reimplemented in Go via `testing` + a build tag or env guard so it can
  be skipped where typst is absent).
- **Version-drift test (enforced, not a note):** a unit test asserts the embedded `<ver>` constant,
  the `templates/typst.toml` version, and the `@local/mdtypst:<ver>` import string in the driver
  all match — failing CI if they drift.
- **CI:** GitHub Actions — `setup-typst`, `go test ./...`, run the integration test (fonts absent
  → proves fallback). Release job separate.

## Build & distribution

- **GoReleaser** builds linux/darwin × amd64/arm64 (with **universal macOS binaries**,
  `replace: true`), and attaches binaries + **Fang-generated shell completions and man pages** to
  **GitHub Releases**. It updates:
  - a **Homebrew cask** via the `homebrew_casks` pipe (the modern replacement for the deprecated
    `brews` pipe; `depends "typst"`, installs completions/manpages),
  - an **AUR** binary package via the native `aurs` pipe (`depends=(typst)`, installs the man
    page),
  both pointing at the release artifacts.
- **Version injection:** GoReleaser ldflags set the version/commit, passed to Fang
  (`fang.WithVersion`/commit) so `--version` reports real build info.
- `typst` is a declared runtime dependency (not embedded); package managers install it. cmarker is
  fetched by typst on first compile.

## Migration / parity

1. Stand up the Go binary to parity (compile/watch/check/init + resolution + driver + template
   install), verified against the existing `examples/`.
2. **Tag the last bash release** (so mid-migration users can pin it), then remove the bash
   `mdtypst` and `test/*.sh`; replace with the Go binary + Go tests.
3. Update `README.md` / `CLAUDE.md` / `TEMPLATE_GUIDE.md` for the Go tool and install methods.
4. Cut a tagged release through GoReleaser; add the Homebrew cask + AUR package.

## Risks / open items

- **`@local/mdtypst` namespace squatting:** installing into the user's `local/` packages dir is
  conventional but shared. Mitigation available: app-private dir + `TYPST_PACKAGE_PATH` (see
  Template distribution). Default stays conventional; low risk.
- **Template/binary version sync:** the embedded `<ver>`, `typst.toml`, the driver import, and
  (later) the Universe release must stay aligned — enforced by the version-drift test (see
  Testing), not just a note.
- **Charm v2 module coherence:** the entire shared-theme/cohesion goal depends on one Lip Gloss
  major across Fang/Huh/direct use; pin the v2 stack at setup and keep `go.mod` from pulling v1.
- **Huh in non-TTY/CI contexts:** must detect no-TTY and fall back to the static scaffold; covered
  by the `init` design and a test.
- **Universe publishing (deferred):** confirm whether it should be pulled into v1 (currently
  out). The CLI does not depend on it.
- **First-run network:** cmarker fetch requires network once; documented (offline embedding was
  declined).
