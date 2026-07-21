package frontmatter

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func templateFrom(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	if !sc.Scan() {
		return "", sc.Err()
	}
	if strings.TrimSpace(sc.Text()) != "---" {
		return "", nil // no frontmatter block
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			return "", nil // end of block, key not found
		}
		rest, ok := strings.CutPrefix(line, "template:")
		if !ok {
			continue
		}
		v := strings.TrimSpace(rest)
		v = strings.Trim(v, `"'`)
		return v, nil
	}
	return "", sc.Err()
}

// Template returns the frontmatter `template:` value or "".
func Template(mdPath string) (string, error) {
	f, err := os.Open(mdPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return templateFrom(f)
}

// Block returns the raw YAML between the leading "---" fences, or "" when the
// file has no frontmatter.
//
// The contract — shared with cmarker and with the driver's fence split — is
// that the block opens with "---" as the first bytes of the file, the very
// next line is non-blank, and the block closes with a "---" line. The
// non-blank requirement on the second line is what distinguishes real
// frontmatter from a Markdown thematic break ("---" followed by a blank
// line, e.g. "---\n\nPara one\n\n---\n\n"): a thematic break is NOT
// frontmatter, and Block must return ("", nil) for it, not an error.
// Anything else that isn't a well-formed block is likewise "no
// frontmatter", so vars and the template always see the same document.
//
// This rule deliberately mirrors the driver's split-fill regex
// (`(?s)^---\r?\n[^\r\n].*?\r?\n---[ \t]*\r?\n`, which requires [^\r\n]
// immediately after the opening fence's newline) so the two never diverge
// on what counts as frontmatter.
//
// This deliberately does not use bufio.Scanner: its 64 KB default token limit
// would turn a long single-line YAML value into a silent truncation.
func Block(mdPath string) (string, error) {
	f, err := os.Open(mdPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return blockFrom(f)
}

func blockFrom(r io.Reader) (string, error) {
	br := bufio.NewReader(r)
	first, err := readLine(br)
	if err != nil && err != io.EOF {
		return "", err
	}
	if strings.TrimSpace(first) != "---" {
		return "", nil
	}
	// The line immediately after the opening fence must be non-blank, or
	// this is a thematic break (or an empty file past the fence), not
	// frontmatter. A blank second line and an EOF-with-nothing-left both
	// trim to "", so this one check covers both.
	second, err := readLine(br)
	if err != nil && err != io.EOF {
		return "", err
	}
	if strings.TrimSpace(second) == "" {
		return "", nil
	}
	var b strings.Builder
	b.WriteString(second)
	b.WriteByte('\n')
	for {
		line, err := readLine(br)
		if err == io.EOF {
			return "", nil // unterminated fence: treat as no frontmatter
		}
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(line) == "---" {
			return b.String(), nil
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
}

// readLine reads one line without its trailing newline. A final line with no
// trailing newline is returned together with io.EOF.
func readLine(br *bufio.Reader) (string, error) {
	s, err := br.ReadString('\n')
	s = strings.TrimRight(s, "\r\n")
	if err == io.EOF && s != "" {
		return s, nil
	}
	return s, err
}
