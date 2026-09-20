package main

import (
	"context"
	"fmt"
	"os"

	"charm.land/fang/v2"
	"github.com/phren0logy/mdtypst/cmd"
	"github.com/phren0logy/mdtypst/internal/fontcache"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/ui"
)

var version = "dev" // overridden by -ldflags at release time

func main() {
	// Ensure the embedded @local/mdtypst template package is installed, and
	// refreshed when the installed copy no longer matches this build, before
	// any subcommand runs. Warn on error but continue — help/version don't need
	// the package installed. Say so on stderr when it actually wrote: a silent
	// refresh is how a stale template goes unnoticed, and stderr keeps it out
	// of anything piping stdout.
	if res, err := pkgcache.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, ui.Err.Render(ui.Cross+" template package: "+err.Error()))
	} else if res.Wrote {
		fmt.Fprintln(os.Stderr, ui.Info.Render(res.Summary()))
	}

	// The bundled fonts, on the same terms. typst finds fonts on the system and
	// on --font-path and nowhere else, so a font that only exists inside this
	// binary is one the template asks for and never gets: before this ran,
	// compiling the shipped example printed `no installed font for:
	// heading-font, title-font` while the files sat in the binary printing it.
	//
	// A failure here is a warning, never a stop. The document still compiles —
	// the sans chains fall through to Arial or Helvetica, which is exactly the
	// pre-bundling behaviour — and refusing to run because a font could not be
	// cached would be the missing-font-fails-the-compile rule this project
	// does not have.
	if res, err := fontcache.Ensure(); err != nil {
		fmt.Fprintln(os.Stderr, ui.Err.Render(ui.Cross+" bundled fonts: "+err.Error()+
			" — documents will compile with whatever fonts this machine has"))
	} else if res.Wrote {
		fmt.Fprintf(os.Stderr, "%s\n", ui.Info.Render(
			fmt.Sprintf("installed %d bundled font files (%s)", res.Files, res.Dir)))
	}

	if err := fang.Execute(context.Background(), cmd.NewRoot(),
		fang.WithVersion(version),
		fang.WithColorSchemeFunc(ui.FangColorScheme),
	); err != nil {
		os.Exit(1)
	}
}
