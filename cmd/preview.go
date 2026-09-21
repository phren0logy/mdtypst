package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

func newPreviewCmd() *cobra.Command {
	var tmpl string
	var varFlags []string
	var noInput bool
	c := &cobra.Command{
		Use:   "preview <doc.md> [-- tinymist-flags...]",
		Short: "Live browser preview via tinymist (edit the .md, save, watch it re-render)",
		Long: `Generate the driver and run "tinymist preview" on it. The preview opens in
a browser and re-renders on every save of the markdown file.

Requires tinymist (https://github.com/Myriad-Dreamin/tinymist) in PATH.
Flags after -- are passed to tinymist, e.g.:

  mdtypst preview doc.md -- --open`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pos, passthrough := splitAtDash(args, cmd.ArgsLenAtDash())
			if len(pos) > 1 {
				return fmt.Errorf("too many positional arguments (got %d, want 1)", len(pos))
			}
			md := pos[0]
			if _, err := os.Stat(md); err != nil {
				return fmt.Errorf("input file not found: %s", md)
			}
			if !typstcli.TinymistAvailable() {
				return fmt.Errorf("tinymist not found in PATH — install it to use preview (https://github.com/Myriad-Dreamin/tinymist)")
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
			// After the template is resolved, because the chains checked are
			// read out of the template this run will actually use. Warns and
			// never refuses — see runFontPreflight.
			if typstcli.Available() {
				runFontPreflight(cmd, ref, md, mustFonts())
			}
			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				return err
			}
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			return typstcli.Preview(ref.Root, drv, filepath.Base(md), values, passthrough)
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
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return c
}
