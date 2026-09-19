package typstcli

import (
	"bytes"
	"io"
	"regexp"
	"strings"
)

// fontWarningPrefix is the fixed part of typst's per-family fallback warning.
//
// MEASURED (typst 0.15.1, `typst compile --diagnostic-format short`): typst
// emits one line per font family it could not resolve, for every entry of a
// `font:` list, whether or not a later entry in the same list matched:
//
//	t.typ:1:16: warning: unknown font family: georgia
//	t.typ:1:16: warning: unknown font family: times new roman
//
// It also repeats the whole set for every distinct `font:` span in the
// document, so a template that sets a chain in several places emits the same
// family name several times. There is no separate "substituted X for Y"
// diagnostic and the exit status stays 0, so these lines are the ONLY signal
// that the PDF is not in the typeface the template asked for.
const fontWarningPrefix = "warning: unknown font family: "

// fontWarningRe extracts the family name from a short-format warning line.
// The line is `<file>:<line>:<col>: warning: unknown font family: <family>`;
// typst lowercases the family name it echoes back.
var fontWarningRe = regexp.MustCompile(`warning: unknown font family:\s*(\S.*?)\s*$`)

// fontWarnings collects the font families typst reported as unresolvable.
//
// It exists because those lines used to be dropped on the floor. The stated
// reason was noise — and the noise is real: on a machine that HAS the primary
// MBType faces installed, the template's Windows/macOS fallback entries
// (Georgia, Arial, Times New Roman, Courier New) are still unresolvable, so a
// perfectly good compile printed four warnings every time. But dropping them
// also hid the case that matters: when NO entry in a chain resolves, the
// document silently renders in one of typst's embedded faces, with exit 0 and
// nothing on stderr. A signed report in the wrong typeface is not noise.
//
// The filter is therefore narrowed rather than removed: it still keeps the
// per-entry lines off stderr, but only because it has captured every family
// name first and the caller re-emits them as one deduplicated summary. Nothing
// is discarded that is not preserved somewhere else.
type fontWarnings struct {
	seen     map[string]bool
	families []string
}

func newFontWarnings() *fontWarnings {
	return &fontWarnings{seen: map[string]bool{}}
}

// consume reports whether line is an "unknown font family" warning, recording
// the family name (first-seen order, deduplicated) when it is. A true return
// means the line has been captured and the caller may keep it off stderr.
func (c *fontWarnings) consume(line string) bool {
	if !strings.Contains(line, fontWarningPrefix) {
		return false
	}
	m := fontWarningRe.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
	if m == nil {
		// The phrase is present but the line does not have the shape we know
		// how to summarize (a long-format diagnostic, say). Let it through
		// verbatim rather than swallow a warning we cannot re-emit.
		return false
	}
	family := m[1]
	if family == "" {
		return false
	}
	if !c.seen[family] {
		c.seen[family] = true
		c.families = append(c.families, family)
	}
	return true
}

// Families returns the unresolvable font families in first-seen order.
func (c *fontWarnings) Families() []string { return c.families }

// filterWriter writes to w, dropping whole lines for which drop returns true.
// It buffers partial lines across Writes so it works with streamed output.
type filterWriter struct {
	w    io.Writer
	drop func(string) bool
	buf  []byte
}

func newFilterWriter(w io.Writer, drop func(string) bool) *filterWriter {
	return &filterWriter{w: w, drop: drop}
}

func (f *filterWriter) Write(p []byte) (int, error) {
	f.buf = append(f.buf, p...)
	for {
		i := bytes.IndexByte(f.buf, '\n')
		if i < 0 {
			break
		}
		line := f.buf[:i+1]
		f.buf = f.buf[i+1:]
		if !f.drop(string(line)) {
			if _, err := f.w.Write(line); err != nil {
				return len(p), err
			}
		}
	}
	return len(p), nil
}

// flush emits any buffered final line that had no trailing newline.
func (f *filterWriter) flush() {
	if len(f.buf) > 0 {
		if !f.drop(string(f.buf)) {
			_, _ = f.w.Write(f.buf)
		}
		f.buf = nil
	}
}
