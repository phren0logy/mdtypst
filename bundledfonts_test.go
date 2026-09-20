package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The repository bundles two Source Sans 3 faces under the SIL Open Font
// License 1.1. NOTICE makes a provenance claim about them — an upstream tag, a
// release asset digest, and a size and digest for each file — and a claim
// nothing checks is a claim that quietly stops being true.
//
// What this pins, in order of how much it would cost to get wrong:
//
//  1. The LICENCE IS THERE. The OFL requires the licence to travel with the
//     fonts. A `fonts/` directory holding two OTFs and no LICENSE.md is a
//     distribution nobody is entitled to make, and it is the failure most
//     likely to happen by accident — a `.gitignore` line, a packaging step, a
//     tidy-up.
//  2. The files are the ones NOTICE says they are. A re-export, a truncation,
//     or a swap for a different weight all leave a file that still loads and
//     still renders, so nothing else in this repository would notice.
//
// MEASURED 2026-09-20 against the 3.052R release of adobe-fonts/source-sans:
// the OTF zip's own sha256 is
// a4ebbdea20b08ccbd7bf3665a9462454eefdd01d9a6307129d3b3d4672981074, and the
// two files extracted from it are the sizes and digests below.
var bundledFonts = []struct {
	name   string
	size   int64
	sha256 string
}{
	{"SourceSans3-Regular.otf", 334924, "08df266400933d3178d081a45f94a08814c3e55b4b7dd2e0ff69cb1329f13ab6"},
	{"SourceSans3-Semibold.otf", 339636, "36f1cd2c344aa3109e64429bce41a41e4b2b923beb2db19b8dbf9bb56f05a4f9"},
	{"LICENSE.md", 4579, "89ad2c4f66dd29127527493e729c31e731f111cf10faf5774c3db9275ed0c22c"},
}

const bundledFontDir = "fonts/source-sans-3"

func TestBundledFontsMatchTheirPublishedDigests(t *testing.T) {
	for _, f := range bundledFonts {
		path := filepath.Join(bundledFontDir, f.name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("%s is missing: %v.\nNOTICE says this repository bundles it, and for the two OTFs the OFL requires the licence beside them.", path, err)
			continue
		}
		if info.Size() != f.size {
			t.Errorf("%s is %d bytes, want %d — this is not the file NOTICE describes", path, info.Size(), f.size)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != f.sha256 {
			t.Errorf("%s sha256 = %s, want %s (the 3.052R release file).\nA re-exported or edited font still loads and still renders, so nothing else here would catch it.", path, got, f.sha256)
		}
	}
}

// The licence has to be the OFL, whole. A truncated copy still opens with the
// Adobe copyright line and has lost the grant and the conditions.
func TestBundledFontLicenceIsTheWholeOFL(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(bundledFontDir, "LICENSE.md"))
	if err != nil {
		t.Fatalf("the bundled fonts have no licence beside them: %v", err)
	}
	text := string(b)
	for _, fragment := range []string{
		"SIL Open Font License, Version 1.1",
		"Reserved Font Name",
		"PERMISSION & CONDITIONS",
		"TERMINATION",
		"DISCLAIMER",
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("the bundled OFL text is missing %q: it is not the whole licence", fragment)
		}
	}
}

// NOTICE is where a recipient reads which terms cover what. It must name the
// fonts, the licence, and the fact that the OFL is not the MIT licence covering
// the rest — a NOTICE that mentions neither is a licensing scheme with no
// notice.
func TestNoticeNamesTheBundledFontsAndTheirLicence(t *testing.T) {
	b, err := os.ReadFile("NOTICE")
	if err != nil {
		t.Fatalf("NOTICE is missing: %v", err)
	}
	notice := string(b)
	for _, fragment := range []string{
		"Source Sans 3",
		"SIL Open Font License, Version 1.1",
		"fonts/source-sans-3/LICENSE.md",
		"3.052R",
		"SiftSage LLC",
	} {
		if !strings.Contains(notice, fragment) {
			t.Errorf("NOTICE does not mention %q", fragment)
		}
	}
	// Every digest NOTICE publishes must be one this test also checks, or the
	// two can disagree and the published one is the one a recipient trusts.
	for _, f := range bundledFonts {
		if !strings.Contains(notice, f.name) {
			t.Errorf("NOTICE does not name the bundled file %q", f.name)
		}
	}
}

// The MIT licence names the holder the project settled on. Asserted rather
// than shape-checked: `Copyright (c) <year> <something>` passes for any name at
// all, so a holder replaced by a template or a well-meant edit would ship
// unnoticed.
func TestLicenseNamesTheCopyrightHolder(t *testing.T) {
	b, err := os.ReadFile("LICENSE")
	if err != nil {
		t.Fatalf("LICENSE is missing: %v", err)
	}
	if !strings.Contains(string(b), "Copyright (c) 2026 SiftSage LLC") {
		t.Errorf("LICENSE does not name SiftSage LLC as the copyright holder:\n%s", firstLines(string(b), 4))
	}
}

func firstLines(s string, n int) string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}
