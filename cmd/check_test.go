package cmd

import "testing"

func TestCheckCommandExists(t *testing.T) {
	c := NewRoot()
	c.SetArgs([]string{"check", "--help"})
	if err := c.Execute(); err != nil {
		t.Fatalf("check --help: %v", err)
	}
}
