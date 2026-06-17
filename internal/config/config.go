package config

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// templateFrom returns the raw `template` value (quotes stripped) or "".
func templateFrom(r io.Reader) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(k) != "template" {
			continue
		}
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		return v, nil
	}
	return "", sc.Err()
}

// Template reads the config file and returns the template value with ~ expanded.
func Template() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(home, ".config", "mdtypst", "config.toml")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	v, err := templateFrom(f)
	if err != nil || v == "" {
		return v, err
	}
	if strings.HasPrefix(v, "~/") {
		v = filepath.Join(home, v[2:])
	}
	return v, nil
}
