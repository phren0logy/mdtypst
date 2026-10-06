package cmd

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/phren0logy/mdtypst/internal/driver"
	"github.com/phren0logy/mdtypst/internal/fontcache"
	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/previewbody"
	"github.com/phren0logy/mdtypst/internal/templateref"
)

const parityBib = `@book{rec1,
  title = {Synthetic Record One},
  author = {Example, Author},
  year = {2001},
  publisher = {Nowhere Press}
}
`

const paritySVG = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20" fill="#336699"/></svg>
`

// parityFrontmatter declares a variable so every case also exercises {{var}}
// substitution, and a bibliography so a citation resolves.
const parityFrontmatter = `---
title: "Parity {{label}}"
bibliography: refs.bib
vars:
  - name: label
    default: "Alpha_*x*"
---

`

// parityConstructs is one synthetic markdown body per construct. Each must
// render identically through the eval driver and the --body-file driver.
var parityConstructs = map[string]string{
	"heading":   "# Alpha Heading\n\n## Second {{label}}\n",
	"paragraph": "Bravo \"quoted\" -- paragraph... with *emphasis*, **strong**, `code`, a [link](https://example.com) and {{label}} filled.\n\nA second paragraph.\n",
	"list":      "- Delta item\n- Echo item\n  - nested\n\n1. one\n2. two\n",
	"table":     "| Foxtrot | Golf |\n|:--------|-----:|\n| Hotel   | India |\n",
	"citation":  "A citation follows [@rec1].\n",
	"footnote":  "A footnote reference here.[^n1]\n\n[^n1]: Juliet footnote text.\n",
	"math":      "Inline math $x^2 + 1$ and display:\n\n$$\n\\int_0^1 f(x) dx\n$$\n",
	"image":     "![A dot](dot.svg)\n\nInline <img src=\"dot.svg\" alt=\"html dot\"> image.\n",
	"html":      "H<sub>2</sub>O and x<sup>2</sup>, <mark>marked</mark>, <em>em</em>, <strong>st</strong>, <s>gone</s>, a<br>break.\n\n<blockquote>quoted</blockquote>\n\n<ul><li>html item</li></ul>\n",
	"raw-typst": "<!--raw-typst #metadata(3)<mdline>-->Kilo marked paragraph.\n\n<!--raw-typst #text(fill: red)[raw red]-->\n",
	"rule":      "Above.\n\n---\n\nBelow.\n",
	"code":      "```python\nprint(\"x\")\n```\n",
	"quote":     "> Quoted line.\n",
}

// renderSVG compiles drv to one SVG per page and returns the pages in order.
func renderSVG(t *testing.T, dir, drv, label string) [][]byte {
	t.Helper()
	outDir := filepath.Join(dir, "out-"+label)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("typst", "compile", "--root", dir, "--input", "mdfile=doc.md",
		"--input", "var:label=Alpha_*x*", drv, filepath.Join(outDir, "p{0p}.svg"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s compile failed: %v\n%s\ndriver:\n%s", label, err, out, mustRead(t, drv))
	}
	names, _ := filepath.Glob(filepath.Join(outDir, "p*.svg"))
	sort.Strings(names)
	pages := make([][]byte, 0, len(names))
	for _, n := range names {
		pages = append(pages, []byte(mustRead(t, n)))
	}
	return pages
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestBodyFileRenderMatchesEval is the parity guarantee of --body-file: for
// each markdown construct, the body-file driver renders pages byte-identical
// to the default eval driver's. A difference here means the preview would show
// something the compiled PDF does not.
func TestBodyFileRenderMatchesEval(t *testing.T) {
	requireTypst(t)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	all := ""
	names := make([]string, 0, len(parityConstructs))
	for name := range parityConstructs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		all += parityConstructs[name] + "\n"
	}
	cases := map[string]string{"all-in-one": all}
	for _, name := range names {
		cases[name] = parityConstructs[name]
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for f, c := range map[string]string{"refs.bib": parityBib, "dot.svg": paritySVG, "doc.md": parityFrontmatter + body} {
				if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			md := filepath.Join(dir, "doc.md")
			ref := templateref.Ref{Import: "@local/mdtypst:" + templateref.Version, Root: dir}

			drv, err := driver.Write(md, ref.Import)
			if err != nil {
				t.Fatal(err)
			}
			want := renderSVG(t, dir, drv, "eval")

			// The body file lives in a subdirectory, as a caller's would, so the
			// image path resolution is exercised across directories.
			if err := os.Mkdir(filepath.Join(dir, "gen"), 0o755); err != nil {
				t.Fatal(err)
			}
			b := previewbody.Body{Root: dir, MdPath: md, BodyPath: filepath.Join(dir, "gen", "body.typ"),
				Values: map[string]string{"label": "Alpha_*x*"}}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			if _, err := b.Refresh(); err != nil {
				t.Fatal(err)
			}
			imp, err := b.ImportPath()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := driver.WriteWith(md, ref.Import, driver.Options{BodyImport: imp}); err != nil {
				t.Fatal(err)
			}
			got := renderSVG(t, dir, drv, "body")

			if len(got) != len(want) {
				t.Fatalf("page count: body-file %d, eval %d", len(got), len(want))
			}
			for i := range want {
				if !bytes.Equal(got[i], want[i]) {
					t.Errorf("page %d differs between body-file and eval renders (%d vs %d bytes)\nbody file:\n%s",
						i+1, len(got[i]), len(want[i]), mustRead(t, b.BodyPath))
				}
			}
		})
	}
}

