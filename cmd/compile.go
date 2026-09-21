package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

// mustFonts calls typstcli.Fonts and returns nil on error (non-fatal).
func mustFonts() []string {
	f, _ := typstcli.Fonts()
	return f
}

func newCompileCmd() *cobra.Command {
	var tmpl string
	var varFlags []string
	var noInput bool
	var strictFonts bool
	var requireFonts []string
	var allowUnmeasuredTypst bool
	// `typst fonts` is a subprocess; the preflight already pays for it, so the
	// gate below reuses the same list instead of asking twice.
	var installedFonts []string
	var installedKnown bool
	loadInstalled := func() []string {
		if !installedKnown {
			installedFonts, installedKnown = mustFonts(), true
		}
		return installedFonts
	}
	c := &cobra.Command{
		Use:   "compile <doc.md> [out.pdf]",
		Short: "Generate the driver and optionally compile to PDF",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			md := args[0]
			if _, err := os.Stat(md); err != nil {
				return fmt.Errorf("input file not found: %s", md)
			}
			// outTemplate may itself contain {{name}} placeholders (filled from
			// collected variable values below), so the extension check below
			// only inspects the raw template, not a resolved path — see the
			// ordering note above collectVars in this function.
			var outTemplate string
			if len(args) == 2 {
				outTemplate = args[1]
			}
			// Check the extension on the RAW template immediately, before
			// resolveTemplate, driver.Write, or variable collection — so an
			// obviously-wrong extension fails instantly instead of only after
			// the interactive variable-collection form. This is safe to check
			// twice: Slug (internal/vars/path.go) never introduces '.' or '/'
			// into a substituted value, so the position of the last '.' in the
			// template is invariant under substitution — this raw check and
			// the post-substitution check below always agree. The
			// post-substitution check is kept as a safety net.
			if outTemplate != "" && strings.ToLower(filepath.Ext(outTemplate)) != ".pdf" {
				return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(outTemplate))
			}
			// The driver this is about to write imports signature-block and
			// appendix from the bundled package, so a compile under a package
			// this build did not install is a document this build cannot
			// account for. main() has already tried; Require says so out loud.
			if _, err := pkgcache.Require(); err != nil {
				return err
			}
			ref, err := resolveTemplate(tmpl, md)
			if err != nil {
				return err
			}
			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				return err
			}
			if outTemplate == "" {
				// Driver-only mode never invokes typst, so collecting values
				// would only throw them away.
				fmt.Fprintln(cmd.OutOrStdout(), "Generated driver:", drv)
				return nil
			}
			// Variables are collected BEFORE the output path is resolved, so an
			// interactively-typed answer (never just a --var, which lands in
			// shell history) is available to name the file — see buildOutputPath.
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			out, err := buildOutputPath(md, outTemplate, values)
			if err != nil {
				return err
			}
			// Safety-net re-check against the FINAL, substituted path: a
			// template like out/{{case}}.pdf must still pass (it ends in
			// .pdf), while a bad final extension is still rejected. This
			// duplicates the raw-template check above rather than replacing
			// it — see the comment there for why both checks always agree.
			if strings.ToLower(filepath.Ext(out)) != ".pdf" {
				return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
			}
			// typst writes to a scratch path beside the destination, which is
			// promoted only once the compile AND the font gates have passed.
			// A gate that rejects a document and still leaves it at the path
			// the caller named has not rejected anything — the next step in a
			// pipeline picks the file up regardless of the exit status.
			pending, err := newPendingOutput(out)
			if err != nil {
				return err
			}
			defer pending.cleanup()

			// The preflight runs here rather than in a PersistentPreRunE
			// because it needs the RESOLVED template: the chains it checks are
			// read out of whichever template this compile will use, and that is
			// not known until resolveTemplate has run. It warns and never
			// refuses — see runFontPreflight.
			var pre fontPreflight
			if typstcli.Available() {
				pre = runFontPreflight(cmd, ref, md, loadInstalled())
			}

			res, compileErr := typstcli.Compile(cmd.ErrOrStderr(), ref.Root, drv, pending.path, filepath.Base(md), values)
			// Reported before the error check, and unconditionally: a font the
			// document asked for and did not get is true whether or not the
			// compile went on to fail, and a silently-substituted typeface in a
			// document someone signs is exactly the failure this reporting
			// exists for. typst gives it to us only as stderr warnings with
			// exit 0, so nothing downstream sees it unless we say it here.
			noteCtx := fonts.NoteContext{Produced: compileErr == nil, Template: noteTemplate(ref)}
			if n := fonts.SubstitutionNote(res.UnresolvedFonts, noteCtx); n != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), n)
			}
			if compileErr != nil {
				// typst already printed its diagnostics; keep our message terse.
				return fmt.Errorf("typst could not compile %s", filepath.Base(md))
			}
			if err := checkFontGates(cmd, res, pre, strictFonts, requireFonts, allowUnmeasuredTypst); err != nil {
				return err
			}
			return pending.promote()
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "template (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	c.Flags().StringArrayVar(&varFlags, "var", nil, "set a template variable (repeatable): --var name=value (appears in shell history)")
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; use declared defaults")
	c.Flags().BoolVar(&strictFonts, "strict-fonts", false, "exit non-zero if a typographic role resolved to no installed font, or if a font diagnostic could not be read")
	c.Flags().StringArrayVar(&requireFonts, "require-font", nil, `exit non-zero if this exact family was unavailable (repeatable): --require-font "Source Sans 3"`)
	c.Flags().BoolVar(&allowUnmeasuredTypst, "allow-unmeasured-typst", false, "let a font gate run on a typst release whose diagnostic wording mdtypst has not measured")
	_ = c.RegisterFlagCompletionFunc("require-font", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		var names []string
		for _, c := range fonts.BundledChains() {
			names = append(names, c.Families...)
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	})
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return []string{"pdf"}, cobra.ShellCompDirectiveFilterFileExt
	}
	return c
}
