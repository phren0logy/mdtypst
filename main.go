package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/phren0logy/mdtypst/cmd"
)

var version = "dev" // overridden by -ldflags at release time

func main() {
	if err := fang.Execute(context.Background(), cmd.NewRoot(), fang.WithVersion(version)); err != nil {
		os.Exit(1)
	}
}
