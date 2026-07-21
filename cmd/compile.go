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
			// collected variable values below), so it is NOT validated here —
			// see the ordering note above collectVars in this function.
			var outTemplate string
			if len(args) == 2 {
				outTemplate = args[1]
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
			// The extension check runs against the FINAL, substituted path: a
			// template like out/{{case}}.pdf must pass (it ends in .pdf), while
			// a bad final extension is still rejected — deliberately after
			// substitution, not on the raw argument.
			if strings.ToLower(filepath.Ext(out)) != ".pdf" {
				return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
			}
			if err := typstcli.Compile(ref.Root, drv, out, filepath.Base(md), values); err != nil {
				// typst already printed its diagnostics; keep our message terse.
				return fmt.Errorf("typst could not compile %s", filepath.Base(md))
			}
			return nil
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "template (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	c.Flags().StringArrayVar(&varFlags, "var", nil, "set a template variable (repeatable): --var name=value (appears in shell history)")
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; use declared defaults")
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return []string{"pdf"}, cobra.ShellCompDirectiveFilterFileExt
	}
	return c
}
