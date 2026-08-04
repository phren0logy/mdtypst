package main

import (
	"context"
	"fmt"
	"os"

	"charm.land/fang/v2"
	"github.com/phren0logy/mdtypst/cmd"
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

	if err := fang.Execute(context.Background(), cmd.NewRoot(),
		fang.WithVersion(version),
		fang.WithColorSchemeFunc(ui.FangColorScheme),
	); err != nil {
		os.Exit(1)
	}
}
