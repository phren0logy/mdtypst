package cmd

import (
	"bytes"
	"testing"
)

func TestRootRunsHelpWithoutError(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"--help"})
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	if err := c.Execute(); err != nil {
		t.Fatalf("root --help returned error: %v", err)
	}
	if out.Len() == 0 {
		t.Fatal("expected help output, got none")
	}
}
