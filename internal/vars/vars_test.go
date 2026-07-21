package vars

import (
	"os"
	"path/filepath"
	"slices"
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

// TestDeclaredThematicBreakIsNotFrontmatter pins the user-visible symptom of
// the frontmatter/driver split-fill mismatch: a document that opens with a
// Markdown thematic break (a bare "---" followed by a blank line) rather
// than frontmatter must yield no vars and no error, matching how the
// generated driver's split-fill regex treats the same document (no
// frontmatter). Before the fix, Declared tried to YAML-parse the
// intervening prose and returned a confusing unmarshal error.
func TestDeclaredThematicBreakIsNotFrontmatter(t *testing.T) {
	md := writeMD(t, "---\n\nPara one\n\n---\n\nPara two\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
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

func TestDeclaredParsesRequiredTrue(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: attorney\n    required: true\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Required {
		t.Errorf("got %+v, want Required=true", got)
	}
}

func TestDeclaredParsesRequiredQuotedTrueString(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: attorney\n    required: \"true\"\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Required {
		t.Errorf("got %+v, want Required=true", got)
	}
}

func TestDeclaredParsesRequiredYes(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: attorney\n    required: yes\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Required {
		t.Errorf("got %+v, want Required=true", got)
	}
}

func TestDeclaredRequiredDefaultsFalseWhenAbsent(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: case\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Required {
		t.Errorf("got %+v, want Required=false", got)
	}
}

func TestDeclaredParsesRequiredFalse(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: case\n    required: false\n---\n")
	got, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Required {
		t.Errorf("got %+v, want Required=false", got)
	}
}

func TestDeclaredInvalidRequiredValue(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: attorney\n    required: maybe\n---\n")
	_, err := Declared(md)
	if err == nil || !strings.Contains(err.Error(), "attorney") {
		t.Errorf("err = %v, want an error naming the variable 'attorney'", err)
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

Re: {{case}} on {{typo}} and {{typo}} again, plus {{today}} and {{today-iso}}.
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
	// {{today}} and {{today-iso}} are reserved and must never be reported.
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

// TestUnresolvedSortsMultipleNames pins the "both lists are sorted"
// contract from Unresolved's doc comment. Every other case in this file
// yields single-element slices, where sort.Strings and a reverse sort are
// indistinguishable; this test uses two-or-more names introduced in
// non-alphabetical order in both directions so only a true ascending sort
// passes.
func TestUnresolvedSortsMultipleNames(t *testing.T) {
	md := writeMD(t, `---
vars:
  - name: zebra
  - name: apple
---

Uses {{zulu}} and {{beta}} but declares neither.
`)
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	wantUndeclared := []string{"beta", "zulu"}
	wantUnused := []string{"apple", "zebra"}
	if !slices.Equal(undeclared, wantUndeclared) {
		t.Errorf("undeclared = %v, want %v (sorted)", undeclared, wantUndeclared)
	}
	if !slices.Equal(unused, wantUnused) {
		t.Errorf("unused = %v, want %v (sorted)", unused, wantUnused)
	}
}

// TestUnresolvedScansFrontmatterUndeclared pins that Unresolved scans the
// whole raw file, including frontmatter scalar values, not just the body.
// This is intentional: placeholders inside frontmatter (e.g. a quoted
// title) are substituted too, so a placeholder used only there must still
// be reported as undeclared.
func TestUnresolvedScansFrontmatterUndeclared(t *testing.T) {
	md := writeMD(t, `---
title: "Letter — {{fmonly}}"
---

No placeholders in the body.
`)
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 1 || undeclared[0] != "fmonly" {
		t.Errorf("undeclared = %v, want [fmonly]", undeclared)
	}
	if len(unused) != 0 {
		t.Errorf("unused = %v, want empty", unused)
	}
}

// TestUnresolvedScansFrontmatterUsed is the mirror case: a declared name
// used only inside a frontmatter scalar (never in the body) must count as
// used, not unused.
func TestSingleQuotedFlagsSingleQuotedScalar(t *testing.T) {
	md := writeMD(t, `---
title: 'Letter — {{case}}'
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "case" {
		t.Errorf("got %v, want [case]", got)
	}
}

func TestSingleQuotedIgnoresDoubleQuotedScalar(t *testing.T) {
	md := writeMD(t, `---
title: "Letter — {{case}}"
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want none (double-quoted scalars are correctly escaped)", got)
	}
}

func TestSingleQuotedNoFrontmatter(t *testing.T) {
	md := writeMD(t, "# No frontmatter\n\n{{case}}\n")
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedFlagsListItem pins the first gap a reviewer found: a
// single-quoted scalar as a sequence entry has no colon on its line at all,
// so a scan that only looks at text after a line's first colon misses it
// entirely. This shape is not theoretical: the bundled template's own
// letterhead.services is exactly a list of single-quoted-friendly strings.
func TestSingleQuotedFlagsListItem(t *testing.T) {
	md := writeMD(t, `---
letterhead:
  services:
    - 'Forensic evaluation for {{case}}'
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "case" {
		t.Errorf("got %v, want [case]", got)
	}
}

// TestSingleQuotedFlagsFlowMapping pins the second gap: a single-quoted
// scalar nested inside a flow mapping on the same line as its outer key. The
// line's first colon separates "letterhead" from "{ name: '...' }", whose
// trimmed value starts with "{", not "'", so the old prefix check missed it.
func TestSingleQuotedFlagsFlowMapping(t *testing.T) {
	md := writeMD(t, `---
letterhead: { name: 'Law Offices of {{case}}' }
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "case" {
		t.Errorf("got %v, want [case]", got)
	}
}

// TestSingleQuotedNoPlaceholderNoWarning pins the false-positive boundary: a
// single-quoted value with no placeholder inside it must never be flagged,
// regardless of the shape it appears in.
func TestSingleQuotedNoPlaceholderNoWarning(t *testing.T) {
	md := writeMD(t, `---
title: 'Letter'
letterhead: { name: 'Law Offices' }
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedIgnoresApostropheInDoubleQuoted pins the boundary that
// motivates requiring a matching quote PAIR rather than just "a single quote
// character appears somewhere on the line": a double-quoted value containing
// an apostrophe has only one '\'' character on its line, so no pair — and
// hence no false warning — is found.
func TestSingleQuotedIgnoresApostropheInDoubleQuoted(t *testing.T) {
	md := writeMD(t, `---
title: "Smith's Estate {{case}}"
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedIgnoresPlaceholderInBodyOnly pins that the scan is scoped
// to the frontmatter block: the body's {{case}} must not be flagged merely
// because the frontmatter happens to use single quotes elsewhere (for a
// value containing no placeholder).
func TestSingleQuotedIgnoresPlaceholderInBodyOnly(t *testing.T) {
	md := writeMD(t, `---
letterhead: { name: 'Law Offices' }
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedIgnoresDoubleQuotedListItemAndFlowMapping pins that
// double-quoted scalars in the two newly-caught shapes (sequence entry, flow
// mapping) remain correctly un-flagged, matching the plain-scalar case in
// TestSingleQuotedIgnoresDoubleQuotedScalar.
func TestSingleQuotedIgnoresDoubleQuotedListItemAndFlowMapping(t *testing.T) {
	md := writeMD(t, `---
letterhead:
  name: 'placeholder-free anchor'
  services:
    - "Forensic evaluation for {{case}}"
  contact: { phone: "555-1234 for {{case}}" }
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedIgnoresDoubleQuotedApostrophes pins the false-positive fix:
// two apostrophes inside a double-quoted value (a legal case caption like
// "O'Brien ... D'Angelo") must not be mistaken for a single-quoted scalar
// pair, even though a placeholder sits between them.
func TestSingleQuotedIgnoresDoubleQuotedApostrophes(t *testing.T) {
	md := writeMD(t, `---
title: "O'Brien {{case}} and D'Angelo"
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

// TestSingleQuotedFlagsMixedLineWithApostrophes pins that stripping
// double-quoted spans does not blind the scan to a genuine single-quoted
// placeholder elsewhere on the same line, even when a double-quoted value
// containing apostrophes sits right next to it.
func TestSingleQuotedFlagsMixedLineWithApostrophes(t *testing.T) {
	md := writeMD(t, `---
letterhead: { name: 'Law Offices for {{case}}', note: "O'Brien and D'Angelo" }
vars:
  - name: case
---

Re: {{case}}
`)
	got, err := SingleQuoted(md)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "case" {
		t.Errorf("got %v, want [case]", got)
	}
}

// TestUnresolvedBareNameUsedInRawTypstBlock pins that a declared variable
// consumed directly (e.g. via sys.inputs inside a raw-typst block, with no
// {{name}} placeholder anywhere) must not be reported as unused.
func TestUnresolvedBareNameUsedInRawTypstBlock(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: attorney\n---\n\n<!--raw-typst\n#fld(\"attorney\", 2.75in)\n-->\n")
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 {
		t.Errorf("undeclared = %v, want empty", undeclared)
	}
	if len(unused) != 0 {
		t.Errorf("unused = %v, want empty (attorney is used in the raw-typst block)", unused)
	}
}

// TestUnresolvedWordBoundaryAvoidsSubstringFalsePositive pins the chosen
// boundary: a declared name must not be considered "used" merely because it
// is a substring of an unrelated word ("rate" inside "corporate"). Word
// names are matched only at \b boundaries, so this document's "rate" is
// still correctly reported as unused.
func TestUnresolvedWordBoundaryAvoidsSubstringFalsePositive(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: rate\n---\n\nThis is a corporate letter with no standalone mention of that word.\n")
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	_, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(unused) != 1 || unused[0] != "rate" {
		t.Errorf("unused = %v, want [rate] (corporate must not count as a use of rate)", unused)
	}
}

// TestUnresolvedOwnDeclarationDoesNotCountAsUse pins that the bare-name scan
// only looks at the document BODY, not the frontmatter's own `vars:` list —
// otherwise a declared variable's name would always appear "used" merely by
// virtue of its own "- name: neverused" declaration line, defeating the
// unused check entirely.
func TestUnresolvedOwnDeclarationDoesNotCountAsUse(t *testing.T) {
	md := writeMD(t, "---\nvars:\n  - name: neverused\n---\n\nNo mention of it here.\n")
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	_, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(unused) != 1 || unused[0] != "neverused" {
		t.Errorf("unused = %v, want [neverused]", unused)
	}
}

func TestUnresolvedScansFrontmatterUsed(t *testing.T) {
	md := writeMD(t, `---
title: "Letter — {{fmused}}"
vars:
  - name: fmused
---

No placeholders in the body.
`)
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 {
		t.Errorf("undeclared = %v, want empty", undeclared)
	}
	if len(unused) != 0 {
		t.Errorf("unused = %v, want empty (fmused is used in frontmatter)", unused)
	}
}

// crlf converts every bare "\n" in s to "\r\n", producing a CRLF-authored
// document from the same content used in the LF test cases below. This
// mirrors the reviewer's repro: identical content, only line endings differ.
func crlf(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// TestUnresolvedCRLFDeclaredButUnused pins the Finding 1 fix: bodyOnly must
// still find the LF-normalized frontmatter block inside a CRLF-authored raw
// file. Before the fix, strings.Index(text, block) always failed on a CRLF
// document, the fail-open fallback returned the FULL text (frontmatter
// included), and "neverused" would then spuriously self-match its own
// "- name: neverused" declaration line, meaning this case never warned.
func TestUnresolvedCRLFDeclaredButUnused(t *testing.T) {
	md := writeMD(t, crlf("---\nvars:\n  - name: case\n  - name: neverused\n---\n\nRe: {{case}}, with no other mentions in the body.\n"))
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 {
		t.Errorf("undeclared = %v, want empty", undeclared)
	}
	if len(unused) != 1 || unused[0] != "neverused" {
		t.Errorf("unused = %v, want [neverused]", unused)
	}
}

// TestUnresolvedCRLFUsedInBody is the mirror case for a CRLF document: a
// declared variable actually referenced via {{name}} in the body must not be
// reported as unused.
func TestUnresolvedCRLFUsedInBody(t *testing.T) {
	md := writeMD(t, crlf("---\nvars:\n  - name: case\n---\n\nRe: {{case}}\n"))
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	undeclared, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(undeclared) != 0 {
		t.Errorf("undeclared = %v, want empty", undeclared)
	}
	if len(unused) != 0 {
		t.Errorf("unused = %v, want empty (case is used in the body)", unused)
	}
}

// TestUnresolvedCRLFOwnDeclarationDoesNotCountAsUse is the CRLF counterpart
// of TestUnresolvedOwnDeclarationDoesNotCountAsUse: it pins that the
// bare-name scan on a CRLF document still excludes the frontmatter block, so
// a variable's own "- name: neverused" declaration line does not trivially
// self-satisfy the unused check. This is exactly the self-match the body
// restriction exists to prevent, and exactly what the CRLF bug silently
// broke.
func TestUnresolvedCRLFOwnDeclarationDoesNotCountAsUse(t *testing.T) {
	md := writeMD(t, crlf("---\nvars:\n  - name: neverused\n---\n\nNo mention of it here.\n"))
	decls, err := Declared(md)
	if err != nil {
		t.Fatal(err)
	}
	_, unused, err := Unresolved(md, decls)
	if err != nil {
		t.Fatal(err)
	}
	if len(unused) != 1 || unused[0] != "neverused" {
		t.Errorf("unused = %v, want [neverused]", unused)
	}
}
