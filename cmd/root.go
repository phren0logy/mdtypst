package cmd

import "github.com/spf13/cobra"

// NewRoot builds the mdtypst root command with all subcommands attached.
func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "mdtypst",
		Short:         "Markdown to PDF via Typst + cmarker",
		SilenceUsage:  true,
		SilenceErrors: true, // Fang renders errors
	}
	root.AddCommand(newCompileCmd(), newWatchCmd(), newPreviewCmd(), newCheckCmd(), newInitCmd())
	return root
}
