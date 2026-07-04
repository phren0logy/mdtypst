package typstcli

import (
	"os"
	"os/exec"
	"strings"
)

func Available() bool { _, err := exec.LookPath("typst"); return err == nil }

func TinymistAvailable() bool { _, err := exec.LookPath("tinymist"); return err == nil }

func CompileArgs(root, driver, out, mdfile string) []string {
	a := []string{"compile", "--root", root, "--input", "mdfile=" + mdfile,
		"--diagnostic-format", "short", driver}
	if out != "" {
		a = append(a, out)
	}
	return a
}

func WatchArgs(root, driver, out, mdfile string, passthrough []string) []string {
	a := []string{"watch", "--root", root, "--input", "mdfile=" + mdfile, driver}
	if out != "" {
		a = append(a, out)
	}
	return append(a, passthrough...)
}

func Compile(root, driver, out, mdfile string) error {
	cmd := exec.Command("typst", CompileArgs(root, driver, out, mdfile)...)
	// compile uses --diagnostic-format short (one line per diagnostic), so we
	// can drop the noisy per-fallback "unknown font family" warnings line-by-line.
	fw := newFilterWriter(os.Stderr, dropFontWarning)
	cmd.Stdout, cmd.Stderr = os.Stdout, fw
	err := cmd.Run()
	fw.flush()
	return err
}

func PreviewArgs(root, driver, mdfile string, passthrough []string) []string {
	a := []string{"preview", "--root", root, "--input", "mdfile=" + mdfile, driver}
	return append(a, passthrough...)
}

// Preview runs tinymist's live browser preview against the driver.
func Preview(root, driver, mdfile string, passthrough []string) error {
	cmd := exec.Command("tinymist", PreviewArgs(root, driver, mdfile, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Watch(root, driver, out, mdfile string, passthrough []string) error {
	cmd := exec.Command("typst", WatchArgs(root, driver, out, mdfile, passthrough)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func Fonts() ([]string, error) {
	out, err := exec.Command("typst", "fonts").Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}
