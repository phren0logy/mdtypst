package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/phren0logy/mdtypst/cmd"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/ui"
)

var version = "dev" // overridden by -ldflags at release time

func main() {
	// Ensure the embedded @local/mdtypst template package is installed before
	// any subcommand runs. Log a warning on error but continue — help/version
	// don't need the package installed.
	_ = pkgcache.Ensure()

	if err := fang.Execute(context.Background(), cmd.NewRoot(),
		fang.WithVersion(version),
		fang.WithColorSchemeFunc(ui.FangColorScheme),
	); err != nil {
		os.Exit(1)
	}
}
