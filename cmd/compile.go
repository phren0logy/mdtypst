package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

func newCompileCmd() *cobra.Command {
	var tmpl string
	c := &cobra.Command{
		Use:   "compile <doc.md> [out.pdf]",
		Short: "Generate the driver and optionally compile to PDF",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			md := args[0]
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
			return typstcli.Compile(ref.Root, drv, out, filepath.Base(md))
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
