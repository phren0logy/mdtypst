package cmd

import (
	"fmt"

	"github.com/phren0logy/mdtypst/internal/fonts"
	"github.com/phren0logy/mdtypst/internal/typstcli"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Report whether the template fonts are installed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !typstcli.Available() {
				return fmt.Errorf("typst is not installed")
			}
			installed, err := typstcli.Fonts()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), fonts.Table(installed))
			if len(fonts.Missing(installed)) > 0 {
				return fmt.Errorf("missing required fonts")
			}
			return nil
		},
	}
}
