package config

import "strings"
import "testing"

func TestTemplateFrom(t *testing.T) {
	cases := []struct{ in, want string }{
		{"# comment\ntemplate = \"~/x.typ\"\n", "~/x.typ"},
		{"template = '@local/mdtypst/0.1.0'\n", "@local/mdtypst/0.1.0"},
		{"other = 1\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, err := templateFrom(strings.NewReader(c.in))
		if err != nil {
			t.Fatalf("templateFrom(%q) err: %v", c.in, err)
		}
		// ~ expansion is applied by Template(), not templateFrom; compare the raw value.
		if got != c.want {
			t.Errorf("templateFrom(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
