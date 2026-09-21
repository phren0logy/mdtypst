package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

// splitAtDash separates positional args from post-"--" passthrough args.
// dash is cobra's Command.ArgsLenAtDash() (-1 when no "--" was given).
func splitAtDash(args []string, dash int) (pos, pass []string) {
	if dash < 0 {
		return args, nil
	}
	return args[:dash], args[dash:]
}

func newWatchCmd() *cobra.Command {
	var tmpl string
	var varFlags []string
	var noInput bool
	c := &cobra.Command{
		Use:   "watch <doc.md> [out.pdf] [-- typst-flags...]",
		Short: "Watch a markdown file and auto-compile to PDF on change",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pos, passthrough := splitAtDash(args, cmd.ArgsLenAtDash())
			if len(pos) > 2 {
				return fmt.Errorf("too many positional arguments (got %d, want 1 or 2)", len(pos))
			}
			md := pos[0]
			if _, err := os.Stat(md); err != nil {
				return fmt.Errorf("input file not found: %s", md)
			}
			// outTemplate may itself contain {{name}} placeholders (filled from
			// collected variable values below), so the extension check below
			// only inspects the raw template, not a resolved path — see the
			// ordering note above collectVars in this function.
			var outTemplate string
			if len(pos) == 2 {
				outTemplate = pos[1]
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
			// Variables are collected BEFORE the output path is resolved, so an
			// interactively-typed answer (never just a --var, which lands in
			// shell history) is available to name the file — see buildOutputPath.
			values, err := collectVars(cmd, md, varFlags, noInput)
			if err != nil {
				return err
			}
			var out string
			if outTemplate != "" {
				out, err = buildOutputPath(md, outTemplate, values)
				if err != nil {
					return err
				}
				// Safety-net re-check against the FINAL, substituted path: a
				// template like out/{{case}}.pdf must still pass (it ends in
				// .pdf), while a bad final extension is still rejected. This
				// duplicates the raw-template check above rather than
				// replacing it — see the comment there for why both checks
				// always agree.
				if strings.ToLower(filepath.Ext(out)) != ".pdf" {
					return fmt.Errorf("only .pdf output is supported (got %s)", filepath.Ext(out))
				}
			}
			return typstcli.Watch(ref.Root, drv, out, filepath.Base(md), values, passthrough)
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
