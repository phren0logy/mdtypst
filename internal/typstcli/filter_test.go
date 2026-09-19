package typstcli

import (
	"bytes"
	"strings"
	"testing"
)

func TestFontWarningsConsumeRecognizesAndExtracts(t *testing.T) {
	c := newFontWarnings()
	if !c.consume("x.typ:1:1: warning: unknown font family: arial\n") {
		t.Error("should consume a font-family warning line")
	}
	if c.consume("x.typ:2:3: error: something real\n") {
		t.Error("must not consume a real diagnostic line")
	}
	if got, want := strings.Join(c.Families(), ","), "arial"; got != want {
		t.Errorf("families = %q, want %q", got, want)
	}
}

// The families are the payload of this whole mechanism: they are what the
// caller prints instead of the raw lines, so losing one here is the same
// silent failure the filter used to cause on its own.
func TestFontWarningsDedupAndPreserveOrder(t *testing.T) {
	c := newFontWarnings()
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

// A warning whose shape we cannot summarize must reach stderr verbatim rather
// than vanish. typst's long diagnostic format puts the family on its own line
// with no file:line prefix; the regex still matches that, but a line carrying
// the phrase with no family after it must not be swallowed.
func TestFontWarningsDoNotSwallowUnparseableLines(t *testing.T) {
	c := newFontWarnings()
	if c.consume("warning: unknown font family: \n") {
		t.Error("a warning with no family name must pass through, not be consumed")
	}
	if len(c.Families()) != 0 {
		t.Errorf("recorded %v, want nothing", c.Families())
	}
	if !c.consume("warning: unknown font family: concourse ot 3\n") {
		t.Error("long-format family line should still be recognized")
	}
}

func TestFilterWriterStreamingDropsAndKeeps(t *testing.T) {
	var out bytes.Buffer
	c := newFontWarnings()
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
	c := newFontWarnings()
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
