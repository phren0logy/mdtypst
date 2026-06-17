package cmd

import "github.com/spf13/cobra"

// NewRoot builds the mdtypst root command. Subcommands are attached by their
// own files via init-style AddCommand in later tasks.
func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "mdtypst",
		Short:         "Markdown to PDF via Typst + cmarker",
		SilenceUsage:  true,
		SilenceErrors: true, // Fang renders errors
	}
	return root
}
