package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpAndFlagValidation(t *testing.T) {
	var out bytes.Buffer
	if err := execute([]string{"--help"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--mode", "--fps", "--render-mode", "--wad", "35"} {
		if !strings.Contains(out.String(), flag) {
			t.Errorf("missing %s in help", flag)
		}
	}
	for _, args := range [][]string{{"--mode=bad"}, {"--render-mode=bad"}, {"--fps=0"}, {"--fps=241"}, {"unexpected"}} {
		if err := execute(args, &out); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
