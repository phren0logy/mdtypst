package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestParseVarFlags(t *testing.T) {
	got, err := parseVarFlags([]string{"case=Smith v. Jones", "rate=750"})
	if err != nil {
		t.Fatal(err)
	}
	if got["case"] != "Smith v. Jones" || got["rate"] != "750" {
		t.Errorf("got %v", got)
	}
}

func TestParseVarFlagsSplitsOnFirstEquals(t *testing.T) {
	got, err := parseVarFlags([]string{"eq=a=b"})
	if err != nil {
		t.Fatal(err)
	}
	if got["eq"] != "a=b" {
		t.Errorf("eq = %q, want \"a=b\"", got["eq"])
	}
}

func TestParseVarFlagsEmptyValueAllowed(t *testing.T) {
	got, err := parseVarFlags([]string{"case="})
	if err != nil {
		t.Fatal(err)
	}
	v, ok := got["case"]
	if !ok || v != "" {
		t.Errorf("case = %q (present=%v), want an explicit empty value", v, ok)
	}
}

func TestParseVarFlagsRejectsMissingEquals(t *testing.T) {
	if _, err := parseVarFlags([]string{"case"}); err == nil {
		t.Error("want an error for a flag with no '=', got nil")
	}
}

func TestCompileRejectsUnknownVar(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	var errBuf bytes.Buffer
	c.SetErr(&errBuf)
	c.SetArgs([]string{"compile", md, dir + "/out.pdf", "--var", "csae=X", "--no-input"})
	err := c.Execute()
	if err == nil || !strings.Contains(err.Error(), "csae") {
		t.Errorf("err = %v, want an unknown-variable error naming 'csae'", err)
	}
}

func TestCompileDriverOnlyDoesNotPrompt(t *testing.T) {
	// With no out.pdf, compile never invokes typst, so collecting values would
	// throw the answers away. It must not even validate --var.
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	// Pass an invalid --var to prove validation is skipped in driver-only mode.
	// The document declares only "case", not "csae"; validation would reject this.
	c.SetArgs([]string{"compile", md, "--var", "csae=X"})
	if err := c.Execute(); err != nil {
		t.Fatalf("driver-only compile must not validate --var; failed: %v", err)
	}
}

func TestCompileWarnsOnUndeclaredPlaceholder(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	var errBuf bytes.Buffer
	c.SetErr(&errBuf)
	c.SetArgs([]string{"compile", md, dir + "/out.pdf", "--no-input"})
	_ = c.Execute() // typst may be absent; we only care about the warning
	if !strings.Contains(errBuf.String(), "typo") {
		t.Errorf("stderr = %q, want a warning naming the undeclared {{typo}}", errBuf.String())
	}
}

func writeVarsDoc(t *testing.T, dir string) string {
	t.Helper()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: case\n---\n\nRe: {{case}} and {{typo}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return md
}
