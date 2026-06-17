# mdtypst v3 — Go + Charmbracelet rewrite

**Date:** 2026-06-17
**Status:** Approved design, pending spec review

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

Unchanged from v2: a thin driver `.typ` is generated beside the `.md`, reads the markdown via
cmarker, applies the template, and conditionally appends signature/appendix/bibliography. The
binary shells out to `typst`.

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

### Template distribution — two tracks, one source

`templates/*.typ` in the repo is the single source of truth.

- **CLI track (v1):** the binary **embeds** the templates via `go:embed`. On each run it
  idempotently ensures they are installed at
  `~/.local/share/typst/packages/local/mdtypst/<ver>/` (writing the files + a generated
  `typst.toml` only when missing/outdated). The driver imports `@local/mdtypst:<ver>`. This keeps
  the CLI **decoupled from Typst Universe**: version-locked to the binary, no dependency on
  Universe review latency, and offline for the template (only cmarker fetches on first run).
- **Universe track (deferred, post-v1):** publish the same source to Typst Universe as
  `@preview/mdtypst` for pure-Typst users. Independent submission workflow; the CLI does not
  depend on it. Documented as future work.

`<ver>` is a single constant in the binary (e.g. `0.1.0`), matched by the embedded `typst.toml`.

## Dependency budget

Each dependency must buy something material:

| Dependency | Buys | Justification |
|---|---|---|
| `spf13/cobra` (+ `pflag`) | subcommand dispatch, arg parsing, completion generation | core CLI structure |
| `charmbracelet/fang` | Charm-styled help / errors / version over Cobra | reuses Lip Gloss already present; cohesive look for a public tool |
| `charmbracelet/huh` | interactive `init` form | high-value onboarding; brings Bubble Tea + Lip Gloss transitively |
| `charmbracelet/lipgloss` | styled `compile`/`check` output | already transitive via Huh; used directly |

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

- **`compile <doc.md> [out.pdf]`** — ensure template installed → generate driver →
  no output: stop after the driver; with output: `typst compile --root <md-dir> <driver> <out.pdf>`.
  Non-`.pdf` output rejected with a clear styled error. `-t` and `--` passthrough preserved.
- **`watch <doc.md> [out.pdf]`** — ensure template installed → generate driver →
  `exec typst watch --root <md-dir> <driver> [out.pdf] [-- passthrough]`. Thin; no Go-side watcher.
- **`init [doc.md]`** — interactive **Huh** form collecting: `title`, `author`, `date`,
  toggles for cover / TOC (+ depth), optional `letterhead` (name/contact/address/services/logo),
  `bibliography` path, `signature` (name/credentials), `appendix` path, `confidentiality`
  (default / custom / off). Writes the `.md` (refuses to overwrite). Non-interactive fallback
  (`--no-input`, or no TTY): writes the static starter scaffold. Flags can pre-fill form fields.
- **`check`** — parse `typst fonts`, report presence of `Equity OT A` / `Concourse OT 3` /
  `Triplicate OT B` (styled ✓/✗); non-zero exit if any missing. Non-fatal warning variant runs
  before `compile`/`watch`.
- **`completion [bash|zsh|fish]`** — Cobra/Fang-generated; also emitted into release archives.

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
├── templates/                   # template.typ, lib.typ (+ generated typst.toml) — embedded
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

- **Unit (Go):** driver generation (correct imports, `read()` basename, `"` escaping, conditional
  append blocks), template resolution priority, config parsing, frontmatter `template:` scan,
  scaffold output (valid frontmatter), font preflight (with a stubbed `typst fonts`).
- **Integration:** shell out to `typst` to compile `examples/report.md` and assert a multi-page
  PDF (the v2 smoke test, reimplemented in Go via `testing` + a build tag or env guard so it can
  be skipped where typst is absent).
- **CI:** GitHub Actions — `setup-typst`, `go test ./...`, run the integration test (fonts absent
  → proves fallback). Release job separate.

## Build & distribution

- **GoReleaser** builds linux/darwin × amd64/arm64, attaches binaries + shell completions to
  **GitHub Releases**, and updates:
  - a **Homebrew tap** formula (`depends_on "typst"`),
  - an **AUR** `PKGBUILD` (`depends=(typst)`),
  both pointing at the release artifacts.
- `typst` is a declared runtime dependency (not embedded); package managers install it. cmarker is
  fetched by typst on first compile.

## Migration / parity

1. Stand up the Go binary to parity (compile/watch/check/init + resolution + driver + template
   install), verified against the existing `examples/`.
2. Remove the bash `mdtypst` and `test/*.sh`; replace with the Go binary + Go tests.
3. Update `README.md` / `CLAUDE.md` / `TEMPLATE_GUIDE.md` for the Go tool and install methods.
4. Cut a tagged release through GoReleaser; add the Homebrew tap + AUR package.

## Risks / open items

- **`@local/mdtypst` namespace squatting:** installing into the user's `local/` packages dir is
  conventional but shared; the package name `mdtypst` must not collide with a user's own. Low risk.
- **Template/binary version sync:** the embedded `<ver>`, `typst.toml`, and (later) the Universe
  release must stay aligned. A single source constant + a CI check mitigates drift.
- **Huh in non-TTY/CI contexts:** must detect no-TTY and fall back to the static scaffold; covered
  by the `init` design and a test.
- **Universe publishing (deferred):** confirm whether it should be pulled into v1 (currently
  out). The CLI does not depend on it.
- **First-run network:** cmarker fetch requires network once; documented (offline embedding was
  declined).
