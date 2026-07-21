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
// that the block opens with "---" as the first bytes of the file and closes
// with a "---" line. Anything else is "no frontmatter", so vars and the
// template always see the same document.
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
	var b strings.Builder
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
