package frontmatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplateFrom(t *testing.T) {
	cases := []struct{ in, want string }{
		{"---\ntitle: X\ntemplate: ./a.typ\n---\n# Body\n", "./a.typ"},
		{"---\ntemplate: \"@preview/foo:1.0.0\"\n---\n", "@preview/foo:1.0.0"},
		{"---\ntitle: X\n---\ntemplate: not-in-fm\n", ""}, // outside the block
		{"# no frontmatter\ntemplate: nope\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, err := templateFrom(strings.NewReader(c.in))
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		if got != c.want {
			t.Errorf("templateFrom(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBlockExtractsYAML(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	body := "---\ntitle: \"Hi\"\nvars:\n  - name: case\n---\n\n# Heading\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	want := "title: \"Hi\"\nvars:\n  - name: case\n"
	if got != want {
		t.Errorf("Block() = %q\nwant %q", got, want)
	}
}

func TestBlockNoFrontmatter(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("# Just a heading\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Block() = %q, want \"\"", got)
	}
}

// TestBlockThematicBreakIsNotFrontmatter pins the bug this file exists to
// fix: a leading "---" followed by a blank line is a Markdown thematic
// break, not a frontmatter fence, and must match the driver's split-fill
// regex (which requires a non-blank line immediately after the opening
// fence). Before the fix, Block treated this as frontmatter and returned
// the intervening prose as "YAML", which vars.Declared then failed to
// unmarshal with a confusing error.
func TestBlockThematicBreakIsNotFrontmatter(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	body := "---\n\nPara one\n\n---\n\nPara two\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Block() = %q, want \"\" for a thematic break", got)
	}
}

func TestBlockUnterminatedFenceIsNotFrontmatter(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(md, []byte("---\ntitle: \"Hi\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Block() = %q, want \"\" for an unterminated fence", got)
	}
}

func TestBlockHandlesLongLine(t *testing.T) {
	// bufio.Scanner's default 64 KB token limit would silently fail here.
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	long := strings.Repeat("x", 100_000)
	if err := os.WriteFile(md, []byte("---\ntitle: \""+long+"\"\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Block(md)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, long) {
		t.Errorf("Block() truncated a %d-byte line", len(long))
	}
}

// TestBlockMatchesCmarkerFenceRules pins Block's fence acceptance to
// @preview/cmarker 0.1.8's, which was measured empirically with a probe that
// compiled each shape and reported repr(meta). cmarker is the authority: where
// Block and cmarker disagreed, Block was wrong, because vars.Declared would
// then prompt for variables the driver never substitutes (or vice versa).
//
// The rules cmarker enforces:
//   - the opening fence is "---" at byte 0 (no BOM, no leading whitespace),
//     followed by spaces/tabs only, then a newline;
//   - the line immediately after it must contain a non-whitespace character
//     (leading spaces/tabs are fine — an indented first key is accepted);
//   - the closing fence is "---" at the start of a line (no leading
//     whitespace), followed by spaces/tabs only, then a newline that must
//     actually be present — a closing fence at EOF does not close the block.
func TestBlockMatchesCmarkerFenceRules(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"baseline", "---\ntitle: x\n---\nBody\n", "title: x\n"},
		{"open fence trailing spaces", "---   \ntitle: x\n---\nBody\n", "title: x\n"},
		{"open fence trailing tab", "---\t\ntitle: x\n---\nBody\n", "title: x\n"},
		{"open fence leading spaces", "  ---\ntitle: x\n---\nBody\n", ""},
		{"open fence leading tab", "\t---\ntitle: x\n---\nBody\n", ""},
		{"blank line after fence", "---\n\ntitle: x\n---\nBody\n", ""},
		{"ws-only line after fence", "---\n\t\ntitle: x\n---\nBody\n", ""},
		{"indented first key", "---\n  title: x\n---\nBody\n", "  title: x\n"},
		{"close fence leading spaces", "---\ntitle: x\n   ---\nBody\n", ""},
		{"close fence at EOF, no newline", "---\ntitle: x\n---", ""},
		{"close fence trailing spaces", "---\ntitle: x\n---   \nBody\n", "title: x\n"},
		{"close fence trailing tab", "---\ntitle: x\n---\t\nBody\n", "title: x\n"},
		{"close fence trailing text", "---\ntitle: x\n--- foo\nBody\n", ""},
		{"open fence trailing text", "--- foo\ntitle: x\n---\nBody\n", ""},
		{"four-dash open fence", "----\ntitle: x\n---\nBody\n", ""},
		{"four-dash close fence", "---\ntitle: x\n----\nBody\n", ""},
		{"crlf", "---\r\ntitle: x\r\n---\r\nBody\r\n", "title: x\n"},
		{"bom", "\ufeff---\ntitle: x\n---\nBody\n", ""},
		{"thematic break", "---\n\nPara\n\n---\n\nMore\n", ""},
		{"empty frontmatter", "---\n---\nBody\n", ""},
		{"blank line inside frontmatter", "---\ntitle: x\n\nauthor: y\n---\nBody\n", "title: x\n\nauthor: y\n"},
		{"no trailing newline after body", "---\ntitle: x\n---\nBody", "title: x\n"},
		{"unterminated fence", "---\ntitle: x\nBody\n", ""},
		{"open fence only", "---\n", ""},
		{"empty file", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			md := filepath.Join(t.TempDir(), "doc.md")
			if err := os.WriteFile(md, []byte(c.in), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := Block(md)
			if err != nil {
				t.Fatalf("Block(%q) returned an error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("Block(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
