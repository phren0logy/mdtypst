package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/fonts"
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
	c := &cobra.Command{
		Use:   "compile <doc.md> [out.pdf]",
		Short: "Generate the driver and optionally compile to PDF",
		Args:  cobra.RangeArgs(1, 2),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 2 { // driver-only (no out.pdf) → don't pay for a font check
				return nil
			}
			if typstcli.Available() {
				if w := fonts.Warn(mustFonts()); w != "" {
					fmt.Fprintln(cmd.ErrOrStderr(), w)
				}
			}
			return nil
		},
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
			res, compileErr := typstcli.Compile(ref.Root, drv, out, filepath.Base(md), values)
			// Reported before the error check, and unconditionally: a font the
			// document asked for and did not get is true whether or not the
			// compile went on to fail, and a silently-substituted typeface in a
			// document someone signs is exactly the failure this reporting
			// exists for. typst gives it to us only as stderr warnings with
			// exit 0, so nothing downstream sees it unless we say it here.
			if w := fonts.SubstitutionWarning(res.UnresolvedFonts); w != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), w)
			}
			if compileErr != nil {
				// typst already printed its diagnostics; keep our message terse.
				return fmt.Errorf("typst could not compile %s", filepath.Base(md))
			}
			if strictFonts && len(res.UnresolvedFonts) > 0 {
				// Phrased to lead with a plain word: Fang title-cases the first
				// word of a rendered error, which would mangle a flag name.
				return fmt.Errorf("the PDF at %s does not use the typefaces the template requested — typst could not find %s (--strict-fonts)",
					out, strings.Join(res.UnresolvedFonts, ", "))
			}
			return nil
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "template (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	c.Flags().StringArrayVar(&varFlags, "var", nil, "set a template variable (repeatable): --var name=value (appears in shell history)")
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; use declared defaults")
	// Opt-in, because the default template's chains deliberately name faces
	// that exist only on Windows or macOS, so on any one machine some entry is
	// normally unavailable and a hard failure would be wrong by default. It is
	// the flag for an unattended caller that must not ship a document in a
	// substituted typeface: it is strictly stronger than the role preflight,
	// since a missing role font always produces an unresolved family here.
	c.Flags().BoolVar(&strictFonts, "strict-fonts", false, "exit non-zero if typst could not find every font family the document requested")
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return []string{"pdf"}, cobra.ShellCompDirectiveFilterFileExt
	}
	return c
}
