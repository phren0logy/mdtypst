package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownHasFrontmatter(t *testing.T) {
	md := Markdown(Data{Title: "T", Author: "A", Date: "2026-01-01", ShowCover: true, ShowTOC: true, TOCDepth: 2})
	for _, want := range []string{"---", "title: \"T\"", "author: \"A\"", "show-cover: true", "toc-depth: 2", "# "} {
		if !strings.Contains(md, want) {
			t.Errorf("scaffold missing %q\n%s", want, md)
		}
	}
}

func TestWriteRefusesOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "doc.md")
	if err := Write(p, Default()); err != nil { t.Fatal(err) }
	if err := Write(p, Default()); err == nil {
		t.Fatal("Write should refuse to overwrite an existing file")
	}
	b, _ := os.ReadFile(p)
	if len(b) == 0 { t.Fatal("scaffold file empty") }
}
