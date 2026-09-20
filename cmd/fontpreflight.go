package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/spf13/cobra"
)

// fontPreflight is what one run established about the typefaces its document
// will actually be set in.
//
// Chains is empty when nothing could be read, and that is NOT the same as
// nothing being missing: a caller that gates on fonts must treat it as "this
// run checked nothing". Warnings carries the reason in the words it says out
// loud.
type fontPreflight struct {
	Chains   []fonts.Chain
	Resolved []fonts.Resolved
	Source   fonts.Source
}

// checked reports whether any chain was read at all.
func (p fontPreflight) checked() bool { return len(p.Chains) > 0 }

// templateDir is the directory a local template's import path is relative to:
// the markdown's own, because that is where the generated driver sits.
func templateDir(md string) string {
	dir := filepath.Dir(md)
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// runFontPreflight reads the resolved template's font chains, resolves them
// against the installed families, and writes anything it could not establish
// to stderr.
//
// **It never fails a compile.** A missing font is a warning here and nowhere
// else: a user brings their own template and their own fonts, and a tool that
// refused a document because a face was absent would be the reason they could
// not. The two opt-in gates (--strict-fonts, --require-font) are where a
// pipeline that wants a refusal asks for one.
func runFontPreflight(cmd *cobra.Command, ref templateref.Ref, md string, installed []string) fontPreflight {
	chains, src := fonts.TemplateChains(ref, templateDir(md))
	for _, w := range src.Warnings {
		fmt.Fprintln(cmd.ErrOrStderr(), "note: "+w)
	}
	// Not about fonts, but it belongs to the same question — "will this
	// template actually produce the document it describes?" — and it is read
	// off the same file at the same moment. A template that redefines
	// signature-block or appendix is redefining something the driver never
	// asks it for, and today that is silent: see fonts.ShadowedHelpers.
	if n := fonts.ShadowedHelperNote(fonts.ShadowedHelpers(ref, templateDir(md))); n != "" {
		fmt.Fprintln(cmd.ErrOrStderr(), n)
	}

	p := fontPreflight{Chains: chains, Source: src}
	if len(chains) == 0 {
		return p
	}
	p.Resolved = fonts.Resolve(chains, installed)
	if w := fonts.Warn(p.Resolved); w != "" {
		fmt.Fprintln(cmd.ErrOrStderr(), w)
	}
	return p
}

// noteTemplate is the spec SubstitutionNote points a user at, or "" for the
// bundled template (where plain `mdtypst check` already reports the right
// thing).
func noteTemplate(ref templateref.Ref) string {
	if ref.IsBundled() {
		return ""
	}
	return ref.Import
}
