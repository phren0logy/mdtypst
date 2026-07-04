package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/huh/v2"
	cterm "github.com/charmbracelet/x/term"
	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/scaffold"
	"github.com/phren0logy/mdtypst/internal/ui"
	"github.com/spf13/cobra"
)

// scaffoldWithDriver writes the scaffold and its driver, so editor-integrated
// previews (tinymist) work on a fresh document without a compile/preview run.
func scaffoldWithDriver(cmd *cobra.Command, path string, d scaffold.Data) error {
	if err := scaffold.Write(path, d); err != nil {
		return err
	}
	ref, err := resolveTemplate("", path)
	if err != nil {
		return err
	}
	drv, err := driver.Write(path, ref.Import)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Generated driver:", drv)
	return nil
}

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
				return scaffoldWithDriver(cmd, path, scaffold.Default())
			}
			// Start text fields EMPTY (defaults shown as placeholders) so typed
			// input replaces rather than appends to a pre-filled default. Confirm
			// toggles keep their defaults.
			def := scaffold.Default()
			d := def
			d.Title, d.Author, d.Date = "", "", ""
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Title").Value(&d.Title).
						Validate(func(s string) error {
							if strings.TrimSpace(s) == "" {
								return errors.New("title is required")
							}
							return nil
						}),
					huh.NewInput().Title("Author").Placeholder(def.Author).Value(&d.Author),
					huh.NewInput().Title("Date").Placeholder(def.Date).Value(&d.Date),
					huh.NewConfirm().Title("Cover page?").Value(&d.ShowCover),
					huh.NewConfirm().Title("Table of contents?").Value(&d.ShowTOC),
				),
			).WithTheme(ui.HuhTheme())
			if err := form.Run(); err != nil {
				return err
			}
			// Fall back to defaults for any optional field left blank.
			if strings.TrimSpace(d.Author) == "" {
				d.Author = def.Author
			}
			if strings.TrimSpace(d.Date) == "" {
				d.Date = def.Date
			}
			return scaffoldWithDriver(cmd, path, d)
		},
	}
	c.Flags().BoolVar(&noInput, "no-input", false, "skip the interactive form; write defaults")
	return c
}
