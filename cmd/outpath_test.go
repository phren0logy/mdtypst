package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phren0logy/mdtypst/internal/pkgcache"
	"github.com/phren0logy/mdtypst/internal/typstcli"
)

func TestBuildOutputPathNoPlaceholdersUnchanged(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	got, err := buildOutputPath(md, filepath.Join(dir, "out.pdf"), map[string]string{"case": "Smith"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "out.pdf")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBuildOutputPathSubstitutesAndSlugsFromCollectedValues(t *testing.T) {
	dir := t.TempDir()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: case\n---\n\nRe: {{case}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	values := map[string]string{"case": "In re: Estate of O'Brien, No. 24CV-1138"}
	got, err := buildOutputPath(md, filepath.Join(dir, "{{case}}.pdf"), values)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "In-re-Estate-of-OBrien-No-24CV-1138.pdf")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBuildOutputPathExpandsLeadingTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	got, err := buildOutputPath(md, "~/Desktop/{{case}}.pdf", map[string]string{"case": "Smith"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, "Desktop", "Smith.pdf")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBuildOutputPathUndeclaredPlaceholderErrors(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	_, err := buildOutputPath(md, filepath.Join(dir, "{{nope}}.pdf"), map[string]string{"case": "Smith"})
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v, want an error naming the undeclared placeholder", err)
	}
}

func TestBuildOutputPathEmptyValueErrors(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	_, err := buildOutputPath(md, filepath.Join(dir, "{{case}}.pdf"), map[string]string{"case": ""})
	if err == nil || !strings.Contains(err.Error(), "case") || !strings.Contains(err.Error(), "empty") {
		t.Errorf("err = %v, want an error naming 'case' as empty", err)
	}
}

func TestBuildOutputPathTraversalCannotEscapeDirectory(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	got, err := buildOutputPath(md, filepath.Join(dir, "{{case}}.pdf"), map[string]string{"case": "../../../../etc/passwd"})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "etcpasswd.pdf")
	if got != want {
		t.Errorf("got %q, want %q (traversal segments must be stripped, not honored)", got, want)
	}
	if strings.Contains(got, "..") {
		t.Errorf("got %q, contains a traversal segment", got)
	}
}

// TestCompileRejectsNonPDFAfterSubstitution proves the .pdf extension check
// runs against the FINAL (substituted) path: a template like out/{{case}}.pdf
// must still be accepted (it ends in .pdf even though the raw argument
// contains "{{" and "}}"), while a bad final extension is still rejected.
func TestCompileRejectsBadExtensionInTemplatedPath(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	c.SetArgs([]string{"compile", md, filepath.Join(dir, "{{case}}.html"), "--no-input", "--var", "case=Smith"})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected an error rejecting a non-.pdf final extension")
	}
	if !strings.Contains(err.Error(), ".html") {
		t.Errorf("err = %v, want it to mention the bad extension", err)
	}
}

// TestWatchRejectsBadExtensionInTemplatedPath mirrors
// TestCompileRejectsBadExtensionInTemplatedPath for the watch subcommand.
// watch's RunE must return this error (built from the substituted path)
// before ever invoking "typst watch" — which blocks waiting for file
// changes — so this test terminates instead of hanging.
func TestWatchRejectsBadExtensionInTemplatedPath(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	c.SetArgs([]string{"watch", md, filepath.Join(dir, "{{case}}.html"), "--no-input", "--var", "case=Smith"})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected an error rejecting a non-.pdf final extension")
	}
	if !strings.Contains(err.Error(), ".html") {
		t.Errorf("err = %v, want it to mention the bad extension", err)
	}
}

// TestWatchBuildsOutputPathFromPlaceholder proves watch's own RunE wiring —
// not just buildOutputPath in isolation — substitutes placeholders in the
// output path before validating its extension. An undeclared placeholder is
// the simplest way to observe this without invoking the blocking "typst
// watch" itself: the error must name it, which only happens if watch calls
// buildOutputPath at all.
func TestWatchBuildsOutputPathFromPlaceholder(t *testing.T) {
	dir := t.TempDir()
	md := writeVarsDoc(t, dir)
	c := NewRoot()
	c.SetArgs([]string{"watch", md, filepath.Join(dir, "{{nope}}.pdf"), "--no-input", "--var", "case=Smith"})
	err := c.Execute()
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v, want an error naming the undeclared placeholder 'nope'", err)
	}
}

