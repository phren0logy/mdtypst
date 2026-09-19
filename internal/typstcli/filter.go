package typstcli

import (
	"bytes"
	"io"
	"regexp"
	"strings"
)

// fontWarningPrefix is the fixed part of typst's per-family fallback warning.
//
// MEASURED (typst 0.15.1 9dfd3a08, `typst compile --diagnostic-format short`):
// typst emits one line per font family it could not resolve, for every entry of
// a `font:` list, whether or not a later entry in the same list matched:
//
//	t.typ:1:16: warning: unknown font family: georgia
//	t.typ:1:16: warning: unknown font family: times new roman
//
// It also repeats the whole set for every distinct `font:` span in the
// document, so a template that sets a chain in several places emits the same
// family name several times. There is no separate "substituted X for Y"
// diagnostic and the exit status stays 0, so these lines are the ONLY signal
// that the PDF is not in the typeface the template asked for.
//
// MEASURED, and load-bearing for everything built on top: a chain where NOTHING
// resolves produces stderr that is byte-identical IN SHAPE to a chain where a
// later entry matched — one line per unresolved entry, exit 0, and no line
// naming the face that was actually used. The family list therefore cannot
// distinguish "fell through to nothing" from "the fallback worked", and no gate
// may be built on the bare presence of these lines. See
// fonts.Missing/RequireUnresolved for the two questions that CAN be answered.
const fontWarningPrefix = "warning: unknown font family: "

// fontWarningRe extracts the family name from a short-format warning line.
// The line is `<file>:<line>:<col>: warning: unknown font family: <family>`;
// typst lowercases the family name it echoes back.
var fontWarningRe = regexp.MustCompile(`warning: unknown font family:\s*(\S.*?)\s*$`)

// looksFontRelated reports whether a line that fontWarningRe could not parse is
// nonetheless typst talking about fonts.
//
// It exists so the recogniser cannot fail open. fontWarningRe is a positive
// string match on wording typst is free to change in any release; if it does,
// the family list comes back empty and a caller asking "was any font missing?"
// is told no. That is the exact failure this package was written to close,
// reintroduced by a rewording upstream. So a line that looks font-related and
// did not parse is captured separately and treated as an unanswerable question
// rather than as an answer of "nothing wrong".
//
// The test is a font word plus EITHER a `file:line:col:` prefix — the shape of
// every diagnostic under --diagnostic-format short, which is what Compile
// requests — OR an English severity keyword, for the human format. Keying on
// shape rather than on severity alone is what makes it survive `warn:`,
// `hint:` (typst already uses hint in the human format), `note:`, and a
// localised severity word; ANSI colouring is stripped first so a coloured
// `warning` cannot slip past either. It is not a proof of coverage — nothing
// short of a wording contract from typst would be — but the gate it feeds
// refuses on a false positive and only ever passes on a false negative, so
// breadth here is the cheap direction.
var (
	ansiRe         = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
	fontWordRe     = regexp.MustCompile(`(?i)\b(?:font|fonts|typeface|typefaces|family|families)\b`)
	diagLocationRe = regexp.MustCompile(`^\S+:\d+:\d+:`)
	severityWordRe = regexp.MustCompile(`(?i)^(?:warn|warning|error|err|hint|note|info)\b`)
)

func looksFontRelated(line string) bool {
	s := strings.TrimSpace(ansiRe.ReplaceAllString(line, ""))
	if s == "" || !fontWordRe.MatchString(s) {
		return false
	}
	return diagLocationRe.MatchString(s) || severityWordRe.MatchString(s)
}

// fontDiagnostics collects what typst said about fonts on stderr.
//
// The lines it captures used to be dropped on the floor. The stated reason was
// noise — and the noise is real: on a machine that HAS the primary MBType faces
// installed, the template's Windows/macOS fallback entries (Georgia, Arial,
// Times New Roman, Courier New) are still unresolvable, so a perfectly good
// compile printed four warnings every time. But dropping them also hid the case
// that matters: when NO entry in a chain resolves, the document silently
// renders in one of typst's embedded faces, with exit 0 and nothing on stderr.
//
// The filter is therefore narrowed rather than removed: it still keeps the
// per-entry lines off stderr, but only because it has captured every family
// name first and the caller re-emits them as one summary. Nothing is discarded
// that is not preserved somewhere else.
type fontDiagnostics struct {
	seen     map[string]bool
	families []string
	unparsed []string
}

func newFontDiagnostics() *fontDiagnostics {
	return &fontDiagnostics{seen: map[string]bool{}}
}

// consume reports whether line has been captured in full and may therefore be
// kept off stderr. A font-related line that could not be parsed is recorded as
// unparsed AND returns false, so it still reaches the user verbatim.
func (c *fontDiagnostics) consume(line string) bool {
	trimmed := strings.TrimRight(line, "\r\n")
	if m := fontWarningRe.FindStringSubmatch(trimmed); m != nil {
		family := m[1] // non-empty: the pattern requires a leading \S
		if !c.seen[family] {
			c.seen[family] = true
			c.families = append(c.families, family)
		}
		return true
	}
	if looksFontRelated(trimmed) {
		c.unparsed = append(c.unparsed, strings.TrimSpace(trimmed))
	}
	return false
}

// Families returns the unresolvable font families in first-seen order.
func (c *fontDiagnostics) Families() []string { return c.families }

// Unparsed returns the font-related diagnostics this package could not read.
func (c *fontDiagnostics) Unparsed() []string { return c.unparsed }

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
