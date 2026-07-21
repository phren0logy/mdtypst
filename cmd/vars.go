package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	cterm "github.com/charmbracelet/x/term"
	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/internal/vars"
	"github.com/spf13/cobra"
)

// parseVarFlags turns repeated --var name=value flags into a map. The split is
// on the FIRST "=", so a value may itself contain "=".
func parseVarFlags(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(pairs))
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("--var expects name=value (got %q)", p)
		}
		out[k] = v
	}
	return out, nil
}

// collectVars resolves the document's template variables: declarations from
// frontmatter, overrides from --var, the rest from an interactive form when
// stdin and stdout are both a terminal.
func collectVars(cmd *cobra.Command, md string, varFlags []string, noInput bool) (map[string]string, error) {
	decls, err := vars.Declared(md)
	if err != nil {
		return nil, err
	}
	overrides, err := parseVarFlags(varFlags)
	if err != nil {
		return nil, err
	}
	if err := vars.ValidateOverrides(decls, overrides); err != nil {
		return nil, err
	}
	if undeclared, unused, err := vars.Unresolved(md, decls); err == nil {
		if len(undeclared) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"warning: used but not declared in vars: %s\n", strings.Join(undeclared, ", "))
		}
		if len(unused) > 0 {
			fmt.Fprintf(cmd.ErrOrStderr(),
				"warning: declared but never used: %s\n", strings.Join(unused, ", "))
		}
	}
	if names, err := vars.SingleQuoted(md); err == nil && len(names) > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(),
			"warning: placeholder(s) in a single-quoted frontmatter scalar, use double quotes instead: %s\n",
			strings.Join(names, ", "))
	}
	interactive := !noInput &&
		cterm.IsTerminal(uintptr(os.Stdout.Fd())) &&
		cterm.IsTerminal(uintptr(os.Stdin.Fd()))
	return vars.Collect(decls, overrides, interactive, time.Now())
}

// buildOutputPath expands {{name}} placeholders in an output path template
// using values already collected by collectVars — so an interactively-typed
// answer (e.g. a case caption typed into the form) can name the output file
// without ever needing to pass it as --var, which would put it in shell
// history. It also expands a leading "~": the user must quote the whole path
// to protect the "{{" / "}}" from the shell, and that quoting also stops the
// shell from expanding "~", so mdtypst has to do it instead.
//
// Each substituted value is slugged (see vars.Slug) before being spliced
// into the path, which is what keeps a value like "../../etc/passwd" from
// altering the path structure — see vars.ExpandPath for the full slugging
// and error-case rules (undeclared placeholder, empty value).
func buildOutputPath(md, outTemplate string, values map[string]string) (string, error) {
	decls, err := vars.Declared(md)
	if err != nil {
		return "", err
	}
	return vars.ExpandPath(templateref.ExpandHome(outTemplate), values, decls)
}
