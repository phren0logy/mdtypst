package pkgcache

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/templates"
)

func dir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "typst", "packages", "local", "mdtypst", templateref.Version)
}

// Ensure installs the embedded template package into the Typst local package
// directory for the current version. It is a no-op if the package is already
// installed (typst.toml already exists in the target directory).
func Ensure() error {
	target := dir()
	// Skip installation when already present for this version.
	if _, err := os.Stat(filepath.Join(target, "typst.toml")); err == nil {
		return nil
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(templates.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templates.FS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(target, filepath.Base(p)), b, 0o644)
	})
}
