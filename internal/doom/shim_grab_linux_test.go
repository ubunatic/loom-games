package doom

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The shim removes LOOM_DOOM_INPUT_MODE from the environment at startup, so
// SDL_SetWindowGrab must use the cached mode to leave the pointer free in hybrid.
func TestShimHybridModeBlocksWindowGrab(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc not installed")
	}
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	compile := func(args ...string) {
		if out, err := exec.Command("cc", args...).CombinedOutput(); err != nil {
			t.Fatalf("cc %v: %v\n%s", args, err, out)
		}
	}
	// A stand-in for SDL that reports the grab value it receives.
	sdl := write("sdl.c", []byte(`#include <stdio.h>
void SDL_SetWindowGrab(void *window, int grabbed) { (void)window; printf("%d", grabbed); }
`))
	stub := write("stub.c", []byte(`void SDL_SetWindowGrab(void *window, int grabbed);
int main(void) { SDL_SetWindowGrab(0, 1); return 0; }
`))
	sdlSO, bin := filepath.Join(dir, "libfakesdl.so"), filepath.Join(dir, "stub")
	compile("-shared", "-fPIC", "-o", sdlSO, sdl)
	compile("-o", bin, stub, sdlSO)
	shim := write("libloomdoom.so", embeddedShim)

	for mode, want := range map[string]string{"hybrid": "0", "terminal": "1"} {
		cmd := exec.Command(bin)
		cmd.Env = append(os.Environ(), "LD_PRELOAD="+shim,
			FrameSHMEnv+"="+filepath.Join(dir, "frame.shm"),
			"LOOM_DOOM_INPUT_SHM="+filepath.Join(dir, "input.shm"),
			"LOOM_DOOM_INPUT_MODE="+mode)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		if string(out) != want {
			t.Errorf("%s: SDL got grabbed=%s, want %s", mode, out, want)
		}
	}
}