// TestBodyFileKeepsMarkersAndFollowsEdits checks the two properties the
// click-to-source caller relies on: a raw-typst marker reaches the body file
// verbatim, and an edit to the markdown reaches it without a restart.
func TestBodyFileKeepsMarkersAndFollowsEdits(t *testing.T) {
	requireTypst(t)
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("<!--raw-typst #metadata(7)<mdline>-->First version.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := previewbody.Body{Root: dir, MdPath: md, BodyPath: filepath.Join(dir, "body.typ")}
	last, err := b.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRead(t, b.BodyPath); !strings.Contains(got, "#metadata(7)<mdline>") || !strings.Contains(got, "First version") {
		t.Fatalf("body file lost the marker or the text:\n%s", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr bytes.Buffer
	done := make(chan struct{})
	go func() { previewbody.Watch(ctx, b, last, 20*time.Millisecond, &stderr); close(done) }()
	if err := os.WriteFile(md, []byte("<!--raw-typst #metadata(9)<mdline>-->Second version.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(mustRead(t, b.BodyPath), "Second version") {
		if time.Now().After(deadline) {
			t.Fatalf("body file not refreshed after an edit; stderr: %s\nbody:\n%s", stderr.String(), mustRead(t, b.BodyPath))
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(mustRead(t, b.BodyPath), "#metadata(9)<mdline>") {
		t.Errorf("refreshed body file lost the new marker:\n%s", mustRead(t, b.BodyPath))
	}
	cancel()
	<-done
}

func TestBodyFileRefusesAPathOutsideTheRoot(t *testing.T) {
	root := t.TempDir()
	md := filepath.Join(root, "doc.md")
	for _, c := range []struct{ name, body string }{
		{"above root", filepath.Join(filepath.Dir(root), "body.typ")},
		{"not .typ", filepath.Join(root, "body.txt")},
		{"the driver", driver.Path(md)},
		{"missing dir", filepath.Join(root, "nope", "body.typ")},
	} {
		b := previewbody.Body{Root: root, MdPath: md, BodyPath: c.body}
		if err := b.Validate(); err == nil {
			t.Errorf("%s: Validate accepted %s", c.name, c.body)
		}
	}
}

// TestPreviewBodyFileWiresDriverAndTinymist runs the real command with a fake
// tinymist: the body file must exist before tinymist starts, and the driver
// tinymist is handed must import it rather than evaluate the body.
func TestPreviewBodyFileWiresDriverAndTinymist(t *testing.T) {
	requireTypst(t)
	typst, _ := exec.LookPath("typst")
	bin := t.TempDir()
	if err := os.Symlink(typst, filepath.Join(bin, "typst")); err != nil {
		t.Fatal(err)
	}
	argsFile := filepath.Join(bin, "args.txt")
	// The fake copies the body file as it was when tinymist started, using
	// only shell builtins: PATH holds nothing but this directory.
	script := "#!/bin/sh\necho \"$@\" > " + argsFile +
		"\nwhile IFS= read -r l; do printf '%s\\n' \"$l\"; done < \"$BODY\" > " + filepath.Join(bin, "body-at-start.typ") +
		"\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "tinymist"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	t.Setenv(fontcache.DirEnv, filepath.Join(t.TempDir(), "fonts"))

	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# x\n\nPara.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := filepath.Join(dir, "preview-body.typ")
	t.Setenv("BODY", body)
	c := NewRoot()
	c.SetArgs([]string{"preview", md, "--body-file", body, "--", "--open"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := mustRead(t, filepath.Join(bin, "body-at-start.typ")); !strings.Contains(got, "Para") {
		t.Errorf("body file was not generated before tinymist started:\n%s", got)
	}
	drv := mustRead(t, driver.Path(md))
	if !strings.Contains(drv, `#import "preview-body.typ": mdtypst-body`) || strings.Contains(drv, "\n#body\n") {
		t.Errorf("driver does not import the body file:\n%s", drv)
	}
	if args := mustRead(t, argsFile); !strings.HasPrefix(args, "preview --root "+dir) || !strings.Contains(args, driver.Path(md)) {
		t.Errorf("tinymist argv = %q", args)
	}
}
