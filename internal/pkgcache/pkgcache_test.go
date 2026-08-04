package pkgcache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

func TestEnsureInstallsPackage(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateMissing || !res.Wrote {
		t.Errorf("first Ensure: got state=%q wrote=%v, want state=%q wrote=true", res.State, res.Wrote, StateMissing)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	for _, f := range []string{"typst.toml", "mdtypst.typ", "template.typ", "lib.typ"} {
		if _, err := os.Stat(filepath.Join(base, f)); err != nil {
			t.Errorf("missing installed file %s: %v", f, err)
		}
	}
}

// TestEnsureIsIdempotent pins the no-op path: a second run must find the
// package current, report that it did not write, and leave the files alone. A
// refresh-on-every-invocation fix would trade a silent staleness bug for a
// silent performance bug, so "wrote nothing" is asserted on the bytes' mtimes,
// not only on the reported state.
func TestEnsureIsIdempotent(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	stamp := time.Now().Add(-2 * time.Hour)
	names := []string{"typst.toml", "mdtypst.typ", "template.typ", "lib.typ"}
	for _, n := range names {
		if err := os.Chtimes(filepath.Join(base, n), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	res, err := Ensure()
	if err != nil {
		t.Fatalf("second Ensure: %v", err)
	}
	if res.State != StateCurrent || res.Wrote {
		t.Errorf("second Ensure: got state=%q wrote=%v, want state=%q wrote=false", res.State, res.Wrote, StateCurrent)
	}
	for _, n := range names {
		fi, err := os.Stat(filepath.Join(base, n))
		if err != nil {
			t.Fatal(err)
		}
		if !fi.ModTime().Equal(stamp) {
			t.Errorf("%s was rewritten by a no-op Ensure (mtime %v, want %v)", n, fi.ModTime(), stamp)
		}
	}
}

// TestEnsureRefreshesStaleContent is the regression test for the defect this
// package's version-keyed check could not see: a template whose API changed
// under an unchanged version. The installed copy here carries the pre-rename
// appendix() signature; the version directory is present and correctly named,
// so nothing but a content comparison can tell it is wrong.
func TestEnsureRefreshesStaleContent(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	lib := filepath.Join(base, "lib.typ")
	fresh, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(fresh),
		`#let appendix(file-content, title: "Appendix: Sources of Information", source: none)`,
		`#let appendix(file-content, subtitle: "Sources of Information", source: none)`, 1)
	if stale == string(fresh) {
		t.Fatal("could not build a stale lib.typ: the appendix signature this test edits has moved; update the replacement above")
	}
	if err := os.WriteFile(lib, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, err := Inspect(); err != nil {
		t.Fatal(err)
	} else if got.State != StateStale || got.Wrote {
		t.Errorf("Inspect on a stale install: got state=%q wrote=%v, want state=%q wrote=false", got.State, got.Wrote, StateStale)
	}
	if b, err := os.ReadFile(lib); err != nil {
		t.Fatal(err)
	} else if string(b) != stale {
		t.Error("Inspect rewrote lib.typ; it must not write")
	}

	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateStale || !res.Wrote {
		t.Errorf("Ensure on a stale install: got state=%q wrote=%v, want state=%q wrote=true", res.State, res.Wrote, StateStale)
	}
	got, err := os.ReadFile(lib)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(fresh) {
		t.Errorf("lib.typ was not refreshed: still contains %q", firstAppendixLine(string(got)))
	}
}

// TestEnsureRestoresMissingFile covers the other half of staleness: typst.toml
// present (so the old presence check passed) with a package file gone, which is
// what an install interrupted partway leaves behind.
func TestEnsureRestoresMissingFile(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	if err := os.Remove(filepath.Join(base, "template.typ")); err != nil {
		t.Fatal(err)
	}
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateStale || !res.Wrote {
		t.Errorf("got state=%q wrote=%v, want state=%q wrote=true", res.State, res.Wrote, StateStale)
	}
	if _, err := os.Stat(filepath.Join(base, "template.typ")); err != nil {
		t.Errorf("template.typ was not restored: %v", err)
	}
}

// TestEnsureLeavesUnrelatedFilesAlone pins the deliberate limit on the refresh:
// it replaces what the bundle carries and deletes nothing else.
func TestEnsureLeavesUnrelatedFilesAlone(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	extra := filepath.Join(base, "notes.txt")
	if err := os.WriteFile(extra, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateCurrent || res.Wrote {
		t.Errorf("an unrelated file must not make the package stale: got state=%q wrote=%v", res.State, res.Wrote)
	}
	if b, err := os.ReadFile(extra); err != nil || string(b) != "mine" {
		t.Errorf("unrelated file was clobbered: %q, %v", b, err)
	}
}

// TestEnsureRefreshesStaleManifest covers the manifest itself. typst.toml is
// the file the install elects as its presence marker AND the file whose
// `version` field typst matches against the directory name, so it is the one
// file a comparison must not skip.
func TestEnsureRefreshesStaleManifest(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	toml := filepath.Join(data, "local", "mdtypst", templateref.Version, manifest)
	fresh, err := os.ReadFile(toml)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(toml, []byte(strings.Replace(string(fresh), `version = "`+templateref.Version+`"`, `version = "0.0.1"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateStale || !res.Wrote {
		t.Errorf("a drifted %s must be stale: got state=%q wrote=%v", manifest, res.State, res.Wrote)
	}
	if got, _ := os.ReadFile(toml); string(got) != string(fresh) {
		t.Errorf("%s was not refreshed: %q", manifest, got)
	}
}

// TestInstallOrderWritesManifestLast pins the ordering the missing/complete
// distinction depends on.
func TestInstallOrderWritesManifestLast(t *testing.T) {
	files, err := bundle()
	if err != nil {
		t.Fatal(err)
	}
	order := installOrder(files)
	if len(order) != len(files) {
		t.Fatalf("installOrder returned %d names for %d files: %v", len(order), len(files), order)
	}
	if order[len(order)-1] != manifest {
		t.Errorf("installOrder must write %s last, got %v", manifest, order)
	}
}

// TestInstallDoesNotFollowSymlinks pins that a refresh replaces a package file
// rather than writing through it. os.WriteFile would open through the link and
// put the bundled bytes in a file this installer never created.
func TestInstallDoesNotFollowSymlinks(t *testing.T) {
	data := t.TempDir()
	t.Setenv("TYPST_PACKAGE_PATH", data)
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(data, "local", "mdtypst", templateref.Version)
	outside := filepath.Join(t.TempDir(), "not-ours.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(base, "lib.typ")
	if err := os.Remove(lib); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, lib); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := Ensure(); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(outside); err != nil || string(b) != "untouched" {
		t.Errorf("the install wrote through a symlink: %s now contains %q (%v)", outside, b, err)
	}
	if fi, err := os.Lstat(lib); err != nil {
		t.Fatal(err)
	} else if fi.Mode()&os.ModeSymlink != 0 {
		t.Error("lib.typ is still a symlink; the refresh did not replace it")
	}
}

func TestInspectReportsMissing(t *testing.T) {
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	res, err := Inspect()
	if err != nil {
		t.Fatal(err)
	}
	if res.State != StateMissing || res.Wrote {
		t.Errorf("got state=%q wrote=%v, want state=%q wrote=false", res.State, res.Wrote, StateMissing)
	}
	if _, err := os.Stat(res.Dir); !os.IsNotExist(err) {
		t.Errorf("Inspect created %s; it must not write", res.Dir)
	}
}

// TestDigestChangesWithContent is the property the refresh rests on: the digest
// is a function of the bundled bytes, so any template edit moves it whether or
// not the package version moves with it.
func TestDigestChangesWithContent(t *testing.T) {
	files, err := bundle()
	if err != nil {
		t.Fatal(err)
	}
	before := digest(files)
	if before != digest(files) {
		t.Fatal("digest is not stable across calls")
	}
	files["lib.typ"] = append(files["lib.typ"], '\n')
	if after := digest(files); after == before {
		t.Error("digest did not change after a one-byte template edit")
	}
	if got, err := Digest(); err != nil || got != before {
		t.Errorf("Digest() = %q, %v; want the bundled digest %q", got, err, before)
	}
}

func TestVersionDrift(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "typst.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `version = "` + templateref.Version + `"`; !strings.Contains(string(b), want) {
		t.Errorf("typst.toml version != templateref.Version (%s)", templateref.Version)
	}
	// The driver's import string must carry the same version (spec drift req).
	imp := "@local/mdtypst:" + templateref.Version
	if !strings.Contains(driver.Render(imp, "doc.md"), imp) {
		t.Errorf("driver import string does not match version %s", templateref.Version)
	}
}

func firstAppendixLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "#let appendix(") {
			return line
		}
	}
	return "(no appendix signature found)"
}
