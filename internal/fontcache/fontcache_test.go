package fontcache

import (
	"os"
	"path/filepath"
	"testing"
)

// Ensure writes the faces AND the licence. The licence is not documentation
// here: the OFL requires it to accompany the fonts, so an installer that wrote
// two .otf files and left it behind would be distributing them without terms.
func TestEnsureInstallsTheFacesAndTheirLicence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	t.Setenv(DirEnv, dir)

	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wrote {
		t.Error("the first Ensure into an empty directory must write")
	}
	for _, name := range []string{"SourceSans3-Regular.otf", "SourceSans3-Semibold.otf", "LICENSE.md"} {
		info, statErr := os.Stat(filepath.Join(dir, name))
		if statErr != nil {
			t.Errorf("%s was not installed: %v", name, statErr)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("%s was installed empty", name)
		}
	}
	if !Installed() {
		t.Error("Installed() is false immediately after a successful Ensure")
	}
}

// The second run is a no-op, so a `typst watch` holding a font file open is not
// handed a fresh inode on every mdtypst invocation.
func TestEnsureIsIdempotent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	t.Setenv(DirEnv, dir)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.Wrote {
		t.Error("a second Ensure over identical content must not write")
	}
}

// Content comparison, not presence: a truncated or replaced font file is
// repaired on the next run, the same rule pkgcache applies to the template.
func TestEnsureRepairsAnAlteredFont(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	t.Setenv(DirEnv, dir)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	face := filepath.Join(dir, "SourceSans3-Regular.otf")
	if err := os.WriteFile(face, []byte("not a font"), 0o644); err != nil {
		t.Fatal(err)
	}
	if Installed() {
		t.Fatal("Installed() must be false when a file's bytes differ from the bundle")
	}
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wrote {
		t.Fatal("Ensure must rewrite an altered font")
	}
	b, err := os.ReadFile(face)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 1000 {
		t.Errorf("the repaired font is %d bytes; it was not restored from the bundle", len(b))
	}
}

// A directory that cannot be written is a warning, not a failure: the document
// still compiles with whatever the machine has, which is exactly the behaviour
// before the fonts were bundled. Installed() must then be false, so no
// --font-path is emitted pointing at nothing.
func TestAnUnwritableDirectoryDoesNotClaimToBeInstalled(t *testing.T) {
	// A path under a regular FILE can never be created, on any platform and
	// without depending on the test running as an unprivileged user.
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(DirEnv, filepath.Join(file, "fonts"))

	if _, err := Ensure(); err == nil {
		t.Error("Ensure should report that it could not write")
	}
	if Installed() {
		t.Error("Installed() must be false when nothing was written")
	}
}
