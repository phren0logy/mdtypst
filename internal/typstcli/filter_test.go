package typstcli

import (
	"bytes"
	"testing"
)

func TestDropFontWarning(t *testing.T) {
	if !dropFontWarning("x.typ:1:1: warning: unknown font family: arial\n") {
		t.Error("should drop a font-family warning line")
	}
	if dropFontWarning("x.typ:2:3: error: something real\n") {
		t.Error("must not drop a real diagnostic line")
	}
}

func TestFilterWriterStreamingDropsAndKeeps(t *testing.T) {
	var out bytes.Buffer
	fw := newFilterWriter(&out, dropFontWarning)
	// Awkward chunk boundaries that split a dropped line across two writes.
	fw.Write([]byte("keep one\nx: warning: unknown font fam"))
	fw.Write([]byte("ily: arial\nkeep two\n"))
	fw.Write([]byte("partial no newline"))
	fw.flush()
	if got, want := out.String(), "keep one\nkeep two\npartial no newline"; got != want {
		t.Errorf("filtered = %q, want %q", got, want)
	}
}
