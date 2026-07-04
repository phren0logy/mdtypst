package typstcli

import (
	"slices"
	"testing"
)

func TestCompileArgs(t *testing.T) {
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md")
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md", "--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestPreviewArgs(t *testing.T) {
	got := PreviewArgs("/docs", "/docs/.r.mdtypst.typ", "r.md", []string{"--open"})
	want := []string{
		"preview", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("PreviewArgs = %v\nwant %v", got, want)
	}
}

func TestTinymistAvailableFalseWithEmptyPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if TinymistAvailable() {
		t.Error("TinymistAvailable should be false when tinymist is not in PATH")
	}
}

func TestWatchArgsNoDiagnosticShortAndPassthrough(t *testing.T) {
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}
