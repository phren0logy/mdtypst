package cmd

import (
	"errors"
	"os"

	"charm.land/huh/v2"
	cterm "github.com/charmbracelet/x/term"
	"github.com/phren0logy/mdtypst/internal/scaffold"
	"github.com/phren0logy/mdtypst/internal/ui"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	var noInput bool
	c := &cobra.Command{
		Use:   "init [doc.md]",
		Short: "Scaffold a starter Markdown document",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "report.md"
			if len(args) == 1 {
				path = args[0]
			}
			interactive := !noInput && cterm.IsTerminal(uintptr(os.Stdout.Fd())) && cterm.IsTerminal(uintptr(os.Stdin.Fd()))
			if !interactive {
				return scaffold.Write(path, scaffold.Default())
			}
			d := scaffold.Default()
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Title").Value(&d.Title).
						Validate(func(s string) error {
							if s == "" {
								return errors.New("title is required")
							}
							return nil
						}),
					huh.NewInput().Title("Author").Value(&d.Author),
					huh.NewInput().Title("Date").Value(&d.Date),
					huh.NewConfirm().Title("Cover page?").Value(&d.ShowCover),
					huh.NewConfirm().Title("Table of contents?").Value(&d.ShowTOC),
				),
			).WithTheme(ui.HuhTheme())
			if err := form.Run(); err != nil {
				return err
			}
			return scaffold.Write(path, d)
		},
	}
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; write defaults")
	return c
}
