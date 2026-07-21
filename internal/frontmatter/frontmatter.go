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
// @preview/cmarker is the authority on what counts as frontmatter — it is what
// actually produces `meta` and `body` — so this function and the driver's
// split-fill regex both mirror cmarker 0.1.8's rules, measured empirically:
//
//   - The opening fence is "---" at byte 0 of the file: no BOM, no leading
//     whitespace. Spaces and tabs may follow it, nothing else, then a newline.
//   - The line immediately after the opening fence must contain a
//     non-whitespace character. This is what distinguishes real frontmatter
//     from a Markdown thematic break ("---\n\nPara one\n\n---\n\n"), which is
//     NOT frontmatter. Leading spaces or tabs on that line are fine — cmarker
//     accepts an indented first key.
//   - The closing fence is "---" at the very start of a line (again no leading
//     whitespace), optionally followed by spaces or tabs, and it must be
//     terminated by a newline: a closing fence sitting at EOF with no trailing
//     newline does not close the block.
//
// Anything that is not a well-formed block is "no frontmatter", returned as
// ("", nil) and never as an error, so vars and the template always see the
// same document the driver does.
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

// isFence reports whether line is a bare "---" fence as cmarker recognizes
// one: exactly three hyphens with nothing before them and only spaces or tabs
// after. Leading whitespace, trailing text, and a fourth hyphen all disqualify.
func isFence(line string) bool {
	rest, ok := strings.CutPrefix(line, "---")
	return ok && strings.Trim(rest, " \t") == ""
}

func blockFrom(r io.Reader) (string, error) {
	br := bufio.NewReader(r)

	// The opening fence must be a bare "---" line terminated by a newline.
	first, eol, err := readLine(br)
	if err == io.EOF {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !eol || !isFence(first) {
		return "", nil
	}

	// The line immediately after the opening fence must carry a
	// non-whitespace character, or this is a thematic break (or an empty file
	// past the fence), not frontmatter. Indentation on it is allowed.
	second, _, err := readLine(br)
	if err == io.EOF {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if strings.Trim(second, " \t") == "" {
		return "", nil
	}

	var b strings.Builder
	b.WriteString(second)
	b.WriteByte('\n')
	for {
		line, eol, err := readLine(br)
		if err == io.EOF {
			return "", nil // unterminated fence: treat as no frontmatter
		}
		if err != nil {
			return "", err
		}
		// A fence only closes the block when a newline follows it; one sitting
		// at EOF is just more YAML as far as cmarker is concerned, which then
		// leaves the block unterminated.
		if eol && isFence(line) {
			return b.String(), nil
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
}

// readLine reads one line, returning it stripped of its trailing newline and
// whether a newline actually terminated it. err is io.EOF only when there was
// nothing left to read at all.
func readLine(br *bufio.Reader) (string, bool, error) {
	s, err := br.ReadString('\n')
	if err == io.EOF {
		if s == "" {
			return "", false, io.EOF
		}
		return strings.TrimRight(s, "\r\n"), false, nil
	}
	if err != nil {
		return "", false, err
	}
	return strings.TrimRight(s, "\r\n"), true, nil
}
