package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteHelp(t *testing.T) {
	var out bytes.Buffer
	err := execute([]string{"--help"}, &out)
	if err != nil {
		t.Fatalf("expected no error from --help, got %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "Snake") || !strings.Contains(output, "Loom TUI") {
		t.Errorf("unexpected help output: %s", output)
	}
}

func TestExecuteVersion(t *testing.T) {
	var out bytes.Buffer
	err := execute([]string{"--version"}, &out)
	if err != nil {
		t.Fatalf("expected no error from --version, got %v", err)
	}
	output := out.String()
	if !strings.Contains(output, Version) {
		t.Errorf("expected version output to contain %s, got: %s", Version, output)
	}
}