// TestCompileRejectsBadExtensionBeforeCollectingVars proves the .pdf
// extension check on the RAW output-path argument runs before variable
// collection (and before driver.Write), not just after substitution. The
// document declares a required variable with no default and no --var/
// --no-input is passed: if the extension check ran first, the error names
// the bad extension; if collectVars ran first (the pre-fix ordering), the
// error would instead be "missing required variable(s)" — which also
// wrongly means the interactive form would have popped up first on a TTY.
func TestCompileRejectsBadExtensionBeforeCollectingVars(t *testing.T) {
	dir := t.TempDir()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: attorney\n    required: true\n---\n\nRe: {{attorney}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{"compile", md, filepath.Join(dir, "out.txt")})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected an error rejecting the bad extension")
	}
	if !strings.Contains(err.Error(), ".txt") {
		t.Errorf("err = %v, want the extension error", err)
	}
	if strings.Contains(err.Error(), "required") {
		t.Errorf("err = %v, want the extension check to fail BEFORE variable collection (got the missing-required-variable error instead)", err)
	}
	// No driver file should have been written either — the extension check
	// runs before driver.Write.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".mdtypst.typ") {
			t.Errorf("driver file %s was written despite the bad extension failing first", e.Name())
		}
	}
}

// TestWatchRejectsBadExtensionBeforeCollectingVars mirrors
// TestCompileRejectsBadExtensionBeforeCollectingVars for the watch subcommand.
func TestWatchRejectsBadExtensionBeforeCollectingVars(t *testing.T) {
	dir := t.TempDir()
	md := dir + "/letter.md"
	body := "---\ntitle: \"L\"\nvars:\n  - name: attorney\n    required: true\n---\n\nRe: {{attorney}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{"watch", md, filepath.Join(dir, "out.txt")})
	err := c.Execute()
	if err == nil {
		t.Fatal("expected an error rejecting the bad extension")
	}
	if !strings.Contains(err.Error(), ".txt") {
		t.Errorf("err = %v, want the extension error", err)
	}
	if strings.Contains(err.Error(), "required") {
		t.Errorf("err = %v, want the extension check to fail BEFORE variable collection (got the missing-required-variable error instead)", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".mdtypst.typ") {
			t.Errorf("driver file %s was written despite the bad extension failing first", e.Name())
		}
	}
}

// TestCompileOutputPathPlaceholdersEndToEnd exercises the whole path through
// a real typst compile: --var supplies "case" non-interactively (standing in
// for a typed form answer), and the produced PDF must land at the slugified
// path, never at the literal "{{case}}.pdf".
func TestCompileOutputPathPlaceholdersEndToEnd(t *testing.T) {
	if !typstcli.Available() {
		t.Skip("typst not installed")
	}
	t.Setenv("TYPST_PACKAGE_PATH", t.TempDir())
	if _, err := pkgcache.Ensure(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	tpl := filepath.Join(dir, "assert.typ")
	if err := os.WriteFile(tpl, []byte("#let template(..rest, body) = body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	md := filepath.Join(dir, "letter.md")
	body := "---\ntitle: \"Letter\"\nvars:\n  - name: case\n---\n\nRe: {{case}}\n"
	if err := os.WriteFile(md, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	c := NewRoot()
	c.SetArgs([]string{
		"compile", md, filepath.Join(dir, "{{case}}.pdf"), "-t", tpl, "--no-input",
		"--var", "case=In re: Estate of O'Brien, No. 24CV-1138",
	})
	if err := c.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	wantPath := filepath.Join(dir, "In-re-Estate-of-OBrien-No-24CV-1138.pdf")
	if fi, err := os.Stat(wantPath); err != nil || fi.Size() == 0 {
		t.Fatalf("expected PDF at slugified path %s, stat err: %v", wantPath, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "{{case}}.pdf")); err == nil {
		t.Fatalf("a PDF was written at the literal, unsubstituted path")
	}
}
