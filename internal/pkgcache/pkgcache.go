package pkgcache

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/phren0logy/mdtypst/internal/templateref"
	"github.com/phren0logy/mdtypst/templates"
)

func dir() string {
	// TYPST_PACKAGE_PATH, when set, replaces Typst's default local-package
	// root on every platform ({path}/{namespace}/{name}/{version}); honoring
	// it keeps mdtypst and typst pointed at the same directory, and gives
	// tests an override that the typst subprocess also respects.
	if pp := os.Getenv("TYPST_PACKAGE_PATH"); pp != "" {
		return filepath.Join(pp, "local", "mdtypst", templateref.Version)
	}
	return filepath.Join(dataDir(), "typst", "packages", "local", "mdtypst", templateref.Version)
}

// dataDir returns the platform data directory in which the Typst CLI looks
// for local packages (it uses Rust's dirs::data_dir): on macOS that is
// ~/Library/Application Support — not the XDG path, which Typst ignores on
// macOS — and on Linux it is $XDG_DATA_HOME (default ~/.local/share).
func dataDir() string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support")
	}
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return base
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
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
