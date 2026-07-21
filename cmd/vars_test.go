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

// TestCompileErrorsOnMissingRequiredVar pins the non-interactive path
// end-to-end: a document declaring a required variable with no default,
// compiled with --no-input and no --var override, must fail with a clear
// error naming the variable — and, since collectVars errors out before
// typstcli.Compile is ever invoked, no PDF is written.
func TestCompileErrorsOnMissingRequiredVar(t *testing.T) {
	dir := t.TempDir()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: attorney\n    prompt: \"Retaining attorney\"\n    required: true\n---\n\nRe: {{attorney}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out := dir + "/out.pdf"
	c := NewRoot()
	c.SetArgs([]string{"compile", md, out, "--no-input"})
	err := c.Execute()
	if err == nil || !strings.Contains(err.Error(), "attorney") {
		t.Fatalf("err = %v, want a missing-required-variable error naming 'attorney'", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Error("a PDF was written despite the missing required variable")
	}
}

// TestCompileRequiredVarSatisfiedByFlagProceeds ensures the required check
// does not block a document once the variable is supplied via --var —
// proceeding past collectVars into typst itself is exercised elsewhere, so
// this only needs to confirm collectVars stops erroring, not that typst
// succeeds (which requires typst installed).
func TestCompileRequiredVarSatisfiedByFlagProceeds(t *testing.T) {
	dir := t.TempDir()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: attorney\n    required: true\n---\n\nRe: {{attorney}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := collectVars(NewRoot(), md, []string{"attorney=Jane Doe"}, true)
	if err != nil {
		t.Fatalf("collectVars errored despite the required variable being supplied via --var: %v", err)
	}
	if got["attorney"] != "Jane Doe" {
		t.Errorf("attorney = %q, want %q", got["attorney"], "Jane Doe")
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
