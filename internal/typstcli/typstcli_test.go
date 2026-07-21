package typstcli

import (
	"slices"
	"strings"
	"testing"
)

func TestCompileArgs(t *testing.T) {
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil)
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md", "--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestCompileArgsWithValues(t *testing.T) {
	// Keys must be sorted so the args are deterministic and testable.
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md",
		map[string]string{"rate": "750", "case": "Smith v. Jones"})
	want := []string{
		"compile", "--root", "/docs",
		"--input", "mdfile=r.md",
		"--input", "var:case=Smith v. Jones",
		"--input", "var:rate=750",
		"--diagnostic-format", "short",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf",
	}
	if !slices.Equal(got, want) {
		t.Errorf("CompileArgs = %v\nwant %v", got, want)
	}
}

func TestPreviewArgs(t *testing.T) {
	got := PreviewArgs("/docs", "/docs/.r.mdtypst.typ", "r.md", nil, []string{"--open"})
	want := []string{
		"preview", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("PreviewArgs = %v\nwant %v", got, want)
	}
}

func TestWatchArgsWithValues(t *testing.T) {
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "", "r.md",
		map[string]string{"case": "X"}, []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"--input", "var:case=X",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}

func TestEmptyValuesEmitNoInputs(t *testing.T) {
	got := CompileArgs("/docs", "/d.typ", "", "r.md", map[string]string{})
	for _, a := range got {
		if strings.HasPrefix(a, "var:") {
			t.Errorf("empty values must emit no var: inputs, got %v", got)
		}
	}
}

func TestTinymistAvailableFalseWithEmptyPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if TinymistAvailable() {
		t.Error("TinymistAvailable should be false when tinymist is not in PATH")
	}
}

func TestWatchArgsNoDiagnosticShortAndPassthrough(t *testing.T) {
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil, []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}
