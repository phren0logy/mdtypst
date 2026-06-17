// Package ui provides shared Lip Gloss v2 styles, constants, and theme
// constructors reused by Fang (CLI help), Huh (interactive forms), and
// direct terminal output throughout mdtypst.
package ui

import (
	"image/color"

	fang "charm.land/fang/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Color palette used across all UI surfaces.
var (
	accent = lipgloss.Color("#0563C1")
	good   = lipgloss.Color("2") // ANSI green
	bad    = lipgloss.Color("1") // ANSI red
)

// Shared output styles for compile/check results.
var (
	OK   = lipgloss.NewStyle().Foreground(good).Bold(true)
	Err  = lipgloss.NewStyle().Foreground(bad).Bold(true)
	Info = lipgloss.NewStyle().Foreground(accent)
)

// Unicode symbols used in terminal output.
const (
	Check = "✓"
	Cross = "✗"
)

// HuhTheme returns the shared Huh form theme as the huh.Theme interface so
// all interactive forms inherit the same look.  huh.ThemeFunc satisfies the
// interface directly (it has a Theme method).
func HuhTheme() huh.Theme {
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		s := huh.ThemeBase(isDark)
		// Apply accent colour to focused and blurred titles so form prompts
		// share the same palette as the rest of the CLI.
		s.Focused.Title = s.Focused.Title.Foreground(accent)
		s.Blurred.Title = s.Blurred.Title.Foreground(accent)
		return s
	})
}

// FangColorScheme builds the shared Fang color scheme from the terminal's
// light/dark environment.  The function signature matches fang.ColorSchemeFunc
// exactly so it can be passed directly to fang.WithColorSchemeFunc.
//
// Field reference (from go doc charm.land/fang/v2 ColorScheme):
//
//	Title        color.Color          – command name in help header
//	Flag         color.Color          – flag names in usage
//	Command      color.Color          – sub-command names in usage
//	ErrorHeader  [2]color.Color       – [0]=fg [1]=bg for error banner
//	ErrorDetails color.Color          – body of error messages
//	Help         color.Color          – dimmed help text
func FangColorScheme(c lipgloss.LightDarkFunc) fang.ColorScheme {
	// c selects between light and dark variants; we keep a single accent but
	// shift the error highlight to be readable on both backgrounds.
	accentColor := lipgloss.Color("#0563C1")
	goodColor := lipgloss.Color("2")
	badColor := lipgloss.Color("1")

	// ErrorHeader is [2]color.Color: index 0 = foreground, index 1 = background.
	errFg := c(color.White, color.White)
	errBg := badColor

	return fang.ColorScheme{
		Title:        accentColor,
		Flag:         accentColor,
		Command:      accentColor,
		Help:         c(lipgloss.Color("#555555"), lipgloss.Color("#aaaaaa")),
		ErrorHeader:  [2]color.Color{errFg, errBg},
		ErrorDetails: badColor,
		Program:      goodColor,
	}
}
