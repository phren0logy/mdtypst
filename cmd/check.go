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

			// The template-package section exists so the installed template's
			// agreement with this binary is something you can ask about, rather
			// than something you infer from a compile error that names neither
			// the template nor the version.
			res, err := pkgcache.Inspect()
			if err != nil {
				return fmt.Errorf("template package: %w", err)
			}
			mark := ui.OK.Render(ui.Check + " current")
			if res.State != pkgcache.StateCurrent {
				mark = ui.Err.Render(ui.Cross + " " + string(res.State))
			}
			fmt.Fprintf(out, "Template package  @local/mdtypst:%s  %s\n", res.Version, mark)
			fmt.Fprintf(out, "  %s\n", res.Dir)
			fmt.Fprintf(out, "  bundled content  %s\n\n", res.Digest[:12])

			if !typstcli.Available() {
				return errors.New("typst is not installed")
			}
			installed, err := typstcli.Fonts()
			if err != nil {
				return err
			}
			fmt.Fprintln(out, fonts.Table(installed))

			// Both problems are reported rather than just the first: a stale
			// package and a missing font are independent, and either one alone
			// is enough to make the PDF wrong.
			var problems []error
			if res.State != pkgcache.StateCurrent {
				problems = append(problems, errors.New(res.Summary()))
			}
			if len(fonts.Missing(installed)) > 0 {
				problems = append(problems, errors.New("missing required fonts"))
			}
			return errors.Join(problems...)
		},
	}
}
