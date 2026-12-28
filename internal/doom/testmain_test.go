package doom

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "loom-doom-pkg-test-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "create test frame dir: %v\n", err)
		os.Exit(1)
	}
	prevDir := frameSHMDir
	frameSHMDir = dir
	// Do not overwrite an explicit LOOM_DOOM_FRAME_SHM passed to a test helper subprocess.
	if os.Getenv(FrameSHMEnv) == "" {
		if err := os.Setenv(FrameSHMEnv, filepath.Join(dir, "default_frame.shm")); err != nil {
			frameSHMDir = prevDir
			os.RemoveAll(dir)
			fmt.Fprintf(os.Stderr, "set %s: %v\n", FrameSHMEnv, err)
			os.Exit(1)
		}
	}
	code := m.Run()
	frameSHMDir = prevDir
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
