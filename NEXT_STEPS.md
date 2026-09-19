# mdtypst — Next Steps (scratch)

Status as of the v3 Go + Charmbracelet rewrite (merged to `main`, latest commit `4b8569a`).
The CLI works end-to-end; the tool is installable with `go install .` (binary on PATH).

## Now: manual testing (in progress)

Exercise the installed binary as a user would:
- `mdtypst init doc.md` (interactive Huh form) and `mdtypst init doc.md --no-input` (static scaffold).
- `mdtypst compile doc.md doc.pdf` — quiet output after the polish pass.
- `mdtypst compile examples/report.md out.pdf` — full showcase (cover / TOC / letterhead / bibliography / signature / appendix); 4-page PDF with PDF metadata.
- `mdtypst watch doc.md doc.pdf` — edit-and-save loop (Ctrl-C to stop).
- `mdtypst check` — fallback-aware per-role report (see resolved note below).
- Error paths: missing input, `.html` output, `init` over an existing file, custom `-t ./tpl.typ`.

## Resolved decisions

- **Cover-title font (resolved).** `check` is now **fallback-aware**: it validates each font *role*
  (Body / Headings / Cover title / Monospace) against its whole Butterick fallback chain and reports
  the actual font it resolves to. The cover title's `Concourse OT 6` falls back to the older-named
  `Concourse 6` (installed here), so the title already renders in the intended bold weight and
  `check` passes. No font purchase or template change needed. (`internal/fonts/fonts.go` now uses
  `Roles` instead of a flat `Required` list.)

## Release / distribution (when manual testing passes)

Nothing is published yet. To ship v0.1.0:
1. Create the `phren0logy/homebrew-tap` GitHub repo (empty is fine; GoReleaser populates it).
2. Create the AUR `mdtypst-bin` package + an AUR account/SSH key.
3. Add repo secrets and a release workflow (`goreleaser release` on tag push):
   `GITHUB_TOKEN` (or a PAT with tap-repo write) and the AUR SSH key.
4. Tag `v0.1.0` and push the tag → GoReleaser builds linux/darwin × amd64/arm64 (universal mac
   binary), creates the GitHub Release, and updates the Homebrew cask + AUR package.
5. Verify install paths: `brew install --cask phren0logy/tap/mdtypst`, `yay -S mdtypst-bin`,
   `go install github.com/phren0logy/mdtypst@latest`.

`.goreleaser.yaml` is already written and passes `goreleaser check`.

## Deferred features (post-v1, accepted during design)

- **Typst Universe publish:** submit the template as `@preview/mdtypst` so pure-Typst users can
  `#import` it. Source of truth is `templates/` (single source for the embed + Universe).
- **Rich `init` form:** add `huh.NewFilePicker` path fields + conditional `NewGroup().WithHideFunc`
  clusters for `letterhead` / `signature` / `appendix` / `bibliography`. The scaffold currently
  emits these as commented frontmatter; the form only collects core fields.
- **Package completions/man pages into the release:** Fang generates shell completions
  (`mdtypst completion <shell>`) and man pages at runtime, but GoReleaser doesn't yet install them
  into the Homebrew cask / AUR package. Wire a `before.hooks` step that generates them and attach
  via `archives.files` + the cask/AUR install stanzas.

## Known minor notes (non-blocking)

- `watch` still streams typst's native output including `unknown font family` warnings, one per
  unresolvable family per span. `compile` collapses them into a single `font substitution:` line
  (it passes `--diagnostic-format short`; watch uses the multi-line "human" format, which is
  harder to line-filter cleanly). Neither one hides them any more. Acceptable for an interactive
  session; `--strict-fonts` and `--require-font` exist for unattended ones and are
  `compile`-only.
- The bash tool (pre-rewrite) is preserved at the `bash-final` git tag.

## References

- Spec: `docs/superpowers/specs/2026-06-17-go-charm-rewrite-design.md`
- Plan: `docs/superpowers/plans/2026-06-17-go-charm-rewrite.md`
- Architecture / package map: `CLAUDE.md`
