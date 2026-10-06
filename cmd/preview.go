package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/previewbody"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

func newPreviewCmd() *cobra.Command {
	var tmpl string
	var varFlags []string
	var noInput bool
	var bodyFile string
	c := &cobra.Command{
		Use:   "preview <doc.md> [-- tinymist-flags...]",
		Short: "Live browser preview via tinymist (edit the .md, save, watch it re-render)",
		Long: `Generate the driver and run "tinymist preview" on it. The preview opens in
a browser and re-renders on every save of the markdown file.

Requires tinymist (https://github.com/Myriad-Dreamin/tinymist) in PATH.
Flags after -- are passed to tinymist, e.g.:

  mdtypst preview doc.md -- --open

--body-file <path.typ> is an opt-in mode for click-to-source: mdtypst writes
cmarker's generated Typst for the document body to that file (rewriting it on
every change of the markdown) and the driver imports it instead of evaluating
it, so a click in the preview resolves to a line of that file. The rendered
pages are meant to be identical to the default mode. The file must be inside
the typst root, and typst must be in PATH.`,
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
			if bodyFile != "" {
				return previewWithBodyFile(cmd, ref, md, bodyFile, varFlags, noInput, passthrough)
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
	c.Flags().StringVar(&bodyFile, "body-file", "", "write the body's generated Typst to this .typ file and import it (click-to-source); rewritten on every change")
	_ = c.MarkFlagFilename("body-file", "typ")
	c.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == 0 {
			return []string{"md"}, cobra.ShellCompDirectiveFilterFileExt
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return c
}

// bodyPollInterval is how often --body-file mode checks the markdown for a
// change. A var so a test can shorten it.
var bodyPollInterval = 200 * time.Millisecond

// previewWithBodyFile is `preview --body-file`: the body file is generated
// before tinymist starts, so the driver's import always resolves, and is kept
// current for as long as tinymist runs.
func previewWithBodyFile(cmd *cobra.Command, ref templateref.Ref, md, bodyFile string, varFlags []string, noInput bool, passthrough []string) error {
	if !typstcli.Available() {
		return fmt.Errorf("--body-file needs typst in PATH to generate the body file")
	}
	mdAbs, err := filepath.Abs(md)
	if err != nil {
		return err
	}
	bodyAbs, err := filepath.Abs(bodyFile)
	if err != nil {
		return err
	}
	b := previewbody.Body{Root: ref.Root, MdPath: mdAbs, BodyPath: bodyAbs}
	if err := b.Validate(); err != nil {
		return err
	}
	imp, err := b.ImportPath()
	if err != nil {
		return err
	}
	drv, err := driver.WriteWith(md, ref.Import, driver.Options{BodyImport: imp})
	if err != nil {
		return err
	}
	b.Values, err = collectVars(cmd, md, varFlags, noInput)
	if err != nil {
		return err
	}
	last, err := b.Refresh()
	if err != nil {
		return fmt.Errorf("could not generate the --body-file: %w", err)
	}
	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()
	go previewbody.Watch(ctx, b, last, bodyPollInterval, cmd.ErrOrStderr())
	return typstcli.Preview(ref.Root, drv, filepath.Base(md), b.Values, passthrough)
}
