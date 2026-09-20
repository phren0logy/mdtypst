package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/phren0logy/mdtypst/internal/ui"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	var tmpl string
	c := &cobra.Command{
		Use:   "check [-t <template>]",
		Short: "Report whether the bundled template package and a template's fonts are installed",
		Long: `Report the bundled template package's state and, for the template that will
actually be used, which family each typographic role resolves to.

Without -t the report is about the bundled template. With -t it is about the
template named, whose font chains are read from the template itself — so a
house template is checked against its own chain rather than against ours.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()

			// Every problem is collected and reported, not just the first: a
			// stale package, an absent typst, and a missing font are
			// independent, and each one alone is enough to make the PDF wrong
			// or absent. A diagnostic command that stops at the first finding
			// makes you run it three times.
			var problems []error

			// The template-package section exists so the installed template's
			// agreement with this binary is something you can ask about, rather
			// than something you infer from a compile error that names neither
			// the template nor the version.
			//
			// Note what a "stale" verdict here means in practice: the binary
			// refreshes the package on startup, so by the time check runs it is
			// current unless that refresh could not be applied — an unwritable
			// package directory, most likely.
			res, err := pkgcache.Inspect()
			switch {
			case err != nil:
				fmt.Fprintf(out, "Template package  %s\n\n", ui.Err.Render(ui.Cross+" could not be inspected"))
				problems = append(problems, fmt.Errorf("template package: %w", err))
			default:
				mark := ui.OK.Render(ui.Check + " current")
				if res.State != pkgcache.StateCurrent {
					mark = ui.Err.Render(ui.Cross + " " + string(res.State))
					problems = append(problems, errors.New(res.Summary()))
				}
				fmt.Fprintf(out, "Template package  @local/mdtypst:%s  %s\n", res.Version, mark)
				fmt.Fprintf(out, "  %s\n", res.Dir)
				fmt.Fprintf(out, "  bundled content  %s\n\n", res.Digest[:12])
			}

			// check has no document, so there is no frontmatter `template:` key
			// and no markdown directory. A relative -t is therefore resolved
			// against the working directory, which is where a user typing it
			// means it — and the config file is deliberately not consulted,
			// because this command is a question about a named template, not a
			// rehearsal of what some document would resolve to.
			cwd, err := os.Getwd()
			if err != nil {
				return errors.Join(append(problems, err)...)
			}
			ref, err := templateref.Resolve(expandLocal(tmpl, cwd), cwd)
			if err != nil {
				return errors.Join(append(problems, err)...)
			}

			if !typstcli.Available() {
				return errors.Join(append(problems, errors.New("typst is not installed"))...)
			}
			installed, err := typstcli.Fonts()
			if err != nil {
				return errors.Join(append(problems, err)...)
			}

			chains, src := fonts.TemplateChains(ref, cwd)
			fmt.Fprintf(out, "Template          %s\n\n", ref.Import)
			for _, w := range src.Warnings {
				fmt.Fprintf(out, "  %s\n", ui.Info.Render("note: "+w))
			}
			if len(chains) == 0 {
				// Reported as a problem rather than as a clean bill: a command
				// that prints nothing and exits 0 reads as "all present", which
				// is the one thing this run cannot say.
				problems = append(problems, errors.New("no font chain could be read from "+ref.Import+", so no typographic role was checked"))
				return errors.Join(problems...)
			}
			resolved := fonts.Resolve(chains, installed)
			fmt.Fprintln(out, fonts.Table(resolved))
			if len(fonts.Missing(resolved)) > 0 {
				problems = append(problems, errors.New("a typographic role resolved to no installed font"))
			}
			return errors.Join(problems...)
		},
	}
	c.Flags().StringVarP(&tmpl, "template", "t", "", "report on this template instead of the bundled one (path or @package)")
	_ = c.MarkFlagFilename("template", "typ")
	return c
}
