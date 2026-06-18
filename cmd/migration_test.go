package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBashToolRemoved(t *testing.T) {
	for _, p := range []string{"../mdtypst", "../test"} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s should be removed in the Go rewrite", filepath.Clean(p))
		}
	}
}
