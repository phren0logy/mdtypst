package vars

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMD(t *testing.T, body string) string {
	t.Helper()
	md := filepath.Join(t.TempDir(), "doc.md")
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md
}

func TestDeclaredParsesVars(t *testing.T) {
	md := writeMD(t, `---
title: "Letter"
vars:
  - name: case
    prompt: "Re: (case caption)"
  - name: rate
    default: "750"
---

Re: {{case}}
`)
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d vars, want 2: %+v", len(got), got)
	}
	if got[0].Name != "case" || got[0].Prompt != "Re: (case caption)" {
		t.Errorf("vars[0] = %+v", got[0])
	}
	// Prompt defaults to Name.
	if got[1].Name != "rate" || got[1].Prompt != "rate" || got[1].Default != "750" {
		t.Errorf("vars[1] = %+v", got[1])
	}
}

func TestDeclaredUnquotedNumericDefault(t *testing.T) {
	// YAML parses an unquoted 750 as an int; it must still land as a string.
	md := writeMD(t, "---\nvars:\n  - name: rate\n    default: 750\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Default != "750" {
		t.Errorf("got %+v, want Default \"750\"", got)
	}
}

func TestDeclaredNoBlock(t *testing.T) {
	md := writeMD(t, "# No frontmatter\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %+v, want nil", got)
	}
}

func TestDeclaredNoVarsKey(t *testing.T) {
	md := writeMD(t, "---\ntitle: \"Letter\"\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %+v, want nil", got)
	}
}

func TestDeclaredMissingName(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - prompt: \"No name\"\n---\n")
	_, err := Declared(md)
	if err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Errorf("err = %v, want a 'name is required' error", err)
	}
}

func TestDeclaredInvalidName(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: \"bad name!\"\n---\n")
	_, err := Declared(md)
	if err == nil || !strings.Contains(err.Error(), "invalid name") {
		t.Errorf("err = %v, want an 'invalid name' error", err)
	}
}

func TestDeclaredMalformedYAML(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: [unclosed\n---\n")
	if _, err := Declared(md); err == nil {
		t.Error("want an error for malformed YAML, got nil")
	}
}

func TestUnresolvedFindsBothDirections(t *testing.T) {
	md := writeMD(t, `---
vars:
  - name: case
  - name: neverused
---

Re: {{case}} on {{typo}} and {{typo}} again, plus {{today}}.
`)
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	// {{typo}} is used but not declared; de-duplicated despite two uses.
	// {{today}} is reserved and must never be reported.
	if len(undeclared) != 1 || undeclared[0] != "typo" {
		t.Errorf("undeclared = %v, want [typo]", undeclared)
	}
	if len(unused) != 1 || unused[0] != "neverused" {
		t.Errorf("unused = %v, want [neverused]", unused)
	}
}

func TestUnresolvedCleanDocument(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: case\n---\n\nRe: {{case}}\n")
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 || len(unused) != 0 {
		t.Errorf("undeclared = %v, unused = %v; want both empty", undeclared, unused)
	}
}
