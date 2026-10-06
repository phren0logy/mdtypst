// Package previewbody keeps the body file of `mdtypst preview --body-file`
// current: cmarker's generated Typst for the markdown, written to a file the
// driver imports, so a click in tinymist's preview resolves to a line of that
// file rather than to cmarker's own lib.typ.
//
// Why a file at all: the default driver hands the markdown to cmarker, which
// evaluates its generated Typst with eval, and eval gives every element it
// creates one span (SOURCE: typst v0.15.1, crates/typst-library/src/foundations/mod.rs,
// `eval` with SpanMode::Uniform). Markup read from a file keeps per-element spans.
package previewbody

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

// Body describes one preview's body file.
type Body struct {
	Root     string            // typst --root (absolute)
	MdPath   string            // the markdown (absolute)
	BodyPath string            // the body file to write (absolute)
	Values   map[string]string // template variables, as passed to the driver
}

// ImportPath is the body file's path as the driver imports it: relative to the
// driver, which always sits beside the markdown.
func (b Body) ImportPath() (string, error) {
	rel, err := filepath.Rel(filepath.Dir(b.MdPath), b.BodyPath)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

// Validate refuses a body path typst could not import, or one that would
// overwrite the markdown or its driver.
func (b Body) Validate() error {
	if filepath.Ext(b.BodyPath) != ".typ" {
		return fmt.Errorf("--body-file must end in .typ: %s", b.BodyPath)
	}
	rel, err := filepath.Rel(b.Root, b.BodyPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("--body-file must be inside the typst root %s (typst cannot read above it): %s", b.Root, b.BodyPath)
	}
	if b.BodyPath == b.MdPath || b.BodyPath == driver.Path(b.MdPath) {
		return fmt.Errorf("--body-file must not be the markdown or its driver: %s", b.BodyPath)
	}
	if st, err := os.Stat(filepath.Dir(b.BodyPath)); err != nil || !st.IsDir() {
		return fmt.Errorf("--body-file's directory does not exist: %s", filepath.Dir(b.BodyPath))
	}
	return nil
}

func (b Body) mdRootPath() (string, error) {
	rel, err := filepath.Rel(b.Root, b.MdPath)
	if err != nil {
		return "", err
	}
	return "/" + filepath.ToSlash(rel), nil
}

// Refresh regenerates the body file from the markdown as it is now and returns
// the markdown bytes it read, so a watcher can tell when they change again.
func (b Body) Refresh() ([]byte, error) {
	md, err := os.ReadFile(b.MdPath)
	if err != nil {
		return nil, err
	}
	p, err := b.mdRootPath()
	if err != nil {
		return md, err
	}
	src, err := typstcli.BodySource(driver.GeneratorSource(), b.Root, p, b.Values)
	if err != nil {
		return md, err
	}
	return md, driver.WriteBody(b.BodyPath, src)
}

// Watch polls the markdown every interval and refreshes the body file whenever
// its bytes differ from the last ones tried, until ctx is done. last is the
// markdown the current body file was made from. A failed refresh leaves the
// previous body file in place, says why on stderr, and is not retried until the
// markdown changes again.
//
// Polling, not a file-system watcher: mdtypst carries no notify dependency, a
// report is small, and an editor that saves by rename (a new inode) is seen
// the same way as one that writes in place.
func Watch(ctx context.Context, b Body, last []byte, interval time.Duration, stderr io.Writer) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		cur, err := os.ReadFile(b.MdPath)
		if err != nil || bytes.Equal(cur, last) {
			continue
		}
		tried, err := b.Refresh()
		if tried != nil {
			last = tried
		} else {
			last = cur
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mdtypst: preview body file not refreshed, still showing the previous version: %v\n", err)
		}
	}
}
