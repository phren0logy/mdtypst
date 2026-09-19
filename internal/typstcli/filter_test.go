package typstcli

import (
	"bytes"
	"strings"
	"testing"
)

func TestFontDiagnosticsRecognizesAndExtracts(t *testing.T) {
	c := newFontDiagnostics()
	if !c.consume("x.typ:1:1: warning: unknown font family: arial\n") {
		t.Error("should consume a font-family warning line")
	}
	if c.consume("x.typ:2:3: error: something real\n") {
		t.Error("must not consume a real diagnostic line")
	}
	if got, want := strings.Join(c.Families(), ","), "arial"; got != want {
		t.Errorf("families = %q, want %q", got, want)
	}
	if len(c.Unparsed()) != 0 {
		t.Errorf("unparsed = %v, want none", c.Unparsed())
	}
}

// The families are the payload of this whole mechanism: they are what the
// caller prints instead of the raw lines, so losing one here is the same
// silent failure the filter used to cause on its own.
func TestFontDiagnosticsDedupAndPreserveOrder(t *testing.T) {
	c := newFontDiagnostics()
	// MEASURED (typst 0.15.1): the same family repeats once per `font:` span,
	// so a template that sets a chain in several places emits duplicates.
	for _, l := range []string{
		"lib.typ:17:16: warning: unknown font family: georgia\n",
		"lib.typ:17:16: warning: unknown font family: times new roman\n",
		"lib.typ:22:12: warning: unknown font family: arial\n",
		"lib.typ:31:12: warning: unknown font family: georgia\n",
	} {
		if !c.consume(l) {
			t.Fatalf("did not consume %q", l)
		}
	}
	if got, want := strings.Join(c.Families(), "|"), "georgia|times new roman|arial"; got != want {
		t.Errorf("families = %q, want %q", got, want)
	}
}

// The recogniser is a positive string match on wording typst may change. If it
// ever stops matching, the family list empties and a gate reading that list is
// told "nothing wrong" — the exact silent failure this package exists to stop.
// A font-related line that did not parse must therefore be recorded AND passed
// through, so the gate can refuse instead of passing.
func TestFontDiagnosticsCaptureRewordedWarningsAsUnparsed(t *testing.T) {
	reworded := []string{
		// Same severity, different phrasing.
		"x.typ:1:1: warning: unknown font family `georgia`",
		"x.typ:1:1: warning: could not find font family: georgia",
		"x.typ:1:1: warning: no such typeface: georgia",
		"x.typ:1:1: error: font loading failed",
		// Severity keywords the earlier pattern did not list. These are the
		// ones that used to pass straight through, taking --strict-fonts's
		// only backstop with them.
		"x.typ:1:1: warn: unknown font family: georgia",
		"x.typ:1:1: hint: try installing the font family georgia",
		"x.typ:1:1: note: font family georgia is unavailable",
		"x.typ:1:1: warning: no match for family georgia",
		// A localised severity word: the file:line:col shape still carries it.
		"x.typ:1:1: avertissement: famille de fonts inconnue: georgia",
		// ANSI-coloured severity, which is what a TTY-attached typst emits.
		"x.typ:1:1: \x1b[33mwarning\x1b[0m: unknown font family `georgia`",
		// Human format, no location prefix.
		"hint: the font family georgia was not found",
	}
	for _, line := range reworded {
		c := newFontDiagnostics()
		if c.consume(line + "\n") {
			t.Errorf("%q was consumed; an unparseable font line must still reach stderr", line)
		}
		if len(c.Families()) != 0 {
			t.Errorf("%q produced families %v, want none", line, c.Families())
		}
		if len(c.Unparsed()) != 1 {
			t.Errorf("%q recorded unparsed %v, want exactly one entry", line, c.Unparsed())
		}
	}
}

// Breadth in the other direction: a diagnostic with nothing to do with fonts
// must not be recorded, or --strict-fonts refuses every compile that emits any
// warning at all.
func TestFontDiagnosticsIgnoreUnrelatedLines(t *testing.T) {
	c := newFontDiagnostics()
	for _, line := range []string{
		"x.typ:2:3: error: unexpected argument: title\n",
		"x.typ:4:1: warning: layout did not converge within 5 attempts\n",
		"downloading @preview/cmarker:0.1.8\n",
		"\n",
	} {
		if c.consume(line) {
			t.Errorf("consumed unrelated line %q", line)
		}
	}
	if len(c.Unparsed()) != 0 {
		t.Errorf("unparsed = %v, want none", c.Unparsed())
	}
}

func TestFilterWriterStreamingDropsAndKeeps(t *testing.T) {
	var out bytes.Buffer
	c := newFontDiagnostics()
	fw := newFilterWriter(&out, c.consume)
	// Awkward chunk boundaries that split a captured line across two writes.
	fw.Write([]byte("keep one\nx: warning: unknown font fam"))
	fw.Write([]byte("ily: arial\nkeep two\n"))
	fw.Write([]byte("partial no newline"))
	fw.flush()
	if got, want := out.String(), "keep one\nkeep two\npartial no newline"; got != want {
		t.Errorf("filtered = %q, want %q", got, want)
	}
	if got, want := strings.Join(c.Families(), ","), "arial"; got != want {
		t.Errorf("families = %q, want %q — the dropped line must survive as data", got, want)
	}
}

// The final buffered line has no trailing newline, which is exactly where a
// last warning could be lost.
func TestFilterWriterFlushRecordsTrailingWarning(t *testing.T) {
	var out bytes.Buffer
	c := newFontDiagnostics()
	fw := newFilterWriter(&out, c.consume)
	fw.Write([]byte("x.typ:1:1: warning: unknown font family: equity ot a"))
	fw.flush()
	if out.Len() != 0 {
		t.Errorf("stderr = %q, want empty", out.String())
	}
	if got, want := strings.Join(c.Families(), ","), "equity ot a"; got != want {
		t.Errorf("families = %q, want %q", got, want)
	}
}

func TestDiagnosticsMeasuredFor(t *testing.T) {
	for _, v := range []string{"0.15.0", "0.15.1", "0.15.12"} {
		if !DiagnosticsMeasuredFor(v) {
			t.Errorf("DiagnosticsMeasuredFor(%q) = false, want true", v)
		}
	}
	for _, v := range []string{"0.16.0", "1.0.0", "0.14.9", ""} {
		if DiagnosticsMeasuredFor(v) {
			t.Errorf("DiagnosticsMeasuredFor(%q) = true, want false", v)
		}
	}
}

func TestVersionReportsInstalledTypst(t *testing.T) {
	if !Available() {
		t.Skip("typst not installed")
	}
	v, err := Version()
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if !versionRe.MatchString(v) {
		t.Fatalf("Version = %q, want a semver-shaped string", v)
	}
	// The MEASURED claims in this package are taken from this series; a bump
	// means they need re-measuring, which is what this assertion is for.
	if !DiagnosticsMeasuredFor(v) {
		t.Fatalf("typst %s is outside the measured series %s: re-measure the diagnostic wording in filter.go and update diagnosticsMeasuredPrefix", v, MeasuredVersionSeries)
	}
}
