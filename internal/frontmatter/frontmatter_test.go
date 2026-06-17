package frontmatter

import "strings"
import "testing"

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
