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
