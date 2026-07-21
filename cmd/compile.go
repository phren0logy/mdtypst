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
			var out string
			if len(args) == 2 {
				out = args[1]
				if strings.ToLower(filepath.Ext(out)) != ".pdf" {
					return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
				}
			}
			ref, err := resolveTemplate(tmpl, md)
			if err != nil {
				return err
			}
			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				return err
			}
			if out == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "Generated driver:", drv)
				return nil
			}
			if err := typstcli.Compile(ref.Root, drv, out, filepath.Base(md), nil); err != nil {
				// typst already printed its diagnostics; keep our message terse.
				return fmt.Errorf("typst could not compile %s", filepath.Base(md))
			}
			return nil
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "template (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return []string{"pdf"}, cobra.ShellCompDirectiveFilterFileExt
	}
	return c
}
