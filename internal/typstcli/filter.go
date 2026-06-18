package typstcli

import (
	"bytes"
	"io"
	"strings"
)

// dropFontWarning reports whether a typst stderr line is a noisy
// "unknown font family" warning. The font preflight (`mdtypst check` and the
// non-fatal warning before compile) already surfaces missing primary fonts, so
// these per-fallback-entry lines are just noise on every compile.
func dropFontWarning(line string) bool {
	return strings.Contains(line, "warning: unknown font family")
}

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
