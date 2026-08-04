package cmd

import (
	"errors"
	"fmt"

	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/phren0logy/mdtypst/internal/ui"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Report whether the bundled template package and the template fonts are installed",
		Args:  cobra.NoArgs,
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

			if !typstcli.Available() {
				return errors.Join(append(problems, errors.New("typst is not installed"))...)
			}
			installed, err := typstcli.Fonts()
			if err != nil {
				return errors.Join(append(problems, err)...)
			}
			fmt.Fprintln(out, fonts.Table(installed))
			if len(fonts.Missing(installed)) > 0 {
				problems = append(problems, errors.New("missing required fonts"))
			}
			return errors.Join(problems...)
		},
	}
}
