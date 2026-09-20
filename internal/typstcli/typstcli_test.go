package typstcli

import (
	"slices"
	"strings"
	"testing"
)

func TestCompileArgs(t *testing.T) {
	got := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil, nil)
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
		map[string]string{"rate": "750", "case": "Smith v. Jones"}, nil)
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
	got := PreviewArgs("/docs", "/docs/.r.mdtypst.typ", "r.md", nil, nil, []string{"--open"})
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
		map[string]string{"case": "X"}, nil, []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"--input", "var:case=X",
		"/docs/.r.mdtypst.typ", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}

func TestInputArgsValueContainingEquals(t *testing.T) {
	// The split on "=" happens only when parsing --var flags (cmd/vars.go);
	// once a value reaches here it must pass through untouched, so "a=b"
	// stays a single argv element rather than being cut again.
	got := inputArgs(map[string]string{"note": "a=b"})
	want := []string{"--input", "var:note=a=b"}
	if !slices.Equal(got, want) {
		t.Errorf("inputArgs = %v\nwant %v", got, want)
	}
}

func TestEmptyValuesEmitNoInputs(t *testing.T) {
	got := CompileArgs("/docs", "/d.typ", "", "r.md", map[string]string{}, nil)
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
	got := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil, nil, []string{"--open"})
	want := []string{
		"watch", "--root", "/docs", "--input", "mdfile=r.md",
		"/docs/.r.mdtypst.typ", "/docs/r.pdf", "--open",
	}
	if !slices.Equal(got, want) {
		t.Errorf("WatchArgs = %v\nwant %v", got, want)
	}
}

// The font path reaches every typst invocation that has to agree about fonts.
//
// It must sit before the driver path, because typst takes the driver
// positionally and a flag after it is a different argument list. And it must be
// the SAME flag on all three, because `Fonts()` is what the role preflight and
// the --strict-fonts floor read: a compile that can see a bundled family while
// `typst fonts` cannot makes the gate report a role missing from a document
// that rendered it correctly, and the reverse, which is worse.
func TestFontPathReachesEveryInvocation(t *testing.T) {
	fp := []string{"--font-path", "/data/mdtypst/fonts"}

	compile := CompileArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil, fp)
	watch := WatchArgs("/docs", "/docs/.r.mdtypst.typ", "/docs/r.pdf", "r.md", nil, fp, nil)
	preview := PreviewArgs("/docs", "/docs/.r.mdtypst.typ", "r.md", nil, fp, nil)

	for name, args := range map[string][]string{"compile": compile, "watch": watch, "preview": preview} {
		flag := slices.Index(args, "--font-path")
		if flag < 0 {
			t.Errorf("%s args carry no --font-path: the bundled fonts are invisible to it (%v)", name, args)
			continue
		}
		if args[flag+1] != "/data/mdtypst/fonts" {
			t.Errorf("%s: --font-path = %q, want the bundled font directory", name, args[flag+1])
		}
		driver := slices.Index(args, "/docs/.r.mdtypst.typ")
		if driver >= 0 && flag > driver {
			t.Errorf("%s: --font-path must precede the driver path, got %v", name, args)
		}
	}
}

// ...and nothing is emitted when there is no bundled directory to name, so a
// machine whose data directory could not be written gets exactly the argument
// list it got before the fonts were bundled.
func TestNoFontPathEmitsNoFlag(t *testing.T) {
	got := CompileArgs("/docs", "/d.typ", "", "r.md", nil, nil)
	if slices.Contains(got, "--font-path") {
		t.Errorf("an absent font path must emit no flag, got %v", got)
	}
}
